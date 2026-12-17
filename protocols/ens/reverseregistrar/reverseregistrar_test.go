package reverseregistrar

import (
	"context"
	"crypto/rand"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ReverseRegistrarSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	RegistrarHex        string
	RegistryHex         string
	WalletCode          string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	registrar *ReverseRegistrar
	ens       *eip137.EIP137
	key       *types.PrivateKey
	from      *types.Address
	contract  *types.Address
	registry  *types.Address
	resolver  *types.Address
	wallet    *types.Address
	prefix    string
	totalFee  *big.Int
}

func TestReverseRegistrarSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.ReverseRegistrar == "" || c.Addresses.Protocol.ENS.Registry == "" {
		t.Skip("testenv: no ENS registry or ReverseRegistrar configured for this network")
	}

	suite.Run(t, &ReverseRegistrarSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		RegistrarHex:        c.Addresses.Protocol.ENS.ReverseRegistrar,
		RegistryHex:         c.Addresses.Protocol.ENS.Registry,
		WalletCode:          testenv.ERC1271WalletByteCodeHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
	})
}

func (s *ReverseRegistrarSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.registrar = New(s.client)
	s.ens = eip137.New(s.client)
	s.totalFee = big.NewInt(0)
	s.contract = types.MustNewAddressFromHex(s.RegistrarHex)
	s.registry = types.MustNewAddressFromHex(s.RegistryHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())

	random := make([]byte, 6)
	_, err = rand.Read(random)
	s.Require().NoError(err)
	s.prefix = fmt.Sprintf("evmkit-rr-%x", random)

	s.resolver, err = s.registrar.DefaultResolver(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)

	code, err := encoding.Hex.Decode(s.WalletCode)
	s.Require().NoError(err)
	signed, err := deploy.NewCreateDeployer(s.client).Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreateRequest(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address), []any{s.from})))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wallet deploy reverted")
	s.Require().NotNil(receipt.ContractAddress)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.wallet = receipt.ContractAddress

	s.T().Logf("SetupSuite: registrar %s, registry %s, default resolver %s, Ownable wallet %s owned by actor %s (deploy %s, gas %d), prefix %s", s.contract, s.registry, s.resolver, s.wallet, s.from, hash, receipt.GasUsed, s.prefix)
}

