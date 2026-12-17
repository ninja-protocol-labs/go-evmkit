package eip1577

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

type EIP1577Suite struct {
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
	stranger        *types.Address
	registry        *types.Address
	resolver        *types.Address
	eip137          *eip137.EIP137
	eip1577         *EIP1577
	mainnet         *EIP1577
	mainnetRegistry *eip137.EIP137
	mainnetENS      *types.Address
	setHashFn       *abi.Function
	totalFee        *big.Int
}

func TestEIP1577Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP1577Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-eip1577",
		RegistryCode:        testenv.EIP137RegistryMockByteCodeHex,
		ResolverCode:        testenv.EIP1577ContenthashResolverMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
	})
}

func (s *EIP1577Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip137 = eip137.New(s.client)
	s.eip1577 = New(s.client)
	mainnetClient := rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(mainnetClient)
	s.mainnetRegistry = eip137.New(mainnetClient)
	s.setHashFn = abi.NewFunction("setContenthash", abi.NewTypes(abi.Bytes32, abi.Bytes), nil)
	s.totalFee = big.NewInt(0)

	var err error
	s.mainnetENS, err = types.NewAddressFromHex(s.MainnetRegistryHex)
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
	s.Require().True(resolverReceipt.Status, "EIP1577ContenthashResolverMock deploy reverted")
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

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip137.SetSubnodeOwner(s.ctx, bind.NewTransactOptions(s.key, tmpl), eip137.NewSetSubnodeOwnerRequest(s.registry, eip137.Namehash(""), eip137.Labelhash("eth"), s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setSubnodeOwner reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	s.T().Logf("SetupSuite: registry %s with eth owned by %s, contenthash resolver %s", s.registry, s.from, s.resolver)
}

func (s *EIP1577Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP1577Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP1577Suite) Test01ResolverReportsContenthash() {
	contenthash, err := s.eip1577.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, ContenthashInterfaceID))
	s.Require().NoError(err)
	s.Require().True(contenthash)
	self, err := s.eip1577.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0x01, 0xff, 0xc9, 0xa7}))
	s.Require().NoError(err)
	s.Require().True(self)
	addr, err := s.eip1577.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, eip137.AddrInterfaceID))
	s.Require().NoError(err)
	s.Require().False(addr)
	invalid, err := s.eip1577.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("EIP1577 Test01ResolverReportsContenthash Result")
	s.T().Logf("\tcontenthash %t, ERC-165 %t, addr %t, 0xffffffff %t", contenthash, self, addr, invalid)
}

func (s *EIP1577Suite) Test02UnsetContenthashIsEmpty() {
	contenthash, err := s.eip1577.Contenthash(s.ctx, nil, NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Empty(contenthash)
	_, err = FormatContenthash(contenthash)
	s.Require().ErrorIs(err, ErrInvalidContenthash)

	s.T().Logf("EIP1577 Test02UnsetContenthashIsEmpty Result")
	s.T().Logf("\tcontenthash(eth) = 0x; formatting it: %v", err)
}

func (s *EIP1577Suite) Test03SetIPFSContenthash() {
	ipfs, err := ParseContenthash("ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4")
	s.Require().NoError(err)
	setHash, err := s.setHashFn.EncodeCall(eip137.Namehash("eth").Bytes(), ipfs)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setHash).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setContenthash reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	before, err := s.eip1577.Contenthash(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Empty(before)
	after, err := s.eip1577.Contenthash(s.ctx, nil, NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Equal("e3010170122029f2d17be6139079dc48696d1f582a8530eb9805b561eda517e22a892c7e3f1f", encoding.Hex.Encode(after))
	split, err := SplitContenthash(after)
	s.Require().NoError(err)
	s.Require().Equal(CodecIPFS, split.Codec)
	s.Require().Equal(ContentTypeDagPB, split.CID.ContentType)
	text, err := FormatContenthash(after)
	s.Require().NoError(err)
	s.Require().Equal("ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4", text)
	other, err := s.eip1577.Contenthash(s.ctx, nil, NewContenthashRequest(s.resolver, eip137.Namehash("foo.eth")))
	s.Require().NoError(err)
	s.Require().Empty(other)

	s.T().Logf("EIP1577 Test03SetIPFSContenthash Result")
	s.T().Logf("\tblock %d empty, now %x = %s; foo.eth empty", receipt.BlockNumber-1, after, text)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP1577Suite) Test04SwarmReplacesIPFS() {
	swarm, err := ParseContenthash("bzz://d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162")
	s.Require().NoError(err)
	setHash, err := s.setHashFn.EncodeCall(eip137.Namehash("eth").Bytes(), swarm)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setHash).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setContenthash reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	before, err := s.eip1577.Contenthash(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	beforeText, err := FormatContenthash(before)
	s.Require().NoError(err)
	s.Require().Equal("ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4", beforeText)
	after, err := s.eip1577.Contenthash(s.ctx, nil, NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Equal("e40101fa011b20d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162", encoding.Hex.Encode(after))
	afterText, err := FormatContenthash(after)
	s.Require().NoError(err)
	s.Require().Equal("bzz://d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162", afterText)

	s.T().Logf("EIP1577 Test04SwarmReplacesIPFS Result")
	s.T().Logf("\tblock %d %s -> %s", receipt.BlockNumber-1, beforeText, afterText)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP1577Suite) Test05OtherCodecsAreStoredVerbatim() {
	ipns, err := encoding.Hex.Decode("0xe5010170000f6170702e756e69737761702e6f7267")
	s.Require().NoError(err)
	setHash, err := s.setHashFn.EncodeCall(eip137.Namehash("eth").Bytes(), ipns)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setHash).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setContenthash reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	stored, err := s.eip1577.Contenthash(s.ctx, nil, NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Equal(ipns, stored)
	split, err := SplitContenthash(stored)
	s.Require().NoError(err)
	s.Require().Equal(uint64(0xe5), split.Codec)
	s.Require().Nil(split.CID)
	text, err := FormatContenthash(stored)
	s.Require().ErrorIs(err, ErrUnsupportedCodec)
	s.Require().Empty(text)

	s.T().Logf("EIP1577 Test05OtherCodecsAreStoredVerbatim Result")
	s.T().Logf("\tcodec 0x%x value %x stored as is; no EIP-1577 text form: %v", split.Codec, split.Value, err)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP1577Suite) Test06OnlyTheOwnerCanSetContenthash() {
	setHash, err := s.setHashFn.EncodeCall(eip137.Namehash("eth").Bytes(), []byte{0xe3, 0x01})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.resolver, setHash)
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, setHash)
	s.Require().NoError(err)
	unowned, err := s.setHashFn.EncodeCall(eip137.Namehash("foo.eth").Bytes(), []byte{0xe3, 0x01})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, unowned)
	s.Require().Error(err, "nobody owns foo.eth in the registry")

	s.T().Logf("EIP1577 Test06OnlyTheOwnerCanSetContenthash Result")
	s.T().Logf("\tsetContenthash from stranger %s and on unowned foo.eth revert; the eth owner simulates fine", s.stranger)
}

