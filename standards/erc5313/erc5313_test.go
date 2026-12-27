package erc5313

import (
	"context"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC5313Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	MulticallHex        string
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

	client      rpc.Client
	key         *types.PrivateKey
	from        *types.Address
	successor   *types.Address
	token       *types.Address
	multicall   *types.Address
	erc5313     *ERC5313
	deployBlock uint64
	totalFee    *big.Int
}

func TestERC5313Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" || c.Addresses.Standard.Multicall == "" {
		t.Skip("testenv: no Nick's factory or Multicall3 configured for this network")
	}

	suite.Run(t, &ERC5313Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc5313",
		ByteCode:            testenv.ERC5313OwnableMockByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.Address), nil),
	})
}

func (s *ERC5313Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc5313 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	successorKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.successor = core.PubkeyToAddress(successorKey.PublicKey())
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{s.from}), salt)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ERC5313OwnableMock deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.deployBlock = receipt.BlockNumber
	s.token, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", s.token)

	s.T().Logf("SetupSuite: deployed ERC5313OwnableMock %s owned by %s (tx %s, block %d, gas %d)", s.token, s.from, hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5313Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC5313Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC5313Suite) Test01OwnerIsTheConstructorOwner() {
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployBlock))
	owner, err := s.erc5313.Owner(s.ctx, atDeploy, NewOwnerRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))

	s.T().Logf("ERC5313 Test01OwnerIsTheConstructorOwner Result")
	s.T().Logf("\towner() of %s at block %d = %s", s.token, s.deployBlock, owner)
}

func (s *ERC5313Suite) Test02OwnerBeforeDeploymentIsNotImplemented() {
	beforeDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployBlock - 1))
	owner, err := s.erc5313.Owner(s.ctx, beforeDeploy, NewOwnerRequest(s.token))
	s.Require().ErrorIs(err, ErrNotImplementedERC5313)
	s.Require().Nil(owner)

	s.T().Logf("ERC5313 Test02OwnerBeforeDeploymentIsNotImplemented Result")
	s.T().Logf("\tblock %d, before %s had code: %v", s.deployBlock-1, s.token, err)
}

func (s *ERC5313Suite) Test03EOAIsNotImplemented() {
	owner, err := s.erc5313.Owner(s.ctx, nil, NewOwnerRequest(s.successor))
	s.Require().ErrorIs(err, ErrNotImplementedERC5313)
	s.Require().Nil(owner)

	s.T().Logf("ERC5313 Test03EOAIsNotImplemented Result")
	s.T().Logf("\tEOA %s: %v", s.successor, err)
}

func (s *ERC5313Suite) Test04ContractWithoutOwnerIsNotImplemented() {
	owner, err := s.erc5313.Owner(s.ctx, nil, NewOwnerRequest(s.multicall))
	s.Require().ErrorIs(err, ErrNotImplementedERC5313)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().True(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)
	s.Require().Nil(owner)

	s.T().Logf("ERC5313 Test04ContractWithoutOwnerIsNotImplemented Result")
	s.T().Logf("\tMulticall3 %s: %v (reverted %t)", s.multicall, err, rpcErr.Reverted())
}

func (s *ERC5313Suite) Test05OwnerReadsOverriddenStorage() {
	var runtimeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &runtimeHex)))
	runtime, err := encoding.Hex.Decode(runtimeHex)
	s.Require().NoError(err)
	cloneKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	clone := core.PubkeyToAddress(cloneKey.PublicKey())
	var ownerSlot, ownerWord [32]byte
	copy(ownerWord[12:], s.successor.Bytes())

	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(clone, runtime).WithState(clone, ownerSlot, ownerWord))
	owner, err := s.erc5313.Owner(s.ctx, opts, NewOwnerRequest(clone))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.successor))

	s.T().Logf("ERC5313 Test05OwnerReadsOverriddenStorage Result")
	s.T().Logf("\t%s with the mock's runtime and slot 0 = %s reads owner %s", clone, s.successor, owner)
}

func (s *ERC5313Suite) Test06RenounceOwnershipZeroesOwnerAtPinnedBlocks() {
	renounceData, err := abi.NewFunction("renounceOwnership", nil, nil).EncodeCall()
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), renounceData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "renounceOwnership reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	before, err := s.erc5313.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewOwnerRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(before.Equal(s.from))
	after, err := s.erc5313.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewOwnerRequest(s.token))
	s.Require().NoError(err)
	s.Require().NotNil(after)
	s.Require().True(after.IsZero(), "a renounced contract reports the zero address, not an error")

	s.T().Logf("ERC5313 Test06RenounceOwnershipZeroesOwnerAtPinnedBlocks Result")
	s.T().Logf("\tblock %d: %s, block %d: %s", receipt.BlockNumber-1, before, receipt.BlockNumber, after)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *ERC5313Suite) Test07NodeErrorIsNotNotImplemented() {
	opts := bind.NewCallOptions().WithBlock("0xffffffffff")
	owner, err := s.erc5313.Owner(s.ctx, opts, NewOwnerRequest(s.multicall))
	s.Require().Nil(owner)
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrNotImplementedERC5313)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPC, "%v", err)
	s.Require().False(rpcErr.Reverted(), "code %d, message %q", rpcErr.Code, rpcErr.Message)

	s.T().Logf("ERC5313 Test07NodeErrorIsNotNotImplemented Result")
	s.T().Logf("\tblock 0xffffffffff: code %d, message %q, reverted %t", rpcErr.Code, rpcErr.Message, rpcErr.Reverted())
}
