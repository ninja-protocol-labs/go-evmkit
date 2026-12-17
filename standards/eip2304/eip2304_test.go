package eip2304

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

type EIP2304Suite struct {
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
	eip2304         *EIP2304
	mainnet         *EIP2304
	mainnetRegistry *eip137.EIP137
	mainnetENS      *types.Address
	setEthAddrFn    *abi.Function
	totalFee        *big.Int
}

func TestEIP2304Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP2304Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         150,
		Salt:                "go-evmkit-eip2304",
		RegistryCode:        testenv.EIP137RegistryMockByteCodeHex,
		ResolverCode:        testenv.EIP2304AddrResolverMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
	})
}

func (s *EIP2304Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip137 = eip137.New(s.client)
	s.eip2304 = New(s.client)
	mainnetClient := rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(mainnetClient)
	s.mainnetRegistry = eip137.New(mainnetClient)
	s.setEthAddrFn = abi.NewFunction("setAddr", abi.NewTypes(abi.Bytes32, abi.Address), nil)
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
	s.Require().True(resolverReceipt.Status, "EIP2304AddrResolverMock deploy reverted")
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

	s.T().Logf("SetupSuite: registry %s with eth owned by %s, addr resolver %s", s.registry, s.from, s.resolver)
}

func (s *EIP2304Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP2304Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP2304Suite) Test01ResolverReportsBothAddrProfiles() {
	multicoin, err := s.eip2304.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, AddressInterfaceID))
	s.Require().NoError(err)
	s.Require().True(multicoin)
	legacy, err := s.eip2304.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, eip137.AddrInterfaceID))
	s.Require().NoError(err)
	s.Require().True(legacy)
	self, err := s.eip2304.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0x01, 0xff, 0xc9, 0xa7}))
	s.Require().NoError(err)
	s.Require().True(self)
	invalid, err := s.eip2304.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.resolver, [4]byte{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("EIP2304 Test01ResolverReportsBothAddrProfiles Result")
	s.T().Logf("\taddr(bytes32,uint256) %t, addr(bytes32) %t, ERC-165 %t, 0xffffffff %t", multicoin, legacy, self, invalid)
}

func (s *EIP2304Suite) Test02UnsetCoinsAreEmpty() {
	bitcoin, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeBitcoin))
	s.Require().NoError(err)
	s.Require().Empty(bitcoin)
	ethereum, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeEthereum))
	s.Require().NoError(err)
	s.Require().Empty(ethereum)
	huge, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), ^uint64(0)))
	s.Require().NoError(err)
	s.Require().Empty(huge)
	legacy, err := s.eip137.Addr(s.ctx, nil, eip137.NewNodeRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	s.Require().True(legacy.IsZero())

	s.T().Logf("EIP2304 Test02UnsetCoinsAreEmpty Result")
	s.T().Logf("\tcoin 0, 60 and 2^64-1 on eth return empty bytes; addr(eth) = %s", legacy)
}

