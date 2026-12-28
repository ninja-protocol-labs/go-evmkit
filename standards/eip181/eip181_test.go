package eip181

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EIP181Suite struct {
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
	RegistryCode        string
	ResolverCode        string
	RegistrarCode       string
	MainnetRPCURL       string
	MainnetRegistryHex  string
	MainnetRegistrarHex string

	ctx    context.Context
	cancel context.CancelFunc

	client           rpc.Client
	key              *types.PrivateKey
	from             *types.Address
	stranger         *types.Address
	registry         *types.Address
	resolver         *types.Address
	registrar        *types.Address
	eip137           *eip137.EIP137
	eip181           *EIP181
	mainnet          *EIP181
	mainnetRegistry  *eip137.EIP137
	mainnetClient    rpc.Client
	mainnetENS       *types.Address
	mainnetRegistrar *types.Address
	totalFee         *big.Int
}

func TestEIP181Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP181Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-eip181",
		RegistryCode:        testenv.EIP137RegistryMockByteCodeHex,
		ResolverCode:        testenv.EIP181DefaultReverseResolverMockByteCodeHex,
		RegistrarCode:       testenv.EIP181ReverseRegistrarMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
		MainnetRegistrarHex: m.Addresses.Protocol.ENS.ReverseRegistrar,
	})
}

func (s *EIP181Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip137 = eip137.New(s.client)
	s.eip181 = New(s.client)
	s.mainnetClient = rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(s.mainnetClient)
	s.mainnetRegistry = eip137.New(s.mainnetClient)
	s.totalFee = big.NewInt(0)

	var err error
	s.mainnetENS, err = types.NewAddressFromHex(s.MainnetRegistryHex)
	s.Require().NoError(err)
	s.mainnetRegistrar, err = types.NewAddressFromHex(s.MainnetRegistrarHex)
	s.Require().NoError(err)
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	run := time.Now().UnixNano()

	registryCode, err := encoding.Hex.Decode(s.RegistryCode)
	s.Require().NoError(err)
	registryDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(registryCode, abi.NewTypes(abi.Address), []any{s.from}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-registry-%d", s.Salt, run)).Bytes()))
	registryTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, registryDeployment))
	s.Require().NoError(err)
	registryHash, err := registryTx.Hash()
	s.Require().NoError(err)
	registryReceipt, err := tx.WaitForReceipt(s.ctx, s.client, registryHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(registryReceipt.Status, "EIP137RegistryMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(registryReceipt.EffectiveGasPrice, new(big.Int).SetUint64(registryReceipt.GasUsed)))
	s.registry, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, registryDeployment))
	s.Require().NoError(err)

	resolverCode, err := encoding.Hex.Decode(s.ResolverCode)
	s.Require().NoError(err)
	resolverDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(resolverCode, abi.NewTypes(abi.Address), []any{s.registry}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-resolver-%d", s.Salt, run)).Bytes()))
	resolverTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, resolverDeployment))
	s.Require().NoError(err)
	resolverHash, err := resolverTx.Hash()
	s.Require().NoError(err)
	resolverReceipt, err := tx.WaitForReceipt(s.ctx, s.client, resolverHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(resolverReceipt.Status, "EIP181DefaultReverseResolverMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(resolverReceipt.EffectiveGasPrice, new(big.Int).SetUint64(resolverReceipt.GasUsed)))
	s.resolver, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, resolverDeployment))
	s.Require().NoError(err)

	registrarCode, err := encoding.Hex.Decode(s.RegistrarCode)
	s.Require().NoError(err)
	registrarDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(registrarCode, abi.NewTypes(abi.Address, abi.Address), []any{s.registry, s.resolver}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-registrar-%d", s.Salt, run)).Bytes()))
	registrarTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, registrarDeployment))
	s.Require().NoError(err)
	registrarHash, err := registrarTx.Hash()
	s.Require().NoError(err)
	registrarReceipt, err := tx.WaitForReceipt(s.ctx, s.client, registrarHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(registrarReceipt.Status, "EIP181ReverseRegistrarMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(registrarReceipt.EffectiveGasPrice, new(big.Int).SetUint64(registrarReceipt.GasUsed)))
	s.registrar, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, registrarDeployment))
	s.Require().NoError(err)

	for _, contract := range []*types.Address{s.registry, s.resolver, s.registrar} {
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", contract.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", contract)
	}

	for _, req := range []*eip137.SetSubnodeOwnerRequest{
		eip137.NewSetSubnodeOwnerRequest(s.registry, eip137.Namehash(""), eip137.Labelhash("reverse"), s.from),
		eip137.NewSetSubnodeOwnerRequest(s.registry, eip137.Namehash("reverse"), eip137.Labelhash("addr"), s.registrar),
	} {
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
		signed, err := s.eip137.SetSubnodeOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), req)
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "setSubnodeOwner reverted")
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	}

	s.T().Logf("SetupSuite: registry %s, default reverse resolver %s, reverse registrar %s owning addr.reverse", s.registry, s.resolver, s.registrar)
}