func (s *ReverseRegistrarSuite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ReverseRegistrarSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ReverseRegistrarSuite) Test01RegistrarReportsItsSurface() {
	registry, err := s.registrar.ENS(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(registry.Equal(s.registry))
	var resolverCode string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", s.resolver.String(), rpc.BlockTagLatest, &resolverCode)))
	s.Require().NotEqual("0x", resolverCode, "the default resolver must be a contract")
	owner, err := s.registrar.Owner(s.ctx, nil, erc5313.NewOwnerRequest(s.contract))
	s.Require().NoError(err)
	s.Require().False(owner.Equal(types.NewAddressFromBytes(make([]byte, 20))))
	controller, err := s.registrar.Controllers(s.ctx, nil, NewControllerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().False(controller)

	addrReverse, err := s.ens.Owner(s.ctx, nil, eip137.NewNodeRequest(s.registry, eip137.Namehash("addr.reverse")))
	s.Require().NoError(err)
	s.Require().True(addrReverse.Equal(s.contract), "the registrar must own addr.reverse")
	for _, addr := range []*types.Address{s.from, s.wallet} {
		node, err := s.registrar.Node(s.ctx, nil, eip181.NewNodeRequest(s.contract, addr))
		s.Require().NoError(err)
		s.Require().Equal(eip181.ReverseNode(addr).String(), node.String())
	}
	walletOwner, err := s.registrar.Owner(s.ctx, nil, erc5313.NewOwnerRequest(s.wallet))
	s.Require().NoError(err)
	s.Require().True(walletOwner.Equal(s.from))

	s.T().Logf("ReverseRegistrar Test01RegistrarReportsItsSurface Result")
	s.T().Logf("\tens %s, defaultResolver %s, owner %s, addr.reverse owner %s", registry, s.resolver, owner, addrReverse)
}

func (s *ReverseRegistrarSuite) Test02ClaimForAddrOfAnOwnedContract() {
	req := NewClaimForAddrRequest(s.contract, s.wallet, s.from, s.resolver)
	simulated, err := s.registrar.CallClaimForAddr(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(s.wallet).String(), simulated.String())

	signed, err := s.registrar.ClaimForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimForAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	claims, err := ExtractReverseClaims(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claims, 1)
	s.Require().True(claims[0].Contract.Equal(s.contract))
	s.Require().True(claims[0].Addr.Equal(s.wallet))
	s.Require().Equal(simulated.String(), claims[0].Node.String())
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	owner, err := s.ens.Owner(s.ctx, at, eip137.NewNodeRequest(s.registry, simulated))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))
	resolver, err := s.ens.Resolver(s.ctx, at, eip137.NewNodeRequest(s.registry, simulated))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver))

	s.T().Logf("ReverseRegistrar Test02ClaimForAddrOfAnOwnedContract Result")
	s.T().Logf("\tclaimForAddr(wallet %s) by its owner %s -> node %s, registry owner %s, resolver %s", s.wallet, s.from, simulated, owner, resolver)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ReverseRegistrarSuite) Test03SetNameForAddrNamesTheContract() {
	name := s.prefix + ".eth"
	req := NewSetNameForAddrRequest(s.contract, s.wallet, s.wallet, s.resolver, name)
	simulated, err := s.registrar.CallSetNameForAddr(s.ctx, bind.NewCallOptions().WithFrom(s.from), req)
	s.Require().NoError(err)

	signed, err := s.registrar.SetNameForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setNameForAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	claims, err := ExtractReverseClaims(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claims, 1)
	s.Require().True(claims[0].Addr.Equal(s.wallet))
	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	got, err := s.registrar.Name(s.ctx, at, eip181.NewNameRequest(s.resolver, simulated))
	s.Require().NoError(err)
	s.Require().Equal(name, got)
	owner, err := s.ens.Owner(s.ctx, at, eip137.NewNodeRequest(s.registry, simulated))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.wallet), "setNameForAddr hands the record to the given owner")

	s.T().Logf("ReverseRegistrar Test03SetNameForAddrNamesTheContract Result")
	s.T().Logf("\tname(%s) on %s = %q, registry owner now %s", simulated, s.resolver, got, owner)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ReverseRegistrarSuite) Test04ContractOwnedBySomeoneElseIsUnauthorised() {
	_, err := s.registrar.CallClaimForAddr(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewClaimForAddrRequest(s.contract, s.contract, s.from, s.resolver))
	s.Require().ErrorIs(err, ErrUnauthorised)

	signed, sent := s.registrar.ClaimForAddr(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimForAddrRequest(s.contract, s.registry, s.from, s.resolver))
	s.Require().ErrorIs(sent, ErrUnauthorised, "a contract without owner() is rejected too")
	s.Require().Nil(signed)

	s.T().Logf("ReverseRegistrar Test04ContractOwnedBySomeoneElseIsUnauthorised Result")
	s.T().Logf("\tclaimForAddr(registrar %s) -> %v", s.contract, err)
	s.T().Logf("\tclaimForAddr(registry %s) -> %v", s.registry, sent)
}

func (s *ReverseRegistrarSuite) Test05ForeignEOARevertsWithEmptyData() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())

	_, err = s.registrar.CallClaimForAddr(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewClaimForAddrRequest(s.contract, stranger, s.from, s.resolver))
	s.Require().Error(err)
	s.Require().NotErrorIs(err, ErrUnauthorised)
	s.Require().NotErrorIs(err, ErrUnknown)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok)
	s.Require().Contains([]string{``, `"0x"`}, string(rpcErr.Data), "the Ownable probe of a code-less address reverts outside the try")

	s.T().Logf("ReverseRegistrar Test05ForeignEOARevertsWithEmptyData Result")
	s.T().Logf("\tclaimForAddr(EOA %s) by %s -> %v", stranger, s.from, err)
}

