package erc7598

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/arbitrum/nodeinterface"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip2098"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256k1"
)

type ERC7598Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	NicksFactoryHex     string
	NodeInterfaceHex    string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	LibraryByteCode     string
	TokenByteCode       string
	LinkPlaceholder     string
	WalletByteCode      string
	Salt                *types.Hash
	Name                string
	Symbol              string
	Currency            string
	Decimals            uint8
	MintValue           *big.Int
	Value               *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client         rpc.Client
	erc7598        *ERC7598
	nodeInterface  *types.Address
	relayerKey     *types.PrivateKey
	relayer        *types.Address
	authorizerKey  *types.PrivateKey
	authorizer     *types.Address
	recipientKey   *types.PrivateKey
	recipient      *types.Address
	walletOwnerKey *types.PrivateKey
	walletOwner    *types.Address
	library        *types.Address
	token          *types.Address
	wallet         *types.Address
	domain         *eip712.Domain

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestERC7598Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7598Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NodeInterfaceHex:    c.Addresses.Protocol.Arbitrum.NodeInterface,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		LibraryByteCode:     testenv.SignatureCheckerByteCodeHex,
		TokenByteCode:       testenv.FiatTokenV2_2ByteCodeHex,
		LinkPlaceholder:     testenv.FiatTokenV2_2SignatureCheckerPlaceholder,
		WalletByteCode:      testenv.ERC1271WalletByteCodeHex,
		Salt:                core.Keccak256([]byte("go-evmkit-erc7598-fiattoken-v2.2")),
		Name:                "evmkit test USDC",
		Symbol:              "EVKUSDC",
		Currency:            "USD",
		Decimals:            6,
		MintValue:           big.NewInt(1_000_000_000_000),
		Value:               big.NewInt(100_000),
	})
}

