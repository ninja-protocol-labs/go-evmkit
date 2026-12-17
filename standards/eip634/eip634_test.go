package eip634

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

type EIP634Suite struct {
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
	eip634          *EIP634
	mainnet         *EIP634
	mainnetRegistry *eip137.EIP137
	mainnetENS      *types.Address
	setTextFn       *abi.Function
	totalFee        *big.Int
}

func TestEIP634Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP634Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-eip634",
		RegistryCode:        testenv.EIP137RegistryMockByteCodeHex,
		ResolverCode:        testenv.EIP634TextResolverMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
	})
}

func (s *EIP634Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip137 = eip137.New(s.client)
	s.eip634 = New(s.client)
	mainnetClient := rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(mainnetClient)
	s.mainnetRegistry = eip137.New(mainnetClient)
	s.setTextFn = abi.NewFunction("setText", abi.NewTypes(abi.Bytes32, abi.String, abi.String), nil)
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
	s.Require().True(resolverReceipt.Status, "EIP634TextResolverMock deploy reverted")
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

	s.T().Logf("SetupSuite: registry %s with eth owned by %s, text resolver %s", s.registry, s.from, s.resolver)
}

func (s *EIP634Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP634Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP634Suite) Test01ResolverReportsIERC634() {
	text, err := s.eip634.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, TextInterfaceID))
	s.Require().NoError(err)
	s.Require().True(text)
	self, err := s.eip634.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0x01, 0xff, 0xc9, 0xa7}))
	s.Require().NoError(err)
	s.Require().True(self)
	addr, err := s.eip634.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, eip137.AddrInterfaceID))
	s.Require().NoError(err)
	s.Require().False(addr)
	invalid, err := s.eip634.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("EIP634 Test01ResolverReportsIERC634 Result")
	s.T().Logf("\ttext %t, ERC-165 %t, addr %t, 0xffffffff %t", text, self, addr, invalid)
}

func (s *EIP634Suite) Test02UnsetKeysAreEmpty() {
	for _, key := range []string{KeyURL, KeyTwitter, "", "com.example.unset"} {
		text, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("eth"), key))
		s.Require().NoError(err)
		s.Require().Empty(text, key)
	}

	s.T().Logf("EIP634 Test02UnsetKeysAreEmpty Result")
	s.T().Logf("\turl, com.twitter, \"\" and com.example.unset on eth all return \"\"")
}

func (s *EIP634Suite) Test03SetTextIsReadBackPerKey() {
	setURL, err := s.setTextFn.EncodeCall(eip137.Namehash("eth").Bytes(), KeyURL, "https://go-evmkit.test")
	s.Require().NoError(err)
	urlCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setURL).WithGasLimitBuffer(s.LimitBuffer)
	urlHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), urlCfg, s.key)
	s.Require().NoError(err)
	urlReceipt, err := tx.WaitForReceipt(s.ctx, s.client, urlHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(urlReceipt.Status, "setText url reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(urlReceipt.EffectiveGasPrice, new(big.Int).SetUint64(urlReceipt.GasUsed)))

	setTwitter, err := s.setTextFn.EncodeCall(eip137.Namehash("eth").Bytes(), KeyTwitter, "ξ-go-evmkit 🦊")
	s.Require().NoError(err)
	twitterCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setTwitter).WithGasLimitBuffer(s.LimitBuffer)
	twitterHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), twitterCfg, s.key)
	s.Require().NoError(err)
	twitterReceipt, err := tx.WaitForReceipt(s.ctx, s.client, twitterHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(twitterReceipt.Status, "setText com.twitter reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(twitterReceipt.EffectiveGasPrice, new(big.Int).SetUint64(twitterReceipt.GasUsed)))

	before, err := s.eip634.Text(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(urlReceipt.BlockNumber-1)), NewTextRequest(s.resolver, eip137.Namehash("eth"), KeyURL))
	s.Require().NoError(err)
	s.Require().Empty(before)
	url, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("eth"), KeyURL))
	s.Require().NoError(err)
	s.Require().Equal("https://go-evmkit.test", url)
	twitter, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("eth"), KeyTwitter))
	s.Require().NoError(err)
	s.Require().Equal("ξ-go-evmkit 🦊", twitter)
	upper, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("eth"), "URL"))
	s.Require().NoError(err)
	s.Require().Empty(upper, "keys are case-sensitive")
	legacy, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("eth"), LegacyKeyTwitter))
	s.Require().NoError(err)
	s.Require().Empty(legacy)
	other, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("foo.eth"), KeyURL))
	s.Require().NoError(err)
	s.Require().Empty(other)

	s.T().Logf("EIP634 Test03SetTextIsReadBackPerKey Result")
	s.T().Logf("\turl block %d = %q, now %q; com.twitter %q; URL %q, vnd.twitter %q, foo.eth url %q", urlReceipt.BlockNumber-1, before, url, twitter, upper, legacy, other)
	s.T().Logf("\tTx: %s (gas %d), %s (gas %d)", urlHash, urlReceipt.GasUsed, twitterHash, twitterReceipt.GasUsed)
}