func (s *ReverseRegistrarSuite) Test06RegistryOperatorMayClaim() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())
	var inner, operator [32]byte
	copy(inner[:], core.Keccak256(append(new(big.Int).SetBytes(stranger.Bytes()).FillBytes(make([]byte, 32)), new(big.Int).SetUint64(1).FillBytes(make([]byte, 32))...)).Bytes())
	copy(operator[:], core.Keccak256(append(new(big.Int).SetBytes(s.from.Bytes()).FillBytes(make([]byte, 32)), inner[:]...)).Bytes())
	var one [32]byte
	one[31] = 1
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.registry, operator, one))

	node, err := s.registrar.CallClaimForAddr(s.ctx, opts, NewClaimForAddrRequest(s.contract, stranger, s.from, s.resolver))
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(stranger).String(), node.String())

	s.T().Logf("ReverseRegistrar Test06RegistryOperatorMayClaim Result")
	s.T().Logf("\toverride operators[%s][%s] = true at slot 0x%x -> claimForAddr node %s", stranger, s.from, operator, node)
}

func (s *ReverseRegistrarSuite) Test07ControllerMayNameAnyAddress() {
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	stranger := core.PubkeyToAddress(strangerKey.PublicKey())
	var slot [32]byte
	copy(slot[:], core.Keccak256(append(new(big.Int).SetBytes(s.from.Bytes()).FillBytes(make([]byte, 32)), new(big.Int).SetUint64(1).FillBytes(make([]byte, 32))...)).Bytes())
	var one [32]byte
	one[31] = 1
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.contract, slot, one))

	controller, err := s.registrar.Controllers(s.ctx, opts, NewControllerRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().True(controller)
	node, err := s.registrar.CallSetNameForAddr(s.ctx, opts, NewSetNameForAddrRequest(s.contract, stranger, stranger, s.resolver, s.prefix+"-controller.eth"))
	s.Require().NoError(err)
	s.Require().Equal(eip181.ReverseNode(stranger).String(), node.String())

	s.T().Logf("ReverseRegistrar Test07ControllerMayNameAnyAddress Result")
	s.T().Logf("\toverride controllers[%s] = true -> setNameForAddr(%s) node %s", s.from, stranger, node)
}

func (s *ReverseRegistrarSuite) Test08OwnerOnlyWritesRejectTheActor() {
	_, setDefault := s.registrar.SetDefaultResolver(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetDefaultResolverRequest(s.contract, s.resolver))
	s.Require().ErrorIs(setDefault, erc173.ErrUnauthorizedAccount)
	_, setController := s.registrar.SetController(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSetControllerRequest(s.contract, s.from, true))
	s.Require().ErrorIs(setController, erc173.ErrUnauthorizedAccount)
	_, transfer := s.registrar.TransferOwnership(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc173.NewTransferOwnershipRequest(s.contract, s.from))
	s.Require().ErrorIs(transfer, erc173.ErrUnauthorizedAccount)
	_, renounce := s.registrar.RenounceOwnership(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewContractRequest(s.contract))
	s.Require().ErrorIs(renounce, erc173.ErrUnauthorizedAccount)

	s.T().Logf("ReverseRegistrar Test08OwnerOnlyWritesRejectTheActor Result")
	s.T().Logf("\tsetDefaultResolver, setController, transferOwnership, renounceOwnership -> %v", renounce)
}

func (s *ReverseRegistrarSuite) Test09OwnerGuardsViaOwnerOverride() {
	var owner [32]byte
	copy(owner[12:], s.from.Bytes())
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithStateDiff(s.contract, [32]byte{}, owner))
	zero := types.NewAddressFromBytes(make([]byte, 20))

	overridden, err := s.registrar.Owner(s.ctx, opts, erc5313.NewOwnerRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(overridden.Equal(s.from))

	calldata, err := EncodeSetDefaultResolver(zero)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, calldata)
	zeroResolver := MapRevertError(err)
	s.Require().ErrorIs(zeroResolver, ErrZeroResolver)

	calldata, err = erc173.EncodeTransferOwnership(zero)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, calldata)
	zeroOwner := MapRevertError(err)
	s.Require().ErrorIs(zeroOwner, erc173.ErrInvalidOwner)

	calldata, err = EncodeSetDefaultResolver(s.resolver)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, calldata)
	s.Require().NoError(err)
	calldata, err = EncodeSetController(s.from, true)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, opts, s.contract, calldata)
	s.Require().NoError(err)

	s.T().Logf("ReverseRegistrar Test09OwnerGuardsViaOwnerOverride Result")
	s.T().Logf("\towner slot 0 -> %s: setDefaultResolver(0x0) %v; transferOwnership(0x0) %v; setDefaultResolver and setController succeed", overridden, zeroResolver, zeroOwner)
}
