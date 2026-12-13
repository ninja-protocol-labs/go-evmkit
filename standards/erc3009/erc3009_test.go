package erc3009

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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC3009Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	ByteCode            string
	Constructor         *abi.Function
	Args                []any
	Salt                *types.Hash
	MintValue           *big.Int
	Value               *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	erc3009       *ERC3009
	relayerKey    *types.PrivateKey
	relayer       *types.Address
	authorizerKey *types.PrivateKey
	authorizer    *types.Address
	recipient     *types.Address
	token         *types.Address
	chainID       *big.Int
	domain        *eip712.Domain

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestERC3009Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC3009Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		ByteCode:            testenv.ERC3009ByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String), nil),
		Args:                []any{"evmkit test ERC3009", "EVK3009"},
		Salt:                core.Keccak256([]byte("go-evmkit-erc3009")),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
		Value:               big.NewInt(100_000),
	})
}

func (s *ERC3009Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc3009 = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	relayerKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.relayerKey = relayerKey
	s.relayer = core.PubkeyToAddress(relayerKey.PublicKey())
	authorizerKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.authorizerKey = authorizerKey
	s.authorizer = core.PubkeyToAddress(authorizerKey.PublicKey())
	recipientKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.recipient = core.PubkeyToAddress(recipientKey.PublicKey())

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	s.chainID, err = encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	var relayerNativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.relayer.String(), rpc.BlockTagLatest, &relayerNativeHex)))
	s.T().Logf("SetupSuite: chainId %s, relayer %s holds %s wei", s.chainID, s.relayer, relayerNativeHex)
	s.T().Logf("SetupSuite: authorizer %s (fresh key, never funded), recipient %s (fresh key)", s.authorizer, s.recipient)

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployer := deploy.NewNicksDeployer(s.client)
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(bytecode, s.Constructor.Inputs, s.Args), salt)
	_, deployHash, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	deployReceipt, err := tx.WaitForReceipt(s.ctx, s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deployReceipt.Status, "deploy transaction reverted")
	deployPrice := deployReceipt.EffectiveGasPrice
	s.Require().NotNil(deployPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	s.token, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed token %s via Nick's factory %s, salt %s, init code %d bytes", s.token, factory, encoding.Hex.EncodePrefixed(salt[:]), len(bytecode))
	s.T().Logf("SetupSuite: deploy tx %s, block %d, gas used %d, effective price %s wei, fee %s wei", deployHash, deployReceipt.BlockNumber, deployReceipt.GasUsed, deployPrice, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		code, err := encoding.Hex.Decode(codeHex)
		return err == nil && len(code) > 0
	}, 10*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.authorizer, s.MintValue)
	s.Require().NoError(err)
	var mintTx core.Transaction
	s.Require().Eventually(func() bool {
		packed, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), mintData), s.client)
		if err != nil || packed.Gas() < 40_000 {
			return false
		}
		mintTx = packed
		return true
	}, 10*time.Second, s.ReceiptPollInterval, "mint gas estimate looked like a no-code call")
	s.Require().NoError(mintTx.Sign(s.relayerKey))
	mintRaw, err := mintTx.EncodeRLP()
	s.Require().NoError(err)
	mintHash, err := tx.Broadcast(s.ctx, s.client, mintRaw)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "mint transaction reverted")
	mintPrice := mintReceipt.EffectiveGasPrice
	s.Require().NotNil(mintPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.T().Logf("SetupSuite: mint tx %s, block %d, gas limit %d, gas used %d, effective price %s wei", mintHash, mintReceipt.BlockNumber, mintTx.Gas(), mintReceipt.GasUsed, mintPrice)
	authorizerBalance, err := s.erc3009.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(mintReceipt.BlockNumber)), erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(authorizerBalance))
	s.T().Logf("SetupSuite: authorizer token balance %s", authorizerBalance)

	reported, err := s.erc3009.EIP712Domain(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(mintReceipt.BlockNumber)), erc5267.NewEIP712DomainRequest(s.token))
	s.Require().NoError(err)
	s.domain, err = reported.Domain()
	s.Require().NoError(err)

	separator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: eip712Domain fields 0x%02x, name %q, version %q, chainId %s, verifyingContract %s, salt %v, extensions %v", reported.Fields, reported.Name, reported.Version, reported.ChainID, reported.VerifyingContract, reported.Salt, reported.Extensions)
	s.T().Logf("SetupSuite: domain separator %s", separator)
}