func (s *EIP1577Suite) Test07EmptyContenthashClearsIt() {
	clearHash, err := s.setHashFn.EncodeCall(eip137.Namehash("eth").Bytes(), []byte{})
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), clearHash).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setContenthash reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	contenthash, err := s.eip1577.Contenthash(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewContenthashRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().Empty(contenthash)

	s.T().Logf("EIP1577 Test07EmptyContenthashClearsIt Result")
	s.T().Logf("\tcontenthash(eth) at block %d = 0x", receipt.BlockNumber)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP1577Suite) Test08FallbackThrows() {
	addr, err := eip137.EncodeAddr(eip137.Namehash("eth"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, addr)
	s.Require().Error(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, nil)
	s.Require().Error(err)

	s.T().Logf("EIP1577 Test08FallbackThrows Result")
	s.T().Logf("\taddr(bytes32) and empty calldata revert: %v", err)
}

func (s *EIP1577Suite) Test09MainnetIPFSOfVitalikEth() {
	node := eip137.Namehash("vitalik.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	supported, err := s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(resolver, ContenthashInterfaceID))
	s.Require().NoError(err)
	s.Require().True(supported)
	contenthash, err := s.mainnet.Contenthash(s.ctx, nil, NewContenthashRequest(resolver, node))
	s.Require().NoError(err)
	split, err := SplitContenthash(contenthash)
	s.Require().NoError(err)
	s.Require().Equal(CodecIPFS, split.Codec)
	text, err := FormatContenthash(contenthash)
	s.Require().NoError(err)
	s.Require().True(strings.HasPrefix(text, "ipfs://"), text)
	parsed, err := ParseContenthash(text)
	s.Require().NoError(err)
	s.Require().Equal(contenthash, parsed)

	s.T().Logf("EIP1577 Test09MainnetIPFSOfVitalikEth Result")
	s.T().Logf("\tresolver %s (contenthash %t): %x = %s", resolver, supported, contenthash, text)
}

func (s *EIP1577Suite) Test10MainnetSwarmOfEnsEth() {
	node := eip137.Namehash("ens.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	contenthash, err := s.mainnet.Contenthash(s.ctx, nil, NewContenthashRequest(resolver, node))
	s.Require().NoError(err)
	split, err := SplitContenthash(contenthash)
	s.Require().NoError(err)
	s.Require().Equal(CodecSwarm, split.Codec)
	s.Require().Equal(ContentTypeSwarmManifest, split.CID.ContentType)
	s.Require().Equal(HashKeccak256, split.CID.HashFunction)
	text, err := FormatContenthash(contenthash)
	s.Require().NoError(err)
	s.Require().True(strings.HasPrefix(text, "bzz://"), text)

	s.T().Logf("EIP1577 Test10MainnetSwarmOfEnsEth Result")
	s.T().Logf("\tresolver %s: %x = %s", resolver, contenthash, text)
}

func (s *EIP1577Suite) Test11MainnetIPNSOfUniswapEthHasNoSpecTextForm() {
	node := eip137.Namehash("uniswap.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	contenthash, err := s.mainnet.Contenthash(s.ctx, nil, NewContenthashRequest(resolver, node))
	s.Require().NoError(err)
	split, err := SplitContenthash(contenthash)
	s.Require().NoError(err)
	s.Require().Equal(uint64(0xe5), split.Codec)
	s.Require().Nil(split.CID)
	_, err = FormatContenthash(contenthash)
	s.Require().ErrorIs(err, ErrUnsupportedCodec)

	s.T().Logf("EIP1577 Test11MainnetIPNSOfUniswapEthHasNoSpecTextForm Result")
	s.T().Logf("\tresolver %s: codec 0x%x value %x; %v", resolver, split.Codec, split.Value, err)
}
