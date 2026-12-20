package eip137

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EIP137Suite struct {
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
	MainnetRPCURL       string
	MainnetRegistryHex  string

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	key             *types.PrivateKey
	from            *types.Address
	successor       *types.Address
	stranger        *types.Address
	target          *types.Address
	registry        *types.Address
	resolver        *types.Address
	eip137          *EIP137
	mainnet         *EIP137
	mainnetClient   rpc.Client
	mainnetRegistry *types.Address
	totalFee        *big.Int
}

func TestEIP137Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP137Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-eip137",
		RegistryCode:        testenv.EIP137RegistryMockByteCodeHex,
		ResolverCode:        testenv.EIP137ResolverMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
	})
}

func (s *EIP137Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip137 = New(s.client)
	s.mainnetClient = rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(s.mainnetClient)
	s.totalFee = big.NewInt(0)

	var err error
	s.mainnetRegistry, err = types.NewAddressFromHex(s.MainnetRegistryHex)
	s.Require().NoError(err)
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	successorKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.successor = core.PubkeyToAddress(successorKey.PublicKey())
	strangerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.stranger = core.PubkeyToAddress(strangerKey.PublicKey())
	targetKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.target = core.PubkeyToAddress(targetKey.PublicKey())

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	run := time.Now().UnixNano()

	registryCode, err := encoding.Hex.Decode(s.RegistryCode)
	s.Require().NoError(err)
	registrySalt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-registry-%d", s.Salt, run)).Bytes())
	registryDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(registryCode, abi.NewTypes(abi.Address), []any{s.from}), registrySalt)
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
	resolverSalt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-resolver-%d", s.Salt, run)).Bytes())
	resolverDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(resolverCode, abi.NewTypes(abi.Address), []any{s.registry}), resolverSalt)
	resolverTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, resolverDeployment))
	s.Require().NoError(err)
	resolverHash, err := resolverTx.Hash()
	s.Require().NoError(err)
	resolverReceipt, err := tx.WaitForReceipt(s.ctx, s.client, resolverHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(resolverReceipt.Status, "EIP137ResolverMock deploy reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(resolverReceipt.EffectiveGasPrice, new(big.Int).SetUint64(resolverReceipt.GasUsed)))
	s.resolver, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, resolverDeployment))
	s.Require().NoError(err)

	for _, contract := range []*types.Address{s.registry, s.resolver} {
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", contract.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", contract)
	}

	s.T().Logf("SetupSuite: deployed EIP137RegistryMock %s (root owner %s, tx %s) and EIP137ResolverMock %s (tx %s)", s.registry, s.from, registryHash, s.resolver, resolverHash)
}