func (s *ERC3009Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(s.T().Context(), s.Timeout)
	defer cancel()

	if s.token != nil {
		burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
		for _, holder := range []*types.Address{s.authorizer, s.recipient, s.relayer} {
			balance, err := erc20.New(s.client).BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, holder))
			s.Require().NoError(err)
			if balance.Sign() == 0 {
				continue
			}
			burnData, err := burnFn.EncodeCall(holder, balance)
			s.Require().NoError(err)
			burnCfg := tx.NewDynamicFeeTxConfigurator(s.relayer, s.token, big.NewInt(0), burnData)
			burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.relayerKey)
			s.Require().NoError(err)
			burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.mu.Unlock()
			s.T().Logf("TearDownSuite: burned %s from %s (tx %s)", balance, holder, burnHash)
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
		s.T().Logf("ERC3009Suite total fee spent by the relayer: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC3009Suite) Test01DomainAndERC20SurfaceArePromoted() {
	var client IERC3009 = s.erc3009

	reported, err := client.EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(byte(0x0f), reported.Fields)
	s.Require().Equal("evmkit test ERC3009", s.domain.Name)
	s.Require().Equal("1", s.domain.Version)
	s.Require().Zero(s.chainID.Cmp(s.domain.ChainID))
	s.Require().True(s.token.Equal(s.domain.VerifyingContract))
	s.Require().Nil(s.domain.Salt)

	name, err := client.Name(s.ctx, nil, erc20.NewNameRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal("evmkit test ERC3009", name)
	symbol, err := client.Symbol(s.ctx, nil, erc20.NewSymbolRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal("EVK3009", symbol)
	decimals, err := client.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.token))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)

	totalSupply, err := client.TotalSupply(s.ctx, nil, erc20.NewTotalSupplyRequest(s.token))
	s.Require().NoError(err)
	separator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)

	s.T().Logf("ERC3009 Test01DomainAndERC20SurfaceArePromoted Result")
	s.T().Logf("\tToken %s: name %q, symbol %q, decimals %d, totalSupply %s", s.token, name, symbol, decimals, totalSupply)
	s.T().Logf("\tDomain: fields 0x%02x, version %q, chainId %s, verifyingContract %s, separator %s", reported.Fields, s.domain.Version, s.domain.ChainID, s.domain.VerifyingContract, separator)
	s.T().Logf("\tTypehashes: Transfer %s, Receive %s, Cancel %s", TransferWithAuthorizationTypehash, ReceiveWithAuthorizationTypehash, CancelAuthorizationTypehash)
}

func (s *ERC3009Suite) Test02RelayerSubmitsTransferWithAuthorization() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	used, err := s.erc3009.AuthorizationState(s.ctx, nil, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().False(used)

	authorization := NewTransferWithAuthorization(s.authorizer, s.recipient, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	fromBefore, err := s.erc3009.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	toBefore, err := s.erc3009.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.recipient))
	s.Require().NoError(err)
	s.T().Logf("Test02: authorization from %s to %s value %s validAfter %s validBefore %s nonce %s", authorization.From, authorization.To, authorization.Value, authorization.ValidAfter, authorization.ValidBefore, authorization.Nonce)
	s.T().Logf("Test02: digest %s, signature v %d r 0x%064x s 0x%064x, state before %t", digest, sig.LegacyV(), sig.R(), sig.S(), used)
	s.T().Logf("Test02: balances before: authorizer %s, recipient %s", fromBefore, toBefore)

	_, hash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferWithAuthorization reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.T().Logf("Test02: relayer tx %s, block %d, gas used %d, effective price %s wei, fee %s wei, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, price, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)), len(receipt.Logs))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	authorizationLogs, err := ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(authorizationLogs, 1)
	s.Require().True(authorizationLogs[0].Contract.Equal(s.token))
	s.Require().True(authorizationLogs[0].Authorizer.Equal(s.authorizer))
	s.Require().True(authorizationLogs[0].Nonce.Equal(nonce))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.authorizer))
	s.Require().True(transfers[0].To.Equal(s.recipient))
	s.Require().Zero(s.Value.Cmp(transfers[0].Value))
	canceled, err := ExtractAuthorizationCanceled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(canceled)

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	used, err = s.erc3009.AuthorizationState(s.ctx, atBlock, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().True(used)
	recipientBalance, err := s.erc3009.BalanceOf(s.ctx, atBlock, erc20.NewBalanceOfRequest(s.token, s.recipient))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(recipientBalance.Cmp(s.Value), 0)
	var nativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.authorizer.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeHex)))
	s.Require().Equal("0x0", nativeHex, "the authorizer must not pay gas")
	var authorizerNonceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", s.authorizer.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &authorizerNonceHex)))
	s.Require().Equal("0x0", authorizerNonceHex, "the authorizer never sends a transaction")
	fromAfter, err := s.erc3009.BalanceOf(s.ctx, atBlock, erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(fromBefore, s.Value).Cmp(fromAfter))
	s.T().Logf("Test02: AuthorizationUsed %s/%s, Transfer %s -> %s %s", authorizationLogs[0].Authorizer, authorizationLogs[0].Nonce, transfers[0].From, transfers[0].To, transfers[0].Value)
	s.T().Logf("Test02: balances after: authorizer %s, recipient %s; state after %t; authorizer native %s, tx count %s", fromAfter, recipientBalance, used, nativeHex, authorizerNonceHex)

	s.T().Logf("ERC3009 Test02RelayerSubmitsTransferWithAuthorization Result")
	s.T().Logf("\tAuthorizer %s (0 native) moved %s to %s, relayer %s paid tx %s (block %d, gas %d), nonce %s", s.authorizer, s.Value, s.recipient, s.relayer, hash, receipt.BlockNumber, receipt.GasUsed, nonce)
}