func (s *ERC7598Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7598 = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)
	if s.NodeInterfaceHex != "" {
		nodeInterface, err := types.NewAddressFromHex(s.NodeInterfaceHex)
		s.Require().NoError(err)
		s.nodeInterface = nodeInterface
	}

	relayerKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.relayerKey = relayerKey
	s.relayer = core.PubkeyToAddress(relayerKey.PublicKey())
	s.authorizerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.authorizer = core.PubkeyToAddress(s.authorizerKey.PublicKey())
	s.recipientKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.recipient = core.PubkeyToAddress(s.recipientKey.PublicKey())
	s.walletOwnerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.walletOwner = core.PubkeyToAddress(s.walletOwnerKey.PublicKey())

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	chainID, err := encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	s.Require().Zero(s.ChainID.Cmp(chainID), "testenv chain id does not match the RPC")
	var relayerNativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.relayer.String(), rpc.BlockTagLatest, &relayerNativeHex)))
	s.T().Logf("SetupSuite: chainId %s, relayer %s holds %s wei", s.ChainID, s.relayer, relayerNativeHex)
	s.T().Logf("SetupSuite: authorizer %s, recipient %s, wallet owner %s (fresh keys, never funded)", s.authorizer, s.recipient, s.walletOwner)

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployer := deploy.NewNicksDeployer(s.client)
	libraryCode, err := encoding.Hex.Decode(s.LibraryByteCode)
	s.Require().NoError(err)
	libraryRequest := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(libraryCode, nil, nil), salt))
	s.library, err = deployer.DeployAddress(libraryRequest)
	s.Require().NoError(err)
	s.Require().Equal(2, strings.Count(s.TokenByteCode, s.LinkPlaceholder))
	tokenCode, err := encoding.Hex.Decode(strings.ReplaceAll(s.TokenByteCode, s.LinkPlaceholder, strings.TrimPrefix(strings.ToLower(s.library.String()), "0x")))
	s.Require().NoError(err)
	tokenRequest := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(tokenCode, nil, nil), salt))
	s.token, err = deployer.DeployAddress(tokenRequest)
	s.Require().NoError(err)
	walletCode, err := encoding.Hex.Decode(s.WalletByteCode)
	s.Require().NoError(err)
	walletRequest := deploy.NewCreate2Request(factory, deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(walletCode, abi.NewTypes(abi.Address), []any{s.walletOwner}), salt))
	s.wallet, err = deployer.DeployAddress(walletRequest)
	s.Require().NoError(err)

	for _, d := range []struct {
		name    string
		request *deploy.Create2Request
		address *types.Address
	}{
		{"SignatureChecker library", libraryRequest, s.library},
		{"FiatTokenV2_2", tokenRequest, s.token},
		{"ERC1271WalletMock", walletRequest, s.wallet},
	} {
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), d.request)
		s.Require().NoError(err, d.name)
		hash, err := signed.Hash()
		s.Require().NoError(err, d.name)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err, d.name)
		s.Require().True(receipt.Status, "%s deploy reverted", d.name)
		price := receipt.EffectiveGasPrice
		s.Require().NotNil(price)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", d.address.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			code, err := encoding.Hex.Decode(codeHex)
			return err == nil && len(code) > 0
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at %s %s", d.name, d.address)
		s.T().Logf("SetupSuite: deployed %s at %s, tx %s, block %d, gas used %d, fee %s wei", d.name, d.address, hash, receipt.BlockNumber, receipt.GasUsed, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	}
	s.T().Logf("SetupSuite: Nick's factory %s, salt %s, token init code %d bytes linked to %s", factory, encoding.Hex.EncodePrefixed(salt[:]), len(tokenCode), s.library)

	initializeData, err := abi.NewFunction("initialize", abi.NewTypes(abi.String, abi.String, abi.String, abi.Uint8, abi.Address, abi.Address, abi.Address, abi.Address), nil).EncodeCall(s.Name, s.Symbol, s.Currency, s.Decimals, s.relayer, s.relayer, s.relayer, s.relayer)
	s.Require().NoError(err)
	initializeV2Data, err := abi.NewFunction("initializeV2", abi.NewTypes(abi.String), nil).EncodeCall(s.Name)
	s.Require().NoError(err)
	initializeV21Data, err := abi.NewFunction("initializeV2_1", abi.NewTypes(abi.Address), nil).EncodeCall(s.relayer)
	s.Require().NoError(err)
	initializeV22Data, err := abi.NewFunction("initializeV2_2", abi.NewTypes(abi.Slice(abi.Address), abi.String), nil).EncodeCall([]types.Address{}, s.Symbol)
	s.Require().NoError(err)
	configureMinterData, err := abi.NewFunction("configureMinter", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.relayer, new(big.Int).Mul(s.MintValue, big.NewInt(2)))
	s.Require().NoError(err)
	mintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	mintAuthorizerData, err := mintFn.EncodeCall(s.authorizer, s.MintValue)
	s.Require().NoError(err)
	mintWalletData, err := mintFn.EncodeCall(s.wallet, s.MintValue)
	s.Require().NoError(err)

	for _, step := range []struct {
		name string
		data []byte
	}{
		{"initialize", initializeData},
		{"initializeV2", initializeV2Data},
		{"initializeV2_1", initializeV21Data},
		{"initializeV2_2", initializeV22Data},
		{"configureMinter", configureMinterData},
		{"mint to authorizer", mintAuthorizerData},
		{"mint to wallet", mintWalletData},
	} {
		cfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), step.data).WithGasLimitBuffer(s.LimitBuffer)
		hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.relayerKey)
		s.Require().NoError(err, step.name)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err, step.name)
		s.Require().True(receipt.Status, "%s reverted", step.name)
		price := receipt.EffectiveGasPrice
		s.Require().NotNil(price)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
		s.T().Logf("SetupSuite: %s tx %s, block %d, gas used %d", step.name, hash, receipt.BlockNumber, receipt.GasUsed)
	}

	s.domain = eip712.NewDomain(s.Name, "2", s.ChainID, s.token, nil)
	separator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	onchain, err := erc2612.New(s.client).DomainSeparator(s.ctx, nil, erc2612.NewDomainSeparatorRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(onchain), "domain separator %s, token reports %s", separator, onchain)
	for _, holder := range []*types.Address{s.authorizer, s.wallet} {
		balance, err := s.erc7598.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, holder))
		s.Require().NoError(err)
		s.Require().Zero(s.MintValue.Cmp(balance))
	}
	s.T().Logf("SetupSuite: domain name %q, version %q, chainId %s, verifyingContract %s, separator %s", s.domain.Name, s.domain.Version, s.domain.ChainID, s.domain.VerifyingContract, separator)
	s.T().Logf("SetupSuite: authorizer and wallet each hold %s", s.MintValue)
}