func (s *EIP137Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP137Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP137Suite) Test01RootIsOwnedByDeployerAndEthIsEmpty() {
	root, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("")))
	s.Require().NoError(err)
	s.Require().True(root.Equal(s.from))
	owner, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(owner.IsZero())
	resolver, err := s.eip137.Resolver(s.ctx, nil, NewNodeRequest(s.registry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(resolver.IsZero())
	ttl, err := s.eip137.TTL(s.ctx, nil, NewNodeRequest(s.registry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Zero(ttl)

	s.T().Logf("EIP137 Test01RootIsOwnedByDeployerAndEthIsEmpty Result")
	s.T().Logf("\towner(root) = %s; eth owner %s, resolver %s, ttl %d", root, owner, resolver, ttl)
}

func (s *EIP137Suite) Test02SetSubnodeOwnerCreatesEth() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetSubnodeOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetSubnodeOwnerRequest(s.registry, Namehash(""), Labelhash("eth"), s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSubnodeOwner reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNewOwners(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.registry))
	s.Require().True(events[0].Node.IsZero())
	s.Require().True(events[0].Label.Equal(Labelhash("eth")))
	s.Require().True(events[0].Owner.Equal(s.from))
	s.Require().True(events[0].Subnode().Equal(Namehash("eth")))

	before, err := s.eip137.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewNodeRequest(s.registry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(before.IsZero())
	after, err := s.eip137.Owner(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewNodeRequest(s.registry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(after.Equal(s.from))

	s.T().Logf("EIP137 Test02SetSubnodeOwnerCreatesEth Result")
	s.T().Logf("\tNewOwner(root, %s, %s) -> node %s; owner block %d = %s, block %d = %s", events[0].Label, events[0].Owner, events[0].Subnode(), receipt.BlockNumber-1, before, receipt.BlockNumber, after)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test03NamehashAddressesTheSecondLevelNode() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetSubnodeOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetSubnodeOwnerRequest(s.registry, Namehash("eth"), Labelhash("foo"), s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSubnodeOwner reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNewOwners(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Equal("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", events[0].Subnode().String())
	owner, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.from))
	trailing, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth.")))
	s.Require().NoError(err)
	s.Require().True(trailing.Equal(s.from))
	other, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("FOO.eth")))
	s.Require().NoError(err)
	s.Require().True(other.IsZero())

	s.T().Logf("EIP137 Test03NamehashAddressesTheSecondLevelNode Result")
	s.T().Logf("\towner(namehash(\"foo.eth\") = %s) = %s; \"foo.eth.\" = %s; unnormalized \"FOO.eth\" = %s", Namehash("foo.eth"), owner, trailing, other)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test04StrangerCannotWriteTheRegistry() {
	node := Namehash("foo.eth")
	setOwner, err := EncodeSetOwner(node, s.stranger)
	s.Require().NoError(err)
	setSubnodeOwner, err := EncodeSetSubnodeOwner(node, Labelhash("bar"), s.stranger)
	s.Require().NoError(err)
	setResolver, err := EncodeSetResolver(node, s.stranger)
	s.Require().NoError(err)
	setTTL, err := EncodeSetTTL(node, 1)
	s.Require().NoError(err)

	for _, calldata := range [][]byte{setOwner, setSubnodeOwner, setResolver, setTTL} {
		_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.registry, calldata)
		s.Require().Error(err)
		_, ok := errors.AsType[*rpc.ResponseError](err)
		s.Require().True(ok, "%v", err)
		_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.registry, calldata)
		s.Require().NoError(err, "the owner may call it")
	}
	rootSubnode, err := EncodeSetSubnodeOwner(Namehash(""), Labelhash("xyz"), s.stranger)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.registry, rootSubnode)
	s.Require().Error(err)

	s.T().Logf("EIP137 Test04StrangerCannotWriteTheRegistry Result")
	s.T().Logf("\tsetOwner, setSubnodeOwner, setResolver, setTTL from %s all revert; the owner %s simulates fine", s.stranger, s.from)
}

func (s *EIP137Suite) Test05SetResolverEmitsNewResolver() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetResolver(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetResolverRequest(s.registry, Namehash("foo.eth"), s.resolver))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setResolver reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNewResolvers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]NewResolverEvent{*NewNewResolverEvent(s.registry, Namehash("foo.eth"), s.resolver)}, events)
	resolver, err := s.eip137.Resolver(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver))
	addr, err := s.eip137.Addr(s.ctx, nil, NewNodeRequest(resolver, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(addr.IsZero())

	s.T().Logf("EIP137 Test05SetResolverEmitsNewResolver Result")
	s.T().Logf("\tNewResolver(foo.eth, %s); resolver() = %s; addr() before setAddr = %s", events[0].Resolver, resolver, addr)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test06SetTTLEmitsNewTTL() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetTTL(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetTTLRequest(s.registry, Namehash("foo.eth"), ^uint64(0)))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setTTL reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNewTTLs(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]NewTTLEvent{*NewNewTTLEvent(s.registry, Namehash("foo.eth"), ^uint64(0))}, events)
	before, err := s.eip137.TTL(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().Zero(before)
	after, err := s.eip137.TTL(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().Equal(^uint64(0), after)

	s.T().Logf("EIP137 Test06SetTTLEmitsNewTTL Result")
	s.T().Logf("\tNewTTL(foo.eth, %d); ttl block %d = %d, block %d = %d", events[0].TTL, receipt.BlockNumber-1, before, receipt.BlockNumber, after)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test07ResolverReportsTheAddrProfile() {
	addr, err := s.eip137.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, AddrInterfaceID))
	s.Require().NoError(err)
	s.Require().True(addr)
	self, err := s.eip137.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, erc165.IERC165ID))
	s.Require().NoError(err)
	s.Require().True(self)
	name, err := s.eip137.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, erc165.InterfaceID{0x69, 0x1f, 0x34, 0x31}))
	s.Require().NoError(err)
	s.Require().False(name)
	invalid, err := s.eip137.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("EIP137 Test07ResolverReportsTheAddrProfile Result")
	s.T().Logf("\taddr %t, ERC-165 %t, name %t, 0xffffffff %t", addr, self, name, invalid)
}