func (s *ERC3009Suite) Test03ReplayIsRejected() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test03: authorization from %s to %s value %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, nonce, digest)

	_, hash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "first transferWithAuthorization reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.T().Logf("Test03: first use tx %s, block %d, gas used %d, effective price %s wei", hash, receipt.BlockNumber, receipt.GasUsed, price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.Require().Eventually(func() bool {
		used, err := s.erc3009.AuthorizationState(s.ctx, nil, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
		return err == nil && used
	}, 10*time.Second, s.ReceiptPollInterval, "authorization not visible as used")

	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, ErrUsedAuthorization)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)

	s.T().Logf("ERC3009 Test03ReplayIsRejected Result")
	s.T().Logf("\tNonce %s used once (tx %s); replay: %v", nonce, hash, err)
}

func (s *ERC3009Suite) Test04PayeeSubmitsReceiveWithAuthorization() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewReceiveWithAuthorization(s.authorizer, s.relayer, s.Value, big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	payeeBefore, err := s.erc3009.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.relayer))
	s.Require().NoError(err)
	s.T().Logf("Test04: receive authorization from %s to payee %s value %s validBefore %s nonce %s", authorization.From, authorization.To, authorization.Value, authorization.ValidBefore, nonce)
	s.T().Logf("Test04: digest %s, signature v %d r 0x%064x s 0x%064x, payee balance before %s", digest, sig.LegacyV(), sig.R(), sig.S(), payeeBefore)

	_, hash, err := s.erc3009.ReceiveWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewReceiveWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "receiveWithAuthorization reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.T().Logf("Test04: payee tx %s, block %d, gas used %d, effective price %s wei, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, price, len(receipt.Logs))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	authorizationLogs, err := ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(authorizationLogs, 1)
	s.Require().True(authorizationLogs[0].Authorizer.Equal(s.authorizer))
	s.Require().True(authorizationLogs[0].Nonce.Equal(nonce))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.authorizer))
	s.Require().True(transfers[0].To.Equal(s.relayer))
	s.Require().Zero(s.Value.Cmp(transfers[0].Value))

	payeeAfter, err := s.erc3009.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.token, s.relayer))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(payeeBefore, s.Value).Cmp(payeeAfter))
	s.T().Logf("Test04: AuthorizationUsed %s/%s, Transfer %s -> %s %s, payee balance after %s", authorizationLogs[0].Authorizer, authorizationLogs[0].Nonce, transfers[0].From, transfers[0].To, transfers[0].Value, payeeAfter)

	s.T().Logf("ERC3009 Test04PayeeSubmitsReceiveWithAuthorization Result")
	s.T().Logf("\tPayee %s pulled %s from %s (tx %s, block %d, gas %d)", s.relayer, s.Value, s.authorizer, hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC3009Suite) Test05ReceiveRejectsCallerOtherThanPayee() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewReceiveWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test05: authorization from %s to %s value %s validAfter %s validBefore %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, authorization.ValidAfter, authorization.ValidBefore, authorization.Nonce, digest)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	failedTx, failedHash, err := s.erc3009.ReceiveWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewReceiveWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, erc20.ErrInvalidReceiver)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test05: signature v %d r 0x%064x s 0x%064x, submitted by %s, error: %v", sig.LegacyV(), sig.R(), sig.S(), s.relayer, err)

	used, err := s.erc3009.AuthorizationState(s.ctx, nil, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().False(used)

	s.T().Logf("ERC3009 Test05ReceiveRejectsCallerOtherThanPayee Result")
	s.T().Logf("\tRelayer %s submitting a receive for payee %s: %v", s.relayer, s.recipient, err)
}