func (s *EIP2304Suite) Test03SetBitcoinAddressEmitsAddressChanged() {
	script, err := ParseAddress(CoinTypeBitcoin, "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa")
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip2304.SetAddr(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeBitcoin, script))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractAddressChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().True(events[0].Contract.Equal(s.resolver))
	s.Require().True(events[0].Node.Equal(eip137.Namehash("eth")))
	s.Require().Zero(events[0].CoinType.Sign())
	s.Require().Equal(script, events[0].NewAddress)
	addrChanges, err := eip137.ExtractAddrChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(addrChanges)

	before, err := s.eip2304.Addr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeBitcoin))
	s.Require().NoError(err)
	s.Require().Empty(before)
	after, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeBitcoin))
	s.Require().NoError(err)
	s.Require().Equal(script, after)
	text, err := FormatAddress(CoinTypeBitcoin, after)
	s.Require().NoError(err)
	s.Require().Equal("1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", text)
	litecoin, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeLitecoin))
	s.Require().NoError(err)
	s.Require().Empty(litecoin)

	s.T().Logf("EIP2304 Test03SetBitcoinAddressEmitsAddressChanged Result")
	s.T().Logf("\tAddressChanged(eth, 0, %x); block %d empty, now %s; litecoin still empty", events[0].NewAddress, receipt.BlockNumber-1, text)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP2304Suite) Test04SetCoin60AlsoEmitsAddrChanged() {
	ethereum, err := ParseAddress(CoinTypeEthereum, "0x314159265dD8dbb310642f98f50C066173C1259b")
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip2304.SetAddr(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeEthereum, ethereum))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractAddressChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Zero(events[0].CoinType.Cmp(big.NewInt(60)))
	s.Require().Equal(ethereum, events[0].NewAddress)
	addrChanges, err := eip137.ExtractAddrChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]eip137.AddrChangedEvent{*eip137.NewAddrChangedEvent(s.resolver, eip137.Namehash("eth"), types.MustNewAddressFromHex("0x314159265dD8dbb310642f98f50C066173C1259b"))}, addrChanges)
	s.Require().Len(receipt.Logs, 2)

	legacy, err := s.eip137.Addr(s.ctx, nil, eip137.NewNodeRequest(s.resolver, eip137.Namehash("eth")))
	s.Require().NoError(err)
	multicoin, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeEthereum))
	s.Require().NoError(err)
	s.Require().Equal(legacy.Bytes(), multicoin)
	text, err := FormatAddress(CoinTypeEthereum, multicoin)
	s.Require().NoError(err)
	s.Require().Equal(legacy.String(), text)
	classic, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeEthereumClassic))
	s.Require().NoError(err)
	s.Require().Empty(classic)

	s.T().Logf("EIP2304 Test04SetCoin60AlsoEmitsAddrChanged Result")
	s.T().Logf("\tAddressChanged(eth, 60) + AddrChanged(eth, %s); addr(eth) = addr(eth, 60) = %s; coin 61 empty", addrChanges[0].Addr, text)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP2304Suite) Test05LegacySetAddrAlsoEmitsAddressChanged() {
	target := types.MustNewAddressFromHex("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed")
	setAddr, err := s.setEthAddrFn.EncodeCall(eip137.Namehash("eth").Bytes(), target)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.resolver, big.NewInt(0), setAddr).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddr(bytes32,address) reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractAddressChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Zero(events[0].CoinType.Cmp(big.NewInt(60)))
	s.Require().Equal(target.Bytes(), events[0].NewAddress)
	addrChanges, err := eip137.ExtractAddrChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Equal([]eip137.AddrChangedEvent{*eip137.NewAddrChangedEvent(s.resolver, eip137.Namehash("eth"), target)}, addrChanges)

	multicoin, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeEthereum))
	s.Require().NoError(err)
	s.Require().Equal(target.Bytes(), multicoin)
	bitcoin, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeBitcoin))
	s.Require().NoError(err)
	s.Require().NotEmpty(bitcoin, "other coins are untouched")

	s.T().Logf("EIP2304 Test05LegacySetAddrAlsoEmitsAddressChanged Result")
	s.T().Logf("\tsetAddr(eth, %s) -> AddressChanged(eth, 60, %x) + AddrChanged; bitcoin kept %x", target, events[0].NewAddress, bitcoin)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP2304Suite) Test06NonEVMEncodingsRoundTripOnChain() {
	node := eip137.Namehash("eth")
	bitcoinCash, err := ParseAddress(CoinTypeBitcoinCash, "bitcoincash:ppm2qsznhks23z7629mms6s4cwef74vcwvn0h829pq")
	s.Require().NoError(err)
	ripple, err := ParseAddress(CoinTypeRipple, "X7qvLs7gSnNoKvZzNWUT2e8st17QPY64PPe7zriLNuJszeg")
	s.Require().NoError(err)
	taproot, err := ParseAddress(CoinTypeBitcoin, "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0")
	s.Require().NoError(err)

	bitcoinCashTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	bitcoinCashTx, err := s.eip2304.SetAddr(s.ctx, bind.NewTransactOptions(s.key, bitcoinCashTmpl), NewSetAddrRequest(s.resolver, node, CoinTypeBitcoinCash, bitcoinCash))
	s.Require().NoError(err)
	bitcoinCashHash, err := bitcoinCashTx.Hash()
	s.Require().NoError(err)
	bitcoinCashReceipt, err := tx.WaitForReceipt(s.ctx, s.client, bitcoinCashHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(bitcoinCashReceipt.Status, "setAddr bitcoin cash reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(bitcoinCashReceipt.EffectiveGasPrice, new(big.Int).SetUint64(bitcoinCashReceipt.GasUsed)))
	rippleTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	rippleTx, err := s.eip2304.SetAddr(s.ctx, bind.NewTransactOptions(s.key, rippleTmpl), NewSetAddrRequest(s.resolver, node, CoinTypeRipple, ripple))
	s.Require().NoError(err)
	rippleHash, err := rippleTx.Hash()
	s.Require().NoError(err)
	rippleReceipt, err := tx.WaitForReceipt(s.ctx, s.client, rippleHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(rippleReceipt.Status, "setAddr ripple reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(rippleReceipt.EffectiveGasPrice, new(big.Int).SetUint64(rippleReceipt.GasUsed)))
	taprootTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	taprootTx, err := s.eip2304.SetAddr(s.ctx, bind.NewTransactOptions(s.key, taprootTmpl), NewSetAddrRequest(s.resolver, node, CoinTypeBitcoin, taproot))
	s.Require().NoError(err)
	taprootHash, err := taprootTx.Hash()
	s.Require().NoError(err)
	taprootReceipt, err := tx.WaitForReceipt(s.ctx, s.client, taprootHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(taprootReceipt.Status, "setAddr taproot reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(taprootReceipt.EffectiveGasPrice, new(big.Int).SetUint64(taprootReceipt.GasUsed)))

	storedBitcoinCash, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, node, CoinTypeBitcoinCash))
	s.Require().NoError(err)
	s.Require().Equal("a91476a04053bda0a88bda5177b86a15c3b29f55987387", encoding.Hex.Encode(storedBitcoinCash))
	bitcoinCashText, err := FormatAddress(CoinTypeBitcoinCash, storedBitcoinCash)
	s.Require().NoError(err)
	s.Require().Equal("bitcoincash:ppm2qsznhks23z7629mms6s4cwef74vcwvn0h829pq", bitcoinCashText)
	storedRipple, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, node, CoinTypeRipple))
	s.Require().NoError(err)
	s.Require().Equal("05444b4e9c06f24296074f7bc48f92a97916c6dc5ea9000000000000000000", encoding.Hex.Encode(storedRipple))
	rippleText, err := FormatAddress(CoinTypeRipple, storedRipple)
	s.Require().NoError(err)
	s.Require().Equal("X7qvLs7gSnNoKvZzNWUT2e8st17QPY64PPe7zriLNuJszeg", rippleText)
	storedTaproot, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, node, CoinTypeBitcoin))
	s.Require().NoError(err)
	s.Require().Equal("512079be667ef9dcbbac55a06295ce870b07029bfcdb2dce28d959f2815b16f81798", encoding.Hex.Encode(storedTaproot))
	taprootText, err := FormatAddress(CoinTypeBitcoin, storedTaproot)
	s.Require().NoError(err)
	s.Require().Equal("bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0", taprootText)
	previous, err := s.eip2304.Addr(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(taprootReceipt.BlockNumber-1)), NewAddrRequest(s.resolver, node, CoinTypeBitcoin))
	s.Require().NoError(err)
	s.Require().Equal("76a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac", encoding.Hex.Encode(previous), "the taproot write replaced the P2PKH one")

	s.T().Logf("EIP2304 Test06NonEVMEncodingsRoundTripOnChain Result")
	s.T().Logf("\tbch %s, xrp %s, btc %s (replaced %x)", bitcoinCashText, rippleText, taprootText, previous)
	s.T().Logf("\tTx: %s (gas %d), %s (gas %d), %s (gas %d)", bitcoinCashHash, bitcoinCashReceipt.GasUsed, rippleHash, rippleReceipt.GasUsed, taprootHash, taprootReceipt.GasUsed)
}