func (s *EIP181Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP181Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP181Suite) Test01RegistrarOwnsAddrReverseAndComputesNodes() {
	owner, err := s.eip137.Owner(s.ctx, nil, eip137.NewNodeRequest(s.registry, AddrReverseNode()))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.registrar))
	for _, addr := range []*types.Address{s.from, s.stranger, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), types.MustNewAddressFromHex("0xffffffffffffffffffffffffffffffffffffffff")} {
		node, err := s.eip181.Node(s.ctx, nil, NewNodeRequest(s.registrar, addr))
		s.Require().NoError(err)
		s.Require().Equal(ReverseNode(addr), node, addr.String())
	}
	resolver, err := s.eip137.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.registry, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().True(resolver.IsZero())

	s.T().Logf("EIP181 Test01RegistrarOwnsAddrReverseAndComputesNodes Result")
	s.T().Logf("\towner(addr.reverse) = %s; node(%s) = %s matches %s; resolver before claiming %s", owner, s.from, ReverseNode(s.from), ReverseName(s.from), resolver)
}

func (s *EIP181Suite) Test02ClaimGivesTheCallerItsReverseRecord() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip181.Claim(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewClaimRequest(s.registrar, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claim reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := eip137.ExtractNewOwners(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]eip137.NewOwnerEvent{*eip137.NewNewOwnerEvent(s.registry, AddrReverseNode(), eip137.Labelhash(strings.TrimSuffix(ReverseName(s.from), ".addr.reverse")), s.from)}, events)
	s.Require().Equal(ReverseNode(s.from), events[0].Subnode())
	owner, err := s.eip137.Owner(s.ctx, nil, eip137.NewNodeRequest(s.registry, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))

	calldata, err := EncodeClaim(s.stranger)
	s.Require().NoError(err)
	data, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.registrar, calldata)
	s.Require().NoError(err)
	claimed, err := DecodeClaimedNode(data)
	s.Require().NoError(err)
	s.Require().Equal(ReverseNode(s.stranger), claimed, "claim acts on the caller's record only")

	s.T().Logf("EIP181 Test02ClaimGivesTheCallerItsReverseRecord Result")
	s.T().Logf("\tNewOwner(addr.reverse, %s, %s); a stranger's simulated claim returns its own node %s", events[0].Label, events[0].Owner, claimed)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP181Suite) Test03ClaimWithResolverSetsTheResolverThenTheOwner() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip181.ClaimWithResolver(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewClaimWithResolverRequest(s.registrar, s.from, s.resolver))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimWithResolver reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	label := eip137.Labelhash(strings.TrimSuffix(ReverseName(s.from), ".addr.reverse"))
	owners, err := eip137.ExtractNewOwners(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]eip137.NewOwnerEvent{
		*eip137.NewNewOwnerEvent(s.registry, AddrReverseNode(), label, s.registrar),
		*eip137.NewNewOwnerEvent(s.registry, AddrReverseNode(), label, s.from),
	}, owners)
	resolvers, err := eip137.ExtractNewResolvers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]eip137.NewResolverEvent{*eip137.NewNewResolverEvent(s.registry, ReverseNode(s.from), s.resolver)}, resolvers)
	owner, err := s.eip137.Owner(s.ctx, nil, eip137.NewNodeRequest(s.registry, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))
	name, err := s.eip181.Name(s.ctx, nil, NewNameRequest(s.resolver, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().Empty(name)

	s.T().Logf("EIP181 Test03ClaimWithResolverSetsTheResolverThenTheOwner Result")
	s.T().Logf("\tNewOwner -> registrar, NewResolver -> %s, NewOwner -> %s; name() before setName %q", resolvers[0].Resolver, owners[1].Owner, name)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP181Suite) Test04SetNamePublishesTheReverseName() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip181.SetName(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetNameRequest(s.registrar, "foo.eth"))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	owner, err := s.eip137.Owner(s.ctx, nil, eip137.NewNodeRequest(s.registry, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.registrar), "setName claims the record for the registrar")
	resolver, err := s.eip137.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.registry, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver))
	after, err := s.eip181.Name(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewNameRequest(resolver, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().Equal("foo.eth", after)
	before, err := s.eip181.Name(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewNameRequest(resolver, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().Empty(before)
	other, err := s.eip181.Name(s.ctx, nil, NewNameRequest(resolver, ReverseNode(s.stranger)))
	s.Require().NoError(err)
	s.Require().Empty(other)

	s.T().Logf("EIP181 Test04SetNamePublishesTheReverseName Result")
	s.T().Logf("\towner %s, resolver %s; name block %d = %q, block %d = %q", owner, resolver, receipt.BlockNumber, after, receipt.BlockNumber-1, before)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP181Suite) Test05OnlyTheRecordOwnerCanWriteTheName() {
	setName, err := abi.NewFunction("setName", abi.NewTypes(abi.Bytes32, abi.String), nil).EncodeCall(ReverseNode(s.from).Bytes(), "evil.eth")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.resolver, setName)
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, setName)
	s.Require().Error(err, "after setName the registrar, not the address, owns the record")
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.registrar), s.resolver, setName)
	s.Require().NoError(err)

	viaRegistrar, err := EncodeSetName("evil.eth")
	s.Require().NoError(err)
	data, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.registrar, viaRegistrar)
	s.Require().NoError(err)
	written, err := DecodeClaimedNode(data)
	s.Require().NoError(err)
	s.Require().Equal(ReverseNode(s.stranger), written)

	s.T().Logf("EIP181 Test05OnlyTheRecordOwnerCanWriteTheName Result")
	s.T().Logf("\tresolver.setName from stranger and from %s revert; registrar.setName from a stranger writes only %s", s.from, written)
}