func (s *ERC3009Suite) Test06TransferSignatureIsNotAReceiveSignature() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	validBefore := big.NewInt(time.Now().Add(time.Hour).Unix())
	transferSig, err := NewTransferWithAuthorization(s.authorizer, s.relayer, big.NewInt(1), big.NewInt(0), validBefore, nonce).Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	transferDigest, err := NewTransferWithAuthorization(s.authorizer, s.relayer, big.NewInt(1), big.NewInt(0), validBefore, nonce).Hash(s.domain)
	s.Require().NoError(err)
	receiveDigest, err := NewReceiveWithAuthorization(s.authorizer, s.relayer, big.NewInt(1), big.NewInt(0), validBefore, nonce).Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test06: same fields, nonce %s; transfer digest %s, receive digest %s", nonce, transferDigest, receiveDigest)
	failedTx, failedHash, err := s.erc3009.ReceiveWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewReceiveWithAuthorizationRequest(s.token, NewReceiveWithAuthorization(s.authorizer, s.relayer, big.NewInt(1), big.NewInt(0), validBefore, nonce), transferSig))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test06: transfer signature v %d r 0x%064x s 0x%064x sent to receiveWithAuthorization by payee %s, error: %v", transferSig.LegacyV(), transferSig.R(), transferSig.S(), s.relayer, err)

	s.T().Logf("ERC3009 Test06TransferSignatureIsNotAReceiveSignature Result")
	s.T().Logf("\tTransferWithAuthorization signature sent as a receive: %v", err)
}

func (s *ERC3009Suite) Test07RejectsExpiredAuthorization() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(-time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test07: authorization from %s to %s value %s validAfter %s validBefore %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, authorization.ValidAfter, authorization.ValidBefore, authorization.Nonce, digest)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, ErrInvalidAuthorizationTime)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test07: signature v %d r 0x%064x s 0x%064x, submitted by %s, error: %v", sig.LegacyV(), sig.R(), sig.S(), s.relayer, err)

	var latestHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &latestHex)))
	s.T().Logf("Test07: now %d (unix), latest block %s", time.Now().Unix(), latestHex)

	s.T().Logf("ERC3009 Test07RejectsExpiredAuthorization Result")
	s.T().Logf("\tvalidBefore %s: %v", authorization.ValidBefore, err)
}

func (s *ERC3009Suite) Test08RejectsNotYetValidAuthorization() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(time.Now().Add(time.Hour).Unix()), big.NewInt(time.Now().Add(2*time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test08: authorization from %s to %s value %s validAfter %s validBefore %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, authorization.ValidAfter, authorization.ValidBefore, authorization.Nonce, digest)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, ErrInvalidAuthorizationTime)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test08: signature v %d r 0x%064x s 0x%064x, submitted by %s, error: %v", sig.LegacyV(), sig.R(), sig.S(), s.relayer, err)

	s.T().Logf("ERC3009 Test08RejectsNotYetValidAuthorization Result")
	s.T().Logf("\tvalidAfter %s: %v", authorization.ValidAfter, err)
}

func (s *ERC3009Suite) Test09RejectsSignatureFromAnotherKey() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewTransferWithAuthorization(s.authorizer, s.relayer, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test09: authorization from %s to %s value %s validAfter %s validBefore %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, authorization.ValidAfter, authorization.ValidBefore, authorization.Nonce, digest)
	sig, err := authorization.Sign(s.domain, s.relayerKey)
	s.Require().NoError(err)

	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test09: signature v %d r 0x%064x s 0x%064x, submitted by %s, error: %v", sig.LegacyV(), sig.R(), sig.S(), s.relayer, err)

	pub, err := sig.ECRecover(digest)
	s.Require().NoError(err)
	s.T().Logf("Test09: signature recovers %s, authorization.From is %s", core.PubkeyToAddress(pub), s.authorizer)

	s.T().Logf("ERC3009 Test09RejectsSignatureFromAnotherKey Result")
	s.T().Logf("\tRelayer-signed authorization for %s: %v", s.authorizer, err)
}