func (s *EIP2304Suite) Test07OnlyTheOwnerCanSetAddr() {
	setAddr, err := EncodeSetAddr(eip137.Namehash("eth"), CoinTypeDogecoin, []byte{0x76, 0xa9})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.stranger), s.resolver, setAddr)
	s.Require().Error(err)
	_, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, setAddr)
	s.Require().NoError(err)
	unowned, err := EncodeSetAddr(eip137.Namehash("foo.eth"), CoinTypeDogecoin, []byte{0x76, 0xa9})
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, unowned)
	s.Require().Error(err, "nobody owns foo.eth in the registry")

	s.T().Logf("EIP2304 Test07OnlyTheOwnerCanSetAddr Result")
	s.T().Logf("\tsetAddr from stranger %s and on unowned foo.eth revert; the eth owner simulates fine", s.stranger)
}

func (s *EIP2304Suite) Test08EmptyAddressClearsExceptCoin60() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.eip2304.SetAddr(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewSetAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeRipple, nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setAddr reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	events, err := ExtractAddressChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Require().Empty(events[0].NewAddress)
	ripple, err := s.eip2304.Addr(s.ctx, nil, NewAddrRequest(s.resolver, eip137.Namehash("eth"), CoinTypeRipple))
	s.Require().NoError(err)
	s.Require().Empty(ripple)

	clearEthereum, err := EncodeSetAddr(eip137.Namehash("eth"), CoinTypeEthereum, nil)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, clearEthereum)
	s.Require().Error(err, "the spec example's bytesToAddress requires 20 bytes for coin 60")
	shortEthereum, err := EncodeSetAddr(eip137.Namehash("eth"), CoinTypeEthereum, make([]byte, 19))
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.resolver, shortEthereum)
	s.Require().Error(err)

	s.T().Logf("EIP2304 Test08EmptyAddressClearsExceptCoin60 Result")
	s.T().Logf("\tcoin 144 cleared; empty or 19-byte coin 60 reverts in the example resolver: %v", err)
	s.T().Logf("\tTx: %s (gas %d)", hash, receipt.GasUsed)
}