func (s *EIP137Suite) Test08SetAddrThenResolveFooEth() {
	setAddr, err := abi.NewFunction("setAddr", abi.NewTypes(abi.Bytes32, abi.Address), nil).EncodeCall(Namehash("foo.eth").Bytes(), s.target)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setAddr).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractAddrChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]AddrChangedEvent{*NewAddrChangedEvent(s.resolver, Namehash("foo.eth"), s.target)}, events)
	addr, err := s.eip137.Addr(s.ctx, nil, NewNodeRequest(s.resolver, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(addr.Equal(s.target))
	resolver, err := s.eip137.Resolver(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	resolved, err := s.eip137.Addr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewNodeRequest(resolver, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(resolved.Equal(s.target))
	previous, err := s.eip137.Addr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewNodeRequest(resolver, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(previous.IsZero())
	other, err := s.eip137.Addr(s.ctx, nil, NewNodeRequest(s.resolver, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(other.IsZero())

	s.T().Logf("EIP137 Test08SetAddrThenResolveFooEth Result")
	s.T().Logf("\tAddrChanged(foo.eth, %s); registry -> %s -> addr block %d = %s, block %d = %s; addr(eth) = %s", events[0].Addr, resolver, receipt.BlockNumber, resolved, receipt.BlockNumber-1, previous, other)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test09ResolverRejectsNonOwnersAndUnknownCalls() {
	setAddr, err := abi.NewFunction("setAddr", abi.NewTypes(abi.Bytes32, abi.Address), nil).EncodeCall(Namehash("foo.eth").Bytes(), s.stranger)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.resolver, setAddr)
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, setAddr)
	s.Require().NoError(err, "the registry owner of foo.eth may set its addr")

	text, err := abi.NewFunction("text", abi.NewTypes(abi.Bytes32, abi.String), abi.NewTypes(abi.String)).EncodeCall(Namehash("foo.eth").Bytes(), "url")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, text)
	s.Require().Error(err, "the spec requires a throwing fallback")
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, nil)
	s.Require().Error(err)

	s.T().Logf("EIP137 Test09ResolverRejectsNonOwnersAndUnknownCalls Result")
	s.T().Logf("\tsetAddr from %s reverts; text(bytes32,string) and empty calldata hit the throwing fallback: %v", s.stranger, err)
}

func (s *EIP137Suite) Test10SetSubnodeOwnerReassignsAnExistingNode() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetSubnodeOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetSubnodeOwnerRequest(s.registry, Namehash("eth"), Labelhash("foo"), s.successor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSubnodeOwner reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractNewOwners(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Owner.Equal(s.successor))
	owner, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.successor))
	resolver, err := s.eip137.Resolver(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().True(resolver.Equal(s.resolver), "only the owner record changes")
	ttl, err := s.eip137.TTL(s.ctx, nil, NewNodeRequest(s.registry, Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().Equal(^uint64(0), ttl)

	setTTL, err := EncodeSetTTL(Namehash("foo.eth"), 1)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.registry, setTTL)
	s.Require().Error(err, "the parent owner no longer owns foo.eth")
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.successor), s.registry, setTTL)
	s.Require().NoError(err)

	s.T().Logf("EIP137 Test10SetSubnodeOwnerReassignsAnExistingNode Result")
	s.T().Logf("\tfoo.eth owner %s, resolver %s and ttl %d kept; former owner %s can no longer setTTL", owner, resolver, ttl, s.from)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test11SetOwnerTransfersEth() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetOwnerRequest(s.registry, Namehash("eth"), s.successor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setOwner reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]TransferEvent{*NewTransferEvent(s.registry, Namehash("eth"), s.successor)}, events)
	owner, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.successor))
	root, err := s.eip137.Owner(s.ctx, nil, NewNodeRequest(s.registry, Namehash("")))
	s.Require().NoError(err)
	s.Require().True(root.Equal(s.from))

	setSubnodeOwner, err := EncodeSetSubnodeOwner(Namehash("eth"), Labelhash("bar"), s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.registry, setSubnodeOwner)
	s.Require().Error(err, "the former eth owner cannot create subnodes")
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.successor), s.registry, setSubnodeOwner)
	s.Require().NoError(err)
	reclaim, err := EncodeSetSubnodeOwner(Namehash(""), Labelhash("eth"), s.from)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.registry, reclaim)
	s.Require().NoError(err, "the root owner can still reclaim eth")

	s.T().Logf("EIP137 Test11SetOwnerTransfersEth Result")
	s.T().Logf("\tTransfer(eth, %s); root still %s, who can reclaim eth through setSubnodeOwner", events[0].Owner, root)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP137Suite) Test12MainnetRootAndEthOwners() {
	root, err := s.mainnet.Owner(s.ctx, nil, NewNodeRequest(s.mainnetRegistry, Namehash("")))
	s.Require().NoError(err)
	s.Require().Equal("0xaB528d626EC275E3faD363fF1393A41F581c5897", root.String())
	eth, err := s.mainnet.Owner(s.ctx, nil, NewNodeRequest(s.mainnetRegistry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Equal("0x57f1887a8BF19b14fC0dF6Fd9B2acc9Af147eA85", eth.String())
	ttl, err := s.mainnet.TTL(s.ctx, nil, NewNodeRequest(s.mainnetRegistry, Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Zero(ttl)

	s.T().Logf("EIP137 Test12MainnetRootAndEthOwners Result")
	s.T().Logf("\tENS registry %s: root owner %s (Root), eth owner %s (BaseRegistrar), eth ttl %d", s.mainnetRegistry, root, eth, ttl)
}

func (s *EIP137Suite) Test13MainnetResolvesVitalikEth() {
	resolver, err := s.mainnet.Resolver(s.ctx, nil, NewNodeRequest(s.mainnetRegistry, Namehash("vitalik.eth")))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	addr, err := s.mainnet.Addr(s.ctx, nil, NewNodeRequest(resolver, Namehash("vitalik.eth")))
	s.Require().NoError(err)
	s.Require().Equal("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", addr.String())
	supported, err := s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(resolver, AddrInterfaceID))
	s.Require().NoError(err)
	s.Require().True(supported)

	s.T().Logf("EIP137 Test13MainnetResolvesVitalikEth Result")
	s.T().Logf("\tvitalik.eth -> resolver %s (addr profile %t) -> %s", resolver, supported, addr)
}

func (s *EIP137Suite) Test14MainnetUnregisteredNameHasNoResolver() {
	name := fmt.Sprintf("go-evmkit-unregistered-%d.eth", time.Now().UnixNano())
	owner, err := s.mainnet.Owner(s.ctx, nil, NewNodeRequest(s.mainnetRegistry, Namehash(name)))
	s.Require().NoError(err)
	s.Require().True(owner.IsZero())
	resolver, err := s.mainnet.Resolver(s.ctx, nil, NewNodeRequest(s.mainnetRegistry, Namehash(name)))
	s.Require().NoError(err)
	s.Require().True(resolver.IsZero())

	s.T().Logf("EIP137 Test14MainnetUnregisteredNameHasNoResolver Result")
	s.T().Logf("\t%s: owner %s, resolver %s", name, owner, resolver)
}

func (s *EIP137Suite) Test15MainnetReceiptsDecode() {
	newOwnerReceipt, err := tx.WaitForReceipt(s.ctx, s.mainnetClient, types.MustNewHashFromHex("0x4de14182b981e31eb5b90936cc29ac68441b3584ce9fb6be723d3da2459c7d4e"), s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	owners, err := ExtractNewOwners(newOwnerReceipt.Logs)
	s.Require().NoError(err)
	var registryOwners []NewOwnerEvent
	for _, e := range owners {
		if e.Contract.Equal(s.mainnetRegistry) && e.Label.String() == "0xe1298be8b711fd21c1408feb5ebaf38cbf9536b0be4669c7e591ff3db8da7e50" {
			registryOwners = append(registryOwners, e)
		}
	}
	owners = registryOwners
	s.Require().Len(owners, 1)
	s.Require().Equal("0x0058500cd570bacbce7dbb11497c280dea3f623a7479be7d8b01c2ae07b623fc", owners[0].Node.String())
	s.Require().Equal("0xDB760099F0F3359131e08716848f23c014D35b9e", owners[0].Owner.String())

	transferReceipt, err := tx.WaitForReceipt(s.ctx, s.mainnetClient, types.MustNewHashFromHex("0x8ca74ef3555a3aa4444a102e274c13cdca2c1658aa02d228c138d7344811f4c6"), s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	transfers, err := ExtractTransfers(transferReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Contains(transfers, *NewTransferEvent(s.mainnetRegistry, types.MustNewHashFromHex("0x65ed79cc8ec045db65b26cd222d5930271edbbc0f1757f328c3183645107b7bd"), types.MustNewAddressFromHex("0xda021a2c1c2f99574d861ef8c6fa745851beb7f6")))
	resolvers, err := ExtractNewResolvers(transferReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Contains(resolvers, *NewNewResolverEvent(s.mainnetRegistry, types.MustNewHashFromHex("0x65ed79cc8ec045db65b26cd222d5930271edbbc0f1757f328c3183645107b7bd"), types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))

	s.T().Logf("EIP137 Test15MainnetReceiptsDecode Result")
	s.T().Logf("\tNewOwner(%s, %s, %s) -> %s in block %d", owners[0].Node, owners[0].Label, owners[0].Owner, owners[0].Subnode(), newOwnerReceipt.BlockNumber)
	s.T().Logf("\t%d Transfer and %d NewResolver logs in block %d", len(transfers), len(resolvers), transferReceipt.BlockNumber)
}