func (s *ERC3009Suite) Test10RejectsSignatureUnderAnotherDomain() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	sig, err := authorization.Sign(eip712.NewDomain(s.domain.Name, "2", s.domain.ChainID, s.token, nil), s.authorizerKey)
	s.Require().NoError(err)

	rightSeparator, err := eip712.DomainSeparator(s.domain)
	s.Require().NoError(err)
	wrongSeparator, err := eip712.DomainSeparator(eip712.NewDomain(s.domain.Name, "2", s.domain.ChainID, s.token, nil))
	s.Require().NoError(err)
	s.T().Logf("Test10: token separator %s (version %q), signed under %s (version \"2\"), nonce %s", rightSeparator, s.domain.Version, wrongSeparator, nonce)
	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test10: error: %v", err)

	s.T().Logf("ERC3009 Test10RejectsSignatureUnderAnotherDomain Result")
	s.T().Logf("\tSigned under version \"2\" instead of %q: %v", s.domain.Version, err)
}

func (s *ERC3009Suite) Test11RejectsAmountAboveBalance() {
	balance, err := s.erc3009.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.token, s.authorizer))
	s.Require().NoError(err)
	nonce, err := NewNonce()
	s.Require().NoError(err)
	authorization := NewTransferWithAuthorization(s.authorizer, s.recipient, new(big.Int).Add(balance, big.NewInt(1)), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	digest, err := authorization.Hash(s.domain)
	s.Require().NoError(err)
	s.T().Logf("Test11: authorization from %s to %s value %s validAfter %s validBefore %s nonce %s, digest %s", authorization.From, authorization.To, authorization.Value, authorization.ValidAfter, authorization.ValidBefore, authorization.Nonce, digest)
	sig, err := authorization.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, authorization, sig))
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)
	s.T().Logf("Test11: signature v %d r 0x%064x s 0x%064x, submitted by %s, error: %v", sig.LegacyV(), sig.R(), sig.S(), s.relayer, err)

	s.T().Logf("ERC3009 Test11RejectsAmountAboveBalance Result")
	s.T().Logf("\tBalance %s, authorized %s: %v", balance, authorization.Value, err)
}

func (s *ERC3009Suite) Test12CancelAuthorizationBurnsTheNonce() {
	nonce, err := NewNonce()
	s.Require().NoError(err)
	cancel := NewCancelAuthorization(s.authorizer, nonce)
	cancelSig, err := cancel.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	cancelDigest, err := cancel.Hash(s.domain)
	s.Require().NoError(err)
	usedBefore, err := s.erc3009.AuthorizationState(s.ctx, nil, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().False(usedBefore)
	s.T().Logf("Test12: cancel authorizer %s nonce %s, digest %s, signature v %d r 0x%064x s 0x%064x, state before %t", s.authorizer, nonce, cancelDigest, cancelSig.LegacyV(), cancelSig.R(), cancelSig.S(), usedBefore)

	_, hash, err := s.erc3009.CancelAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCancelAuthorizationRequest(s.token, cancel, cancelSig))
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "cancelAuthorization reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.T().Logf("Test12: cancel tx %s, block %d, gas used %d, effective price %s wei, %d logs", hash, receipt.BlockNumber, receipt.GasUsed, price, len(receipt.Logs))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	canceled, err := ExtractAuthorizationCanceled(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(canceled, 1)
	s.Require().True(canceled[0].Contract.Equal(s.token))
	s.Require().True(canceled[0].Authorizer.Equal(s.authorizer))
	s.Require().True(canceled[0].Nonce.Equal(nonce))
	usedLogs, err := ExtractAuthorizationUsed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(usedLogs)

	used, err := s.erc3009.AuthorizationState(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
	s.Require().NoError(err)
	s.Require().True(used)
	s.T().Logf("Test12: AuthorizationCanceled %s/%s, state after %t", canceled[0].Authorizer, canceled[0].Nonce, used)

	s.Require().Eventually(func() bool {
		used, err := s.erc3009.AuthorizationState(s.ctx, nil, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
		return err == nil && used
	}, 10*time.Second, s.ReceiptPollInterval, "cancel not visible")
	transfer := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(1), big.NewInt(0), big.NewInt(time.Now().Add(time.Hour).Unix()), nonce)
	transferSig, err := transfer.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	failedTx, failedHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, transfer, transferSig))
	s.Require().ErrorIs(err, ErrUsedAuthorization)
	s.Require().Nil(failedTx)
	s.Require().Nil(failedHash)

	againTx, againHash, againErr := s.erc3009.CancelAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCancelAuthorizationRequest(s.token, cancel, cancelSig))
	s.Require().ErrorIs(againErr, ErrUsedAuthorization)
	s.Require().Nil(againTx)
	s.Require().Nil(againHash)

	s.T().Logf("ERC3009 Test12CancelAuthorizationBurnsTheNonce Result")
	s.T().Logf("\tCanceled nonce %s (tx %s); transfer with it: %v; cancel again: %v", nonce, hash, err, againErr)
}