func (s *ERC7598Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(s.T().Context(), s.Timeout)
	defer cancel()

	if s.token != nil && s.domain != nil {
		for _, holder := range []struct {
			address *types.Address
			key     *types.PrivateKey
			wallet  bool
		}{
			{s.authorizer, s.authorizerKey, false},
			{s.recipient, s.recipientKey, false},
			{s.wallet, s.walletOwnerKey, true},
		} {
			balance, err := erc20.New(s.client).BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, holder.address))
			s.Require().NoError(err)
			if balance.Sign() == 0 {
				continue
			}
			nonce, err := erc3009.NewNonce()
			s.Require().NoError(err)
			authorization := erc3009.NewTransferWithAuthorization(holder.address, s.relayer, balance, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
			digest, err := authorization.Hash(s.domain)
			s.Require().NoError(err)
			sig, err := holder.key.Sign(digest)
			s.Require().NoError(err)
			signed, err := s.erc7598.TransferWithSignature(ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
			s.Require().NoError(err)
			hash, err := signed.Hash()
			s.Require().NoError(err)
			receipt, err := tx.WaitForReceipt(ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(receipt.Status, "sweep reverted")
			price := receipt.EffectiveGasPrice
			s.Require().NotNil(price)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
			s.mu.Unlock()
			s.T().Logf("TearDownSuite: swept %s from %s (contract wallet %t) to the relayer (tx %s)", balance, holder.address, holder.wallet, hash)
		}

		balance, err := erc20.New(s.client).BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, s.relayer))
		s.Require().NoError(err)
		if balance.Sign() > 0 {
			burnData, err := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil).EncodeCall(balance)
			s.Require().NoError(err)
			burnCfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
			burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.relayerKey)
			s.Require().NoError(err)
			burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.mu.Unlock()
			s.T().Logf("TearDownSuite: relayer burned %s (tx %s)", balance, burnHash)
		}
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC7598Suite total fee spent by the relayer: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7598Suite) Test01TypehashesAndDomainMatchTheSpec() {
	var client IERC7598 = s.erc7598

	transferTypehash, err := client.TransferWithAuthorizationTypehash(s.ctx, nil, NewTransferWithAuthorizationTypehashRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(transferTypehash.Equal(erc3009.TransferWithAuthorizationTypehash()))
	receiveTypehash, err := client.ReceiveWithAuthorizationTypehash(s.ctx, nil, NewReceiveWithAuthorizationTypehashRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(receiveTypehash.Equal(erc3009.ReceiveWithAuthorizationTypehash()))
	cancelTypehash, err := client.CancelAuthorizationTypehash(s.ctx, nil, NewCancelAuthorizationTypehashRequest(s.token))
	s.Require().NoError(err)
	s.Require().True(cancelTypehash.Equal(erc3009.CancelAuthorizationTypehash()))

	versionData, err := bind.Call(s.ctx, s.client, nil, s.token, abi.NewFunction("version", nil, abi.NewTypes(abi.String)).SelectorBytes())
	s.Require().NoError(err)
	version, err := abi.NewFunction("version", nil, abi.NewTypes(abi.String)).DecodeSingleReturn[string](versionData)
	s.Require().NoError(err)
	s.Require().Equal(s.domain.Version, version)
	name, err := client.Name(s.ctx, nil, erc20.NewNameRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(s.Name, name)
	symbol, err := client.Symbol(s.ctx, nil, erc20.NewSymbolRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(s.Symbol, symbol)
	decimals, err := client.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(s.Decimals, decimals)
	separator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)

	s.T().Logf("ERC7598 Test01TypehashesAndDomainMatchTheSpec Result")
	s.T().Logf("\tToken %s: name %q, symbol %q, decimals %d, version %q, separator %s", s.token, name, symbol, decimals, version, separator)
	s.T().Logf("\tTypehashes read from chain: Transfer %s, Receive %s, Cancel %s", transferTypehash, receiveTypehash, cancelTypehash)
}

func (s *ERC7598Suite) Test02RelayerSubmitsEOATransferWithSignature() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	signature := sig.LegacyBytes()
	s.Require().Len(signature, 65)
	fromBefore, err := s.erc7598.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	toBefore, err := s.erc7598.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.recipient))
	s.Require().NoError(err)
	s.T().Logf("Test02: authorization from %s to %s value %s validBefore %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, authorization.ValidBefore, nonce, digest)
	s.T().Logf("Test02: packed signature %s (v %d), balances before: authorizer %s, recipient %s", encoding.Hex.EncodePrefixed(signature), signature[64], fromBefore, toBefore)

	signed, err := s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, signature))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.Require().Equal("0xcf092995", encoding.Hex.EncodePrefixed(signed.(*core.DynamicFeeTx).Data[:4]))
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferWithAuthorization(bytes) reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()
	s.T().Logf("Test02: relayer tx %s, block %d, gas used %d, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, len(receipt.Logs))

	used, err := erc3009.ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(used, 1)
	s.Require().True(used[0].Contract.Equal(s.token))
	s.Require().True(used[0].Authorizer.Equal(s.authorizer))
	s.Require().True(used[0].Nonce.Equal(nonce))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.authorizer))
	s.Require().True(transfers[0].To.Equal(s.recipient))
	s.Require().Zero(s.Value.Cmp(transfers[0].Value))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	state, err := s.erc7598.AuthorizationState(s.ctx, atBlock, erc3009.NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().True(state)
	fromAfter, err := s.erc7598.BalanceOf(s.ctx, atBlock, erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(fromBefore, s.Value).Cmp(fromAfter))
	toAfter, err := s.erc7598.BalanceOf(s.ctx, atBlock, erc20.NewBalanceOfRequest(s.token, s.recipient))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(toBefore, s.Value).Cmp(toAfter))
	var nativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.authorizer.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeHex)))
	s.Require().Equal("0x0", nativeHex, "the authorizer must not pay gas")

	s.T().Logf("ERC7598 Test02RelayerSubmitsEOATransferWithSignature Result")
	s.T().Logf("\tEOA %s moved %s to %s with a 65-byte bytes signature, relayer %s paid tx %s (block %d, gas %d)", s.authorizer, s.Value, s.recipient, s.relayer, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tBalances: authorizer %s -> %s, recipient %s -> %s; authorizationState %t", fromBefore, fromAfter, toBefore, toAfter, state)
}