func (s *EIP181Suite) Test06DefaultResolverHasNoERC165() {
	supported, err := s.eip181.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, NameInterfaceID))
	s.Require().Error(err)
	s.Require().False(supported)
	name, nameErr := s.eip181.Name(s.ctx, nil, NewNameRequest(s.resolver, ReverseNode(s.from)))
	s.Require().NoError(nameErr)
	s.Require().Equal("foo.eth", name)

	s.T().Logf("EIP181 Test06DefaultResolverHasNoERC165 Result")
	s.T().Logf("\tsupportsInterface: %v; name() still %q", err, name)
}

func (s *EIP181Suite) Test07SetNameEmptyClearsIt() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip181.SetName(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetNameRequest(s.registrar, ""))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setName reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	resolver, err := s.eip137.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.registry, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver))
	name, err := s.eip181.Name(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewNameRequest(resolver, ReverseNode(s.from)))
	s.Require().NoError(err)
	s.Require().Empty(name)

	s.T().Logf("EIP181 Test07SetNameEmptyClearsIt Result")
	s.T().Logf("\tresolver stays %s; name() = %q", resolver, name)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP181Suite) Test08MainnetRegistrarMatchesReverseNode() {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	owner, err := s.mainnetRegistry.Owner(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, AddrReverseNode()))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.mainnetRegistrar))
	node, err := s.mainnet.Node(s.ctx, nil, NewNodeRequest(s.mainnetRegistrar, vitalik))
	s.Require().NoError(err)
	s.Require().Equal("0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a", node.String())
	s.Require().Equal(ReverseNode(vitalik), node)

	calldata, err := EncodeClaim(vitalik)
	s.Require().NoError(err)
	data, err := bind.Call(s.ctx, s.mainnetClient, bind.NewCallOptions().WithFrom(vitalik), s.mainnetRegistrar, calldata)
	s.Require().NoError(err)
	claimed, err := DecodeClaimedNode(data)
	s.Require().NoError(err)
	s.Require().Equal(node, claimed)

	s.T().Logf("EIP181 Test08MainnetRegistrarMatchesReverseNode Result")
	s.T().Logf("\taddr.reverse owner %s; node(%s) = %s; simulated claim returns %s", owner, vitalik, node, claimed)
}

func (s *EIP181Suite) Test09MainnetReverseRecordOfVitalik() {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, ReverseNode(vitalik)))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	name, err := s.mainnet.Name(s.ctx, nil, NewNameRequest(resolver, ReverseNode(vitalik)))
	s.Require().NoError(err)
	s.Require().Equal("vitalik.eth", name)

	oldResolver := types.MustNewAddressFromHex("0x5fBb459C49BB06083C33109fA4f14810eC2Cf358")
	direct, err := s.mainnet.Name(s.ctx, nil, NewNameRequest(oldResolver, ReverseNode(vitalik)))
	s.Require().NoError(err)
	s.Require().Equal("vitalik.eth", direct)
	_, err = s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(oldResolver, NameInterfaceID))
	s.Require().Error(err, "this reverse resolver predates ERC-165")

	s.T().Logf("EIP181 Test09MainnetReverseRecordOfVitalik Result")
	s.T().Logf("\t%s -> resolver %s -> %q; %s answers %q without supportsInterface: %v", vitalik, resolver, name, oldResolver, direct, err)
}