func (s *EIP2304Suite) Test09FallbackThrows() {
	text, err := abi.NewFunction("text", abi.NewTypes(abi.Bytes32, abi.String), abi.NewTypes(abi.String)).EncodeCall(eip137.Namehash("eth").Bytes(), "url")
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, text)
	s.Require().Error(err)
	_, err = bind.Call(s.ctx, s.client, nil, s.resolver, nil)
	s.Require().Error(err)

	s.T().Logf("EIP2304 Test09FallbackThrows Result")
	s.T().Logf("\ttext(bytes32,string) and empty calldata revert: %v", err)
}

func (s *EIP2304Suite) Test10MainnetMulticoinRecordsOfBrantlyEth() {
	node := eip137.Namehash("brantly.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	s.Require().False(resolver.IsZero())
	supported, err := s.mainnet.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(resolver, AddressInterfaceID))
	s.Require().NoError(err)
	s.Require().True(supported)

	bitcoin, err := s.mainnet.Addr(s.ctx, nil, NewAddrRequest(resolver, node, CoinTypeBitcoin))
	s.Require().NoError(err)
	bitcoinText, err := FormatAddress(CoinTypeBitcoin, bitcoin)
	s.Require().NoError(err)
	s.Require().Equal("bc1qjqg9slurvjukfl92wp58y94480fvh4uc2pwa6n", bitcoinText)
	dogecoin, err := s.mainnet.Addr(s.ctx, nil, NewAddrRequest(resolver, node, CoinTypeDogecoin))
	s.Require().NoError(err)
	dogecoinText, err := FormatAddress(CoinTypeDogecoin, dogecoin)
	s.Require().NoError(err)
	s.Require().Equal("DQ5kE8puJbqdCw424QXM6hR9rn1argyM6z", dogecoinText)
	ethereum, err := s.mainnet.Addr(s.ctx, nil, NewAddrRequest(resolver, node, CoinTypeEthereum))
	s.Require().NoError(err)
	legacy, err := s.mainnetRegistry.Addr(s.ctx, nil, eip137.NewNodeRequest(resolver, node))
	s.Require().NoError(err)
	s.Require().Equal(legacy.Bytes(), ethereum)
	ripple, err := s.mainnet.Addr(s.ctx, nil, NewAddrRequest(resolver, node, CoinTypeRipple))
	s.Require().NoError(err)
	s.Require().Empty(ripple)

	s.T().Logf("EIP2304 Test10MainnetMulticoinRecordsOfBrantlyEth Result")
	s.T().Logf("\tresolver %s (multicoin %t): btc %s, doge %s, eth %s = addr(); xrp empty", resolver, supported, bitcoinText, dogecoinText, legacy)
}