func (s *ERC7598Suite) Test03BothOverloadsShareTheNonce() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	signed, err := s.erc7598.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc3009.NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferWithAuthorization(v, r, s) reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()
	s.T().Logf("Test03: v/r/s overload tx %s, block %d, gas used %d, nonce %s", hash, receipt.BlockNumber, receipt.GasUsed, nonce)

	var replayErr error
	s.Require().Eventually(func() bool {
		_, replayErr = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
		return replayErr != nil
	}, 20*time.Second, s.ReceiptPollInterval)
	s.Require().ErrorIs(replayErr, erc3009.ErrUsedAuthorization)
	_, vrsReplayErr := s.erc7598.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc3009.NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(vrsReplayErr, erc3009.ErrUsedAuthorization)

	s.T().Logf("ERC7598 Test03BothOverloadsShareTheNonce Result")
	s.T().Logf("\tSettled via v/r/s (tx %s); replay via bytes overload: %v", hash, replayErr)
	s.T().Logf("\tReplay via v/r/s overload: %v", vrsReplayErr)
}

func (s *ERC7598Suite) Test04PayeeSubmitsReceiveWithSignature() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewReceiveWithAuthorization(s.authorizer, s.relayer, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	payeeBefore, err := s.erc7598.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.relayer))
	s.Require().NoError(err)

	signed, err := s.erc7598.ReceiveWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewReceiveWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.Require().Equal("0x88b7ab63", encoding.Hex.EncodePrefixed(signed.(*core.DynamicFeeTx).Data[:4]))
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "receiveWithAuthorization(bytes) reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	used, err := erc3009.ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(used, 1)
	s.Require().True(used[0].Nonce.Equal(nonce))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(s.relayer))
	payeeAfter, err := s.erc7598.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.token, s.relayer))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(payeeBefore, s.Value).Cmp(payeeAfter))

	s.T().Logf("ERC7598 Test04PayeeSubmitsReceiveWithSignature Result")
	s.T().Logf("\tPayee %s pulled %s from %s (tx %s, block %d, gas %d), balance %s -> %s", s.relayer, s.Value, s.authorizer, hash, receipt.BlockNumber, receipt.GasUsed, payeeBefore, payeeAfter)
}

func (s *ERC7598Suite) Test05ReceiveRejectsCallerOtherThanPayee() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewReceiveWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	failedTx, err := s.erc7598.ReceiveWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewReceiveWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().ErrorIs(err, erc20.ErrInvalidReceiver)
	s.Require().ErrorContains(err, "FiatTokenV2: caller must be the payee")
	s.Require().Nil(failedTx)
	state, err := s.erc7598.AuthorizationState(s.ctx, nil, erc3009.NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().False(state)

	s.T().Logf("ERC7598 Test05ReceiveRejectsCallerOtherThanPayee Result")
	s.T().Logf("\tRelayer %s submitting a receive for payee %s: %v", s.relayer, s.recipient, err)
}