func (s *EIP634Suite) Test04OnlyTheOwnerCanSetText() {
	setText, err := s.setTextFn.EncodeCall(eip137.Namehash("eth").Bytes(), KeyURL, "https://evil.test")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.resolver, setText)
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, setText)
	s.Require().NoError(err)
	unowned, err := s.setTextFn.EncodeCall(eip137.Namehash("foo.eth").Bytes(), KeyURL, "https://evil.test")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, unowned)
	s.Require().Error(err, "nobody owns foo.eth in the registry")

	s.T().Logf("EIP634 Test04OnlyTheOwnerCanSetText Result")
	s.T().Logf("\tsetText from stranger %s and on unowned foo.eth revert; the eth owner simulates fine", s.stranger)
}

func (s *EIP634Suite) Test05EmptyValueClearsTheKey() {
	clearURL, err := s.setTextFn.EncodeCall(eip137.Namehash("eth").Bytes(), KeyURL, "")
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), clearURL).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setText reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	url, err := s.eip634.Text(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewTextRequest(s.resolver, eip137.Namehash("eth"), KeyURL))
	s.Require().NoError(err)
	s.Require().Empty(url)
	twitter, err := s.eip634.Text(s.ctx, nil, NewTextRequest(s.resolver, eip137.Namehash("eth"), KeyTwitter))
	s.Require().NoError(err)
	s.Require().Equal("ξ-go-evmkit 🦊", twitter, "other keys are untouched")

	s.T().Logf("EIP634 Test05EmptyValueClearsTheKey Result")
	s.T().Logf("\turl now %q; com.twitter still %q", url, twitter)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP634Suite) Test06FallbackThrows() {
	addr, err := eip137.EncodeAddr(eip137.Namehash("eth"))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, addr)
	s.Require().Error(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, nil)
	s.Require().Error(err)

	s.T().Logf("EIP634 Test06FallbackThrows Result")
	s.T().Logf("\taddr(bytes32) and empty calldata revert: %v", err)
}

func (s *EIP634Suite) Test07MainnetTextRecordsOfVitalikEth() {
	node := eip137.Namehash("vitalik.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	supported, err := s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(resolver, TextInterfaceID))
	s.Require().NoError(err)
	s.Require().True(supported)

	url, err := s.mainnet.Text(s.ctx, nil, NewTextRequest(resolver, node, KeyURL))
	s.Require().NoError(err)
	s.Require().Equal("https://vitalik.ca", url)
	twitter, err := s.mainnet.Text(s.ctx, nil, NewTextRequest(resolver, node, KeyTwitter))
	s.Require().NoError(err)
	s.Require().Equal("VitalikButerin", twitter)
	github, err := s.mainnet.Text(s.ctx, nil, NewTextRequest(resolver, node, KeyGitHub))
	s.Require().NoError(err)
	s.Require().Equal("vbuterin", github)
	avatar, err := s.mainnet.Text(s.ctx, nil, NewTextRequest(resolver, node, KeyAvatar))
	s.Require().NoError(err)
	s.Require().NotEmpty(avatar)
	unset, err := s.mainnet.Text(s.ctx, nil, NewTextRequest(resolver, node, "com.example.go-evmkit-unset"))
	s.Require().NoError(err)
	s.Require().Empty(unset)

	s.T().Logf("EIP634 Test07MainnetTextRecordsOfVitalikEth Result")
	s.T().Logf("\tresolver %s (text profile %t): url %q, com.twitter %q, com.github %q, avatar %q", resolver, supported, url, twitter, github, avatar)
}
