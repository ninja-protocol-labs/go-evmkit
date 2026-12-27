package erc173

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC173Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	Salt                string
	ByteCode            string
	Constructor         *abi.Function

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	key           *types.PrivateKey
	from          *types.Address
	successor     *types.Address
	stranger      *types.Address
	factory       *types.Address
	token         *types.Address
	erc173        *ERC173
	deployReceipt *core.Receipt
	totalFee      *big.Int
}

func TestERC173Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC173Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc173",
		ByteCode:            testenv.ERC173OwnableMockByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.Address), nil),
	})
}

func (s *ERC173Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc173 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	successorKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.successor = core.PubkeyToAddress(successorKey.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	s.factory, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{s.from}), salt)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(s.factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.deployReceipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(s.deployReceipt.Status, "ERC173OwnableMock deploy reverted")
	s.Require().NotNil(s.deployReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(s.deployReceipt.EffectiveGasPrice, new(big.Int).SetUint64(s.deployReceipt.GasUsed)))
	s.token, err = deployer.DeployAddress(deploy.NewCreate2Request(s.factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", s.token)

	s.T().Logf("SetupSuite: deployed ERC173OwnableMock %s owned by %s (tx %s, block %d, gas %d)", s.token, s.from, hash, s.deployReceipt.BlockNumber, s.deployReceipt.GasUsed)
}

func (s *ERC173Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC173Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC173Suite) Test01DeployEmitsInitialOwnershipTransferred() {
	transfers, err := ExtractOwnershipTransfers(s.deployReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.token))
	s.Require().True(transfers[0].IsInitial())
	s.Require().False(transfers[0].IsRenounce())
	s.Require().True(transfers[0].NewOwner.Equal(s.from))

	owner, err := s.erc173.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployReceipt.BlockNumber)), erc5313.NewOwnerRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(transfers[0].NewOwner))

	s.T().Logf("ERC173 Test01DeployEmitsInitialOwnershipTransferred Result")
	s.T().Logf("\tOwnershipTransferred %s -> %s at creation; owner() = %s", transfers[0].PreviousOwner, transfers[0].NewOwner, owner)
}

func (s *ERC173Suite) Test02ReportsERC173ThroughERC165() {
	erc173Supported, err := s.erc173.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(erc173Supported)
	erc165Supported, err := s.erc173.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.IERC165ID))
	s.Require().NoError(err)
	s.Require().True(erc165Supported)
	invalidSupported, err := s.erc173.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalidSupported)
	ownerOnlySupported, err := s.erc173.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0x8d, 0xa5, 0xcb, 0x5b}))
	s.Require().NoError(err)
	s.Require().False(ownerOnlySupported, "owner() alone is ERC-5313, which has no ERC-165 id")

	s.T().Logf("ERC173 Test02ReportsERC173ThroughERC165 Result")
	s.T().Logf("\t%s supports 0x7f5828d0 and 0x01ffc9a7, not 0xffffffff or owner()'s bare selector 0x8da5cb5b", s.token)
}

func (s *ERC173Suite) Test03StrangerCannotTransferOwnership() {
	data, err := EncodeTransferOwnership(s.stranger)
	s.Require().NoError(err)

	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.token, data)
	s.Require().Error(err)
	mapped := MapRevertError(err)
	s.Require().ErrorIs(mapped, ErrUnauthorizedAccount)

	s.T().Logf("ERC173 Test03StrangerCannotTransferOwnership Result")
	s.T().Logf("\ttransferOwnership(%s) from %s: %v", s.stranger, s.stranger, mapped)
}