func (s *ERC7598Suite) Test06ContractWalletTransfersWithERC1271Signature() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.wallet, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	ownerSig, err := s.walletOwnerKey.Sign(digest)
	s.Require().NoError(err)
	isValidData, err := abi.NewFunction("isValidSignature", abi.NewTypes(abi.Bytes32, abi.Bytes), abi.NewTypes(abi.Bytes4)).EncodeCall(digest.Bytes(), ownerSig.LegacyBytes())
	s.Require().NoError(err)
	magic, err := bind.Call(s.ctx, s.client, nil, s.wallet, isValidData)
	s.Require().NoError(err)
	s.Require().Equal("0x1626ba7e", encoding.Hex.EncodePrefixed(magic[:4]))
	walletBefore, err := s.erc7598.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.wallet))
	s.Require().NoError(err)
	s.T().Logf("Test06: wallet %s owned by %s, digest %s, isValidSignature -> %s", s.wallet, s.walletOwner, digest, encoding.Hex.EncodePrefixed(magic[:4]))

	signed, err := s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, ownerSig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "contract wallet transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	used, err := erc3009.ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(used, 1)
	s.Require().True(used[0].Authorizer.Equal(s.wallet))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.wallet))
	s.Require().True(transfers[0].To.Equal(s.recipient))
	walletAfter, err := s.erc7598.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.token, s.wallet))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(walletBefore, s.Value).Cmp(walletAfter))

	s.T().Logf("ERC7598 Test06ContractWalletTransfersWithERC1271Signature Result")
	s.T().Logf("\tWallet %s (owner %s signed) moved %s to %s, tx %s (block %d, gas %d)", s.wallet, s.walletOwner, s.Value, s.recipient, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tWallet balance %s -> %s", walletBefore, walletAfter)
}

func (s *ERC7598Suite) Test07ContractWalletRejectsSignatureFromNonOwner() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.wallet, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	strangerSig, err := s.authorizerKey.Sign(digest)
	s.Require().NoError(err)

	failedTx, err := s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, strangerSig.LegacyBytes()))
	s.Require().ErrorIs(err, erc3009.ErrInvalidSignature)
	s.Require().ErrorContains(err, "FiatTokenV2: invalid signature")
	s.Require().Nil(failedTx)

	s.T().Logf("ERC7598 Test07ContractWalletRejectsSignatureFromNonOwner Result")
	s.T().Logf("\tWallet %s, signature by non-owner %s: %v", s.wallet, s.authorizer, err)
}

func (s *ERC7598Suite) Test08ContractWalletAlsoSettlesThroughTheVRSOverload() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.wallet, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	ownerSig, err := s.walletOwnerKey.Sign(digest)
	s.Require().NoError(err)
	pub, err := ownerSig.ECRecover(digest)
	s.Require().NoError(err)
	s.Require().False(core.PubkeyToAddress(pub).Equal(s.wallet))

	signed, err := s.erc7598.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc3009.NewTransferWithAuthorizationRequest(s.token, authorization, ownerSig))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.Require().Equal("0xe3ee160e", encoding.Hex.EncodePrefixed(signed.(*core.DynamicFeeTx).Data[:4]))
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "v/r/s transfer from the contract wallet reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()
	used, err := erc3009.ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(used, 1)
	s.Require().True(used[0].Authorizer.Equal(s.wallet))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.wallet))

	s.T().Logf("ERC7598 Test08ContractWalletAlsoSettlesThroughTheVRSOverload Result")
	s.T().Logf("\tFiatTokenV2_2 repacks v/r/s as r || s || v and runs SignatureChecker, so wallet %s settled via the ERC-3009 selector (tx %s, gas %d)", s.wallet, hash, receipt.GasUsed)
	s.T().Logf("\tThe signature recovers to owner %s, not the wallet; ERC-1271 accepted it", s.walletOwner)
}