func (s *ERC3009Suite) Test13AuthorizationsSettleInAnyOrder() {
	firstNonce, err := NewNonce()
	s.Require().NoError(err)
	secondNonce, err := NewNonce()
	s.Require().NoError(err)
	validBefore := big.NewInt(time.Now().Add(time.Hour).Unix())
	first := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(11), big.NewInt(0), validBefore, firstNonce)
	firstSig, err := first.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)
	second := NewTransferWithAuthorization(s.authorizer, s.recipient, big.NewInt(22), big.NewInt(0), validBefore, secondNonce)
	secondSig, err := second.Sign(s.domain, s.authorizerKey)
	s.Require().NoError(err)

	s.T().Logf("Test13: signed first (value 11, nonce %s) then second (value 22, nonce %s), both valid before %s", firstNonce, secondNonce, validBefore)
	_, secondHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, second, secondSig))
	s.Require().NoError(err)
	secondReceipt, err := tx.WaitForReceipt(s.ctx, s.client, secondHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(secondReceipt.Status, "second authorization reverted")
	s.T().Logf("Test13: second settled first: tx %s, block %d, gas used %d", secondHash, secondReceipt.BlockNumber, secondReceipt.GasUsed)
	_, firstHash, err := s.erc3009.TransferWithAuthorization(s.ctx, bind.NewTransactOptions(s.relayerKey, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferWithAuthorizationRequest(s.token, first, firstSig))
	s.Require().NoError(err)
	firstReceipt, err := tx.WaitForReceipt(s.ctx, s.client, firstHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(firstReceipt.Status, "first authorization reverted")
	s.T().Logf("Test13: first settled second: tx %s, block %d, gas used %d", firstHash, firstReceipt.BlockNumber, firstReceipt.GasUsed)
	for _, receipt := range []*core.Receipt{secondReceipt, firstReceipt} {
		price := receipt.EffectiveGasPrice
		s.Require().NotNil(price)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
		s.mu.Unlock()
	}

	secondLogs, err := ExtractAuthorizationUsed(secondReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(secondLogs, 1)
	s.Require().True(secondLogs[0].Nonce.Equal(secondNonce))
	firstLogs, err := ExtractAuthorizationUsed(firstReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(firstLogs, 1)
	s.Require().True(firstLogs[0].Nonce.Equal(firstNonce))
	s.Require().LessOrEqual(secondReceipt.BlockNumber, firstReceipt.BlockNumber)

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(firstReceipt.BlockNumber))
	for _, nonce := range []*types.Hash{firstNonce, secondNonce} {
		used, err := s.erc3009.AuthorizationState(s.ctx, atBlock, NewAuthorizationStateRequest(s.token, s.authorizer, nonce))
		s.Require().NoError(err)
		s.Require().True(used)
		s.T().Logf("Test13: nonce %s used %t at block %d", nonce, used, firstReceipt.BlockNumber)
	}

	s.T().Logf("ERC3009 Test13AuthorizationsSettleInAnyOrder Result")
	s.T().Logf("\tSigned first %s then second %s; settled second (block %d) before first (block %d)", firstNonce, secondNonce, secondReceipt.BlockNumber, firstReceipt.BlockNumber)
}