func (s *ERC173Suite) Test04ZeroInitialOwnerCannotDeploy() {
	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.Constructor.Inputs(), types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"))
	s.Require().NoError(err)

	var out string
	err = s.client.Call(s.ctx, rpc.ETHCall("create", rpc.NewCallArgs(s.from.String(), "", encoding.Hex.EncodePrefixed(append(append([]byte{}, code...), args...))), rpc.BlockTagLatest, nil, &out))
	s.Require().Error(err)
	mapped := MapRevertError(err)
	s.Require().ErrorIs(mapped, ErrInvalidOwner)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok)
	var revertHex string
	s.Require().NoError(json.Unmarshal(rpcErr.Data, &revertHex))
	s.Require().Equal("0x1e4fbdf70000000000000000000000000000000000000000000000000000000000000000", revertHex)

	s.T().Logf("ERC173 Test04ZeroInitialOwnerCannotDeploy Result")
	s.T().Logf("\tconstructor(address(0)): %v", mapped)
}

func (s *ERC173Suite) Test05TransferOwnershipMovesOwnerAndEmits() {
	signed, err := s.erc173.TransferOwnership(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferOwnershipRequest(s.token, s.successor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferOwnership reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := ExtractOwnershipTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.token))
	s.Require().True(transfers[0].PreviousOwner.Equal(s.from))
	s.Require().True(transfers[0].NewOwner.Equal(s.successor))
	s.Require().False(transfers[0].IsInitial())
	s.Require().False(transfers[0].IsRenounce())

	before, err := s.erc173.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc5313.NewOwnerRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(before.Equal(s.from))
	after, err := s.erc173.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc5313.NewOwnerRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(after.Equal(s.successor))

	s.T().Logf("ERC173 Test05TransferOwnershipMovesOwnerAndEmits Result")
	s.T().Logf("\tOwnershipTransferred %s -> %s; owner() block %d = %s, block %d = %s", transfers[0].PreviousOwner, transfers[0].NewOwner, receipt.BlockNumber-1, before, receipt.BlockNumber, after)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *ERC173Suite) Test06FormerOwnerIsUnauthorized() {
	data, err := EncodeTransferOwnership(s.from)
	s.Require().NoError(err)

	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.token, data)
	s.Require().Error(err)
	mapped := MapRevertError(err)
	s.Require().ErrorIs(mapped, ErrUnauthorizedAccount)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.successor), s.token, data)
	s.Require().NoError(err, "the new owner may transfer")

	s.T().Logf("ERC173 Test06FormerOwnerIsUnauthorized Result")
	s.T().Logf("\tformer owner %s: %v; new owner %s simulates fine", s.from, mapped, s.successor)
}

func (s *ERC173Suite) Test07TransferToZeroRenounces() {
	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-renounce-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{s.from}), salt)
	deployTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(s.factory, deployment))
	s.Require().NoError(err)
	deployHash, err := deployTx.Hash()
	s.Require().NoError(err)
	deployReceipt, err := tx.WaitForReceipt(s.ctx, s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deployReceipt.Status, "second ERC173OwnableMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployReceipt.EffectiveGasPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	renounced, err := deployer.DeployAddress(deploy.NewCreate2Request(s.factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", renounced.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", renounced)

	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	signed, err := s.erc173.TransferOwnership(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferOwnershipRequest(renounced, zero))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferOwnership(address(0)) reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := ExtractOwnershipTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].PreviousOwner.Equal(s.from))
	s.Require().True(transfers[0].IsRenounce())
	owner, err := s.erc173.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc5313.NewOwnerRequest(renounced))
	s.Require().NoError(err)
	s.Require().True(owner.IsZero())

	data, err := EncodeTransferOwnership(s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), renounced, data)
	s.Require().ErrorIs(MapRevertError(err), ErrUnauthorizedAccount, "nobody owns a renounced contract")

	s.T().Logf("ERC173 Test07TransferToZeroRenounces Result")
	s.T().Logf("\t%s: OwnershipTransferred %s -> %s, owner() = %s, further transfers revert", renounced, transfers[0].PreviousOwner, transfers[0].NewOwner, owner)
	s.T().Logf("\tTx: %s (gas %d), deploy %s (gas %d)", hash, receipt.GasUsed, deployHash, deployReceipt.GasUsed)
}