func (s *ERC7598Suite) Test09ContractWalletCancelsWithSignature() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	cancel := erc3009.NewCancelAuthorization(s.wallet, nonce)
	cancelDigest, err := cancel.Hash(s.domain)
	s.Require().NoError(err)
	cancelSig, err := s.walletOwnerKey.Sign(cancelDigest)
	s.Require().NoError(err)

	signed, err := s.erc7598.CancelWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCancelWithSignatureRequest(s.token, cancel, cancelSig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.Require().Equal("0xb7b72899", encoding.Hex.EncodePrefixed(signed.(*core.DynamicFeeTx).Data[:4]))
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cancelAuthorization(bytes) reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	canceled, err := erc3009.ExtractAuthorizationCanceled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(canceled, 1)
	s.Require().True(canceled[0].Authorizer.Equal(s.wallet))
	s.Require().True(canceled[0].Nonce.Equal(nonce))
	used, err := erc3009.ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(used)
	state, err := s.erc7598.AuthorizationState(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc3009.NewAuthorizationStateRequest(s.token, s.wallet, nonce))
	s.Require().NoError(err)
	s.Require().True(state)

	authorization := erc3009.NewTransferWithAuthorization(s.wallet, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	transferSig, err := s.walletOwnerKey.Sign(digest)
	s.Require().NoError(err)
	var transferErr error
	s.Require().Eventually(func() bool {
		_, transferErr = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, transferSig.LegacyBytes()))
		return transferErr != nil
	}, 20*time.Second, s.ReceiptPollInterval)
	s.Require().ErrorIs(transferErr, erc3009.ErrUsedAuthorization)

	s.T().Logf("ERC7598 Test09ContractWalletCancelsWithSignature Result")
	s.T().Logf("\tWallet %s canceled nonce %s (tx %s, block %d, gas %d)", s.wallet, nonce, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tTransfer with the canceled nonce: %v", transferErr)
}

func (s *ERC7598Suite) Test10EOACancelsWithSignature() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	cancel := erc3009.NewCancelAuthorization(s.authorizer, nonce)
	cancelSig, err := cancel.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	signed, err := s.erc7598.CancelWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCancelWithSignatureRequest(s.token, cancel, cancelSig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cancelAuthorization(bytes) reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()
	canceled, err := erc3009.ExtractAuthorizationCanceled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(canceled, 1)
	s.Require().True(canceled[0].Authorizer.Equal(s.authorizer))

	var againErr error
	s.Require().Eventually(func() bool {
		_, againErr = s.erc7598.CancelWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCancelWithSignatureRequest(s.token, cancel, cancelSig.LegacyBytes()))
		return againErr != nil
	}, 20*time.Second, s.ReceiptPollInterval)
	s.Require().ErrorIs(againErr, erc3009.ErrUsedAuthorization)
	receive := erc3009.NewReceiveWithAuthorization(s.authorizer, s.relayer, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	receiveSig, err := receive.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	_, receiveErr := s.erc7598.ReceiveWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewReceiveWithSignatureRequest(s.token, receive, receiveSig.LegacyBytes()))
	s.Require().ErrorIs(receiveErr, erc3009.ErrUsedAuthorization)

	s.T().Logf("ERC7598 Test10EOACancelsWithSignature Result")
	s.T().Logf("\tEOA %s canceled nonce %s (tx %s, gas %d)", s.authorizer, nonce, hash, receipt.GasUsed)
	s.T().Logf("\tCancel again: %v", againErr)
	s.T().Logf("\tReceive with the canceled nonce: %v", receiveErr)
}

func (s *ERC7598Suite) Test11RejectsEIP2098CompactSignature() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	compact, err := eip2098.Compact(sig)
	s.Require().NoError(err)
	s.Require().Len(compact, 64)

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, compact))
	s.Require().ErrorIs(err, erc3009.ErrInvalidSignature)
	s.Require().ErrorContains(err, "ECRecover: invalid signature length")

	s.T().Logf("ERC7598 Test11RejectsEIP2098CompactSignature Result")
	s.T().Logf("\t64-byte EIP-2098 signature %s: %v", encoding.Hex.EncodePrefixed(compact), err)
}

func (s *ERC7598Suite) Test12RejectsRawRecoveryID() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	raw := sig.Bytes()
	s.Require().Contains([]byte{0, 1}, raw[64])

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, raw))
	s.Require().ErrorIs(err, erc3009.ErrInvalidSignature)
	s.Require().ErrorContains(err, "ECRecover: invalid signature 'v' value")

	s.T().Logf("ERC7598 Test12RejectsRawRecoveryID Result")
	s.T().Logf("\tSignature with v %d instead of %d: %v", raw[64], raw[64]+27, err)
}

func (s *ERC7598Suite) Test13RejectsHighS() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	order := secp256k1.Order()
	malleated := sig.LegacyBytes()
	new(big.Int).Sub(new(big.Int).SetBytes(order[:]), sig.S()).FillBytes(malleated[32:64])
	malleated[64] = 55 - malleated[64]

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, malleated))
	s.Require().ErrorIs(err, erc3009.ErrInvalidSignature)
	s.Require().ErrorContains(err, "ECRecover: invalid signature 's' value")

	s.T().Logf("ERC7598 Test13RejectsHighS Result")
	s.T().Logf("\tMalleated signature (n - s, flipped v %d): %v", malleated[64], err)
}

func (s *ERC7598Suite) Test14RejectsExpiredAuthorization() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(-time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().ErrorIs(err, erc3009.ErrInvalidAuthorizationTime)
	s.Require().ErrorContains(err, "FiatTokenV2: authorization is expired")

	s.T().Logf("ERC7598 Test14RejectsExpiredAuthorization Result")
	s.T().Logf("\tvalidBefore %s: %v", authorization.ValidBefore, err)
}

func (s *ERC7598Suite) Test15RejectsNotYetValidAuthorization() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(time.Now().Add(time.Hour).Unix()), big.NewInt(time.Now().Add(2*time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().ErrorIs(err, erc3009.ErrInvalidAuthorizationTime)
	s.Require().ErrorContains(err, "FiatTokenV2: authorization is not yet valid")

	s.T().Logf("ERC7598 Test15RejectsNotYetValidAuthorization Result")
	s.T().Logf("\tvalidAfter %s: %v", authorization.ValidAfter, err)
}

func (s *ERC7598Suite) Test16RejectsSignatureUnderAnotherDomain() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(eip712.NewDomain(s.Name, "1", s.ChainID, s.token, nil), s.authorizerKey)
	s.Require().NoError(err)

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().ErrorIs(err, erc3009.ErrInvalidSignature)
	s.Require().ErrorContains(err, "FiatTokenV2: invalid signature")

	s.T().Logf("ERC7598 Test16RejectsSignatureUnderAnotherDomain Result")
	s.T().Logf("\tSigned under version \"1\" instead of %q: %v", s.domain.Version, err)
}

func (s *ERC7598Suite) Test17RejectsAmountAboveBalance() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	balance, err := s.erc7598.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, new(big.Int).Add(balance, big.NewInt(1)), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	_, err = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.Require().ErrorContains(err, "ERC20: transfer amount exceeds balance")

	s.T().Logf("ERC7598 Test17RejectsAmountAboveBalance Result")
	s.T().Logf("\tBalance %s, authorized %s: %v", balance, authorization.Value, err)
}

func (s *ERC7598Suite) Test18PausedTokenRejectsSignedTransfers() {
	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	pauseCfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), abi.NewFunction("pause", nil, nil).SelectorBytes()).
		WithGasLimitBuffer(s.LimitBuffer)
	pauseHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), pauseCfg, s.relayerKey)
	s.Require().NoError(err)
	pauseReceipt, err := tx.WaitForReceipt(s.ctx, s.client, pauseHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(pauseReceipt.Status, "pause reverted")
	var pausedErr error
	s.Require().Eventually(func() bool {
		_, pausedErr = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
		return pausedErr != nil
	}, 20*time.Second, s.ReceiptPollInterval)

	unpauseCfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), abi.NewFunction("unpause", nil, nil).SelectorBytes()).
		WithGasLimitBuffer(s.LimitBuffer)
	unpauseHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), unpauseCfg, s.relayerKey)
	s.Require().NoError(err)
	unpauseReceipt, err := tx.WaitForReceipt(s.ctx, s.client, unpauseHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(unpauseReceipt.Status, "unpause reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(pauseReceipt.EffectiveGasPrice, new(big.Int).SetUint64(pauseReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(unpauseReceipt.EffectiveGasPrice, new(big.Int).SetUint64(unpauseReceipt.GasUsed)))
	s.mu.Unlock()
	s.Require().ErrorIs(pausedErr, ErrPaused)
	s.Require().ErrorContains(pausedErr, "Pausable: paused")

	signed, err := s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer after unpause reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("ERC7598 Test18PausedTokenRejectsSignedTransfers Result")
	s.T().Logf("\tPaused (tx %s): %v", pauseHash, pausedErr)
	s.T().Logf("\tUnpaused (tx %s), the same authorization then settled in tx %s (block %d)", unpauseHash, hash, receipt.BlockNumber)
}

func (s *ERC7598Suite) Test19BlacklistedPayeeIsRejected() {
	blockedKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	blocked := core.PubkeyToAddress(blockedKey.PublicKey())
	blacklistData, err := abi.NewFunction("blacklist", abi.NewTypes(abi.Address), nil).EncodeCall(blocked)
	s.Require().NoError(err)
	blacklistCfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), blacklistData).WithGasLimitBuffer(s.LimitBuffer)
	blacklistHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), blacklistCfg, s.relayerKey)
	s.Require().NoError(err)
	blacklistReceipt, err := tx.WaitForReceipt(s.ctx, s.client, blacklistHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(blacklistReceipt.Status, "blacklist reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(blacklistReceipt.EffectiveGasPrice, new(big.Int).SetUint64(blacklistReceipt.GasUsed)))
	s.mu.Unlock()

	nonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	authorization := erc3009.NewTransferWithAuthorization(s.authorizer, blocked, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	var blockedErr error
	s.Require().Eventually(func() bool {
		_, blockedErr = s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, authorization, sig.LegacyBytes()))
		return blockedErr != nil
	}, 20*time.Second, s.ReceiptPollInterval)
	s.Require().ErrorIs(blockedErr, ErrBlacklisted)
	s.Require().ErrorContains(blockedErr, "Blacklistable: account is blacklisted")
	state, err := s.erc7598.AuthorizationState(s.ctx, nil, erc3009.NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().False(state)

	s.T().Logf("ERC7598 Test19BlacklistedPayeeIsRejected Result")
	s.T().Logf("\tBlacklisted %s (tx %s); transfer to it: %v", blocked, blacklistHash, blockedErr)
}

func (s *ERC7598Suite) Test20DelegatedEOALosesTheEOASignaturePath() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	beforeNonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	before := erc3009.NewTransferWithAuthorization(authority, s.recipient, big.NewInt(0), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), beforeNonce)
	beforeSig, err := before.Sign(s.domain, authorityKey)
	s.Require().NoError(err)
	beforeTx, err := s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, before, beforeSig.LegacyBytes()))
	s.Require().NoError(err)
	beforeHash, err := beforeTx.Hash()
	s.Require().NoError(err)
	beforeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, beforeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(beforeReceipt.Status, "zero-value transfer before delegation reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(beforeReceipt.EffectiveGasPrice, new(big.Int).SetUint64(beforeReceipt.GasUsed)))
	s.mu.Unlock()

	auth, err := eip7702.NewAuthorization(s.ChainID, s.wallet, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(authorityKey))
	delegateCfg := tx.NewSetCodeTxConfigurator(s.relayer, s.recipient, big.NewInt(0), nil, []core.Authorization{*auth}).WithGasLimitBuffer(s.LimitBuffer)
	var delegateBuilder tx.Builder = tx.NewSetCodeTxBuilder()
	if s.nodeInterface != nil {
		delegateBuilder = nodeinterface.NewSetCodeTxBuilder(s.nodeInterface)
	}
	delegateHash, err := tx.Submit(s.ctx, s.client, delegateBuilder, delegateCfg, s.relayerKey)
	s.Require().NoError(err)
	delegateReceipt, err := tx.WaitForReceipt(s.ctx, s.client, delegateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(delegateReceipt.Status, "sponsored delegation reverted")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(delegateReceipt.EffectiveGasPrice, new(big.Int).SetUint64(delegateReceipt.GasUsed)))
	s.mu.Unlock()
	s.Require().Eventually(func() bool {
		code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.ctx, nil, eip7702.NewGetDelegationRequest(authority))
		return err == nil && code.Kind == eip7702.DelegatedCode
	}, 20*time.Second, s.ReceiptPollInterval, "delegation not visible")

	afterNonce, err := erc3009.NewNonce()
	s.Require().NoError(err)
	after := erc3009.NewTransferWithAuthorization(authority, s.recipient, big.NewInt(0), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), afterNonce)
	afterSig, err := after.Sign(s.domain, authorityKey)
	s.Require().NoError(err)
	_, afterErr := s.erc7598.TransferWithSignature(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithSignatureRequest(s.token, after, afterSig.LegacyBytes()))
	s.Require().ErrorIs(afterErr, erc3009.ErrInvalidSignature)
	s.Require().ErrorContains(afterErr, "FiatTokenV2: invalid signature")
	afterDigest, err := after.Hash(s.domain)
	s.Require().NoError(err)
	pub, err := afterSig.ECRecover(afterDigest)
	s.Require().NoError(err)
	s.Require().True(core.PubkeyToAddress(pub).Equal(authority))

	s.T().Logf("ERC7598 Test20DelegatedEOALosesTheEOASignaturePath Result")
	s.T().Logf("\tEOA %s settled a 0-value bytes-signature transfer before delegation (tx %s)", authority, beforeHash)
	s.T().Logf("\tAfter delegating to wallet code %s (tx %s), SignatureChecker takes the ERC-1271 path and its own valid ECDSA signature fails: %v", s.wallet, delegateHash, afterErr)
}
