package tx

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type SetCodeTxSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	MulticallHex        string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	ByteCode            string
	Constructor         *abi.Function
	Salt                *types.Hash
	MintValue           *big.Int
	TransferValue       *big.Int
	NativeValue         *big.Int

	client    rpc.Client
	key       *types.PrivateKey
	from      *types.Address
	multicall *types.Address
	nicks     *types.Address
	token     *types.Address
	recipient *types.Address

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestSetCodeTxSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.Multicall == "" || c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Multicall3/Nick's factory configured for this network")
	}

	suite.Run(t, &SetCodeTxSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		MulticallHex:        c.Addresses.Standard.Multicall,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		ByteCode:            testenv.ERC20ByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		Salt:                core.Keccak256([]byte("go-evmkit-tx-setcode")),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		TransferValue:       new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		NativeValue:         big.NewInt(1_000_000_000_000),
	})
}

func (s *SetCodeTxSuite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: signing as %s, Multicall3 %s, Nick's factory %s", s.from, s.multicall, s.nicks)

	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.Constructor.Inputs(), "evmkit setcode test token", "EVSCT", uint8(18))
	s.Require().NoError(err)
	initCode := append(append([]byte{}, bytecode...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(runtime).Bytes())

	deployCfg := NewDynamicFeeTxConfigurator(s.from, s.nicks, big.NewInt(0), append(append([]byte{}, salt[:]...), initCode...)).
		WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), deployCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(deployTx.Sign(s.key))
	deployRaw, err := deployTx.EncodeRLP()
	s.Require().NoError(err)
	deployHash, err := Broadcast(s.T().Context(), s.client, deployRaw)
	s.Require().NoError(err)
	deployReceipt, err := WaitForReceipt(s.T().Context(), s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deployReceipt.Status, "deploy transaction reverted")
	deployPrice := deployReceipt.EffectiveGasPrice
	s.Require().NotNil(deployPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	s.mu.Unlock()

	s.token = eip1014.Address(s.nicks, salt, initCode)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.T().Context(), rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		code, err := encoding.Hex.Decode(codeHex)
		return err == nil && len(code) > 0
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)
	s.T().Logf("SetupSuite: deployed token %s (tx %s, block %d)", s.token, deployHash, deployReceipt.BlockNumber)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.MintValue)
	s.Require().NoError(err)
	mintCfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).
		WithGasLimitBuffer(s.LimitBuffer)
	mintTx, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), mintCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(mintTx.Sign(s.key))
	mintRaw, err := mintTx.EncodeRLP()
	s.Require().NoError(err)
	mintHash, err := Broadcast(s.T().Context(), s.client, mintRaw)
	s.Require().NoError(err)
	mintReceipt, err := WaitForReceipt(s.T().Context(), s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "mint transaction reverted")
	mintPrice := mintReceipt.EffectiveGasPrice
	s.Require().NotNil(mintPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.mu.Unlock()
	s.T().Logf("SetupSuite: minted %s to %s (tx %s)", s.MintValue, s.from, mintHash)
}

func (s *SetCodeTxSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		authorities := make([]*types.Address, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authorities[i] = core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authorities[i].String(), rpc.BlockTagLatest, &nonceHex)))
			nonce, err := encoding.Hex.DecodeBig(nonceHex)
			s.Require().NoError(err)
			revocations[i] = core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: nonce.Uint64()}
			s.Require().NoError(revocations[i].Sign(authorityKey))
		}

		revokeCfg := NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).
			WithExtraGas(uint64(len(revocations)) * 10_000).
			WithGasLimitBuffer(s.LimitBuffer)
		revokeHash, err := Submit(ctx, s.client, NewSetCodeTxBuilder(), revokeCfg, s.key)
		s.Require().NoError(err)
		revokeReceipt, err := WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
		revokePrice := revokeReceipt.EffectiveGasPrice
		s.Require().NotNil(revokePrice)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
		s.mu.Unlock()

		atBlock := encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)
		for _, authority := range authorities {
			var codeHex string
			s.Require().Eventually(func() bool {
				return s.client.Call(ctx, rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
			}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the revocation block")
			s.Require().Equal("0x", codeHex, "authority %s still delegated after teardown", authority)
		}
		s.T().Logf("TearDownSuite: revoked %d delegations in one type-4 tx (tx %s, block %d, gas %d)", len(authorities), revokeHash, revokeReceipt.BlockNumber, revokeReceipt.GasUsed)
	}

	if s.token != nil {
		balanceOfFn := abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
		burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)

		for _, holder := range []*types.Address{s.from, s.recipient} {
			callData, err := balanceOfFn.EncodeCall(holder)
			s.Require().NoError(err)
			var balanceHex string
			args := rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(callData)).WithTo(s.token.String())
			s.Require().NoError(s.client.Call(ctx, rpc.ETHCall("balance", args, rpc.BlockTagLatest, nil, &balanceHex)))
			balanceRaw, err := encoding.Hex.Decode(balanceHex)
			s.Require().NoError(err)
			balance := new(big.Int).SetBytes(balanceRaw)
			if balance.Sign() == 0 {
				continue
			}

			burnData, err := burnFn.EncodeCall(holder, balance)
			s.Require().NoError(err)
			burnCfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).
				WithGasLimitBuffer(s.LimitBuffer)
			burnTx, err := NewDynamicFeeTxBuilder().Build(ctx, burnCfg, s.client)
			s.Require().NoError(err)
			s.Require().NoError(burnTx.Sign(s.key))
			burnRaw, err := burnTx.EncodeRLP()
			s.Require().NoError(err)
			burnHash, err := Broadcast(ctx, s.client, burnRaw)
			s.Require().NoError(err)
			burnReceipt, err := WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.mu.Unlock()
			s.T().Logf("TearDownSuite: burned %s of %s from %s (tx %s)", balance, s.token, holder, burnHash)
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
		s.T().Logf("SetCodeTxSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *SetCodeTxSuite) Test01SubmitETHTransferDelegatesAuthority() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))

	cfg := NewSetCodeTxConfigurator(s.from, s.recipient, s.NativeValue, nil, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := Submit(s.T().Context(), s.client, NewSetCodeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	s.T().Logf("Test01SubmitETHTransferDelegatesAuthority: sent type-4 transfer, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "set code transaction reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	wantCode := "0xef0100" + encoding.Hex.Encode(s.multicall.Bytes())
	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal(wantCode, strings.ToLower(codeHex), "authority is not delegated to Multicall3")
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	var nonceHex, afterHex, beforeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x1", nonceHex, "authority nonce should advance once")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("after", s.recipient.String(), atBlock, &afterHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("before", s.recipient.String(), beforeBlock, &beforeHex)))
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	s.Require().Zero(s.NativeValue.Cmp(new(big.Int).Sub(after, before)), "recipient did not receive exactly the native value")

	s.T().Logf("SetCode Test01SubmitETHTransferDelegatesAuthority Result")
	s.T().Logf("\tAuthority %s code %s nonce %s", authority, codeHex, nonceHex)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *SetCodeTxSuite) Test02BuildSignBroadcastTokenTransfer() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))

	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, s.TransferValue)
	s.Require().NoError(err)

	cfg := NewSetCodeTxConfigurator(s.from, s.token, big.NewInt(0), data, []core.Authorization{auth}).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewSetCodeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(core.SetCodeTxType, txn.Type())
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test02BuildSignBroadcastTokenTransfer: sent type-4 token transfer (gas limit %d), tx %s", txn.Gas(), hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "set code transaction reverted")
	s.Require().True(hash.Equal(receipt.TxHash))
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()
	s.Require().LessOrEqual(receipt.GasUsed, txn.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.Require().Len(receipt.Logs, 1)
	log := receipt.Logs[0]
	s.Require().True(s.token.Equal(log.Address))
	s.Require().Len(log.Topics, 3)
	s.Require().True(core.Keccak256([]byte("Transfer(address,address,uint256)")).Equal(&log.Topics[0]))
	s.Require().True(types.NewHashFromBytes(append(make([]byte, 12), s.from.Bytes()...)).Equal(log.Topics[1].Copy()))
	s.Require().True(types.NewHashFromBytes(append(make([]byte, 12), s.recipient.Bytes()...)).Equal(log.Topics[2].Copy()))
	wantData := make([]byte, 32)
	s.TransferValue.FillBytes(wantData)
	s.Require().Equal(wantData, log.Data)

	s.T().Logf("SetCode Test02BuildSignBroadcastTokenTransfer Result")
	s.T().Logf("\tTransferred %s of %s to %s", s.TransferValue, s.token, s.recipient)
	s.T().Logf("\tTx: %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, txn.Gas())
}

func (s *SetCodeTxSuite) Test03EstimateIncludesAuthorizationAndDelegatedCode() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))

	data, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
	s.Require().NoError(err)

	var plainHex string
	args := rpc.NewCallArgs(s.from.String(), "", encoding.Hex.EncodePrefixed(data)).WithTo(authority.String())
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHEstimateGas("plain", args, rpc.BlockTagLatest, nil, &plainHex)))
	plain, err := encoding.Hex.DecodeBig(plainHex)
	s.Require().NoError(err)

	estimatedCfg := NewSetCodeTxConfigurator(s.from, authority, big.NewInt(0), data, []core.Authorization{auth})
	estimated, err := NewSetCodeTxBuilder().Build(s.T().Context(), estimatedCfg, s.client)
	s.Require().NoError(err)
	s.Require().Greater(estimated.Gas(), plain.Uint64(), "estimate with authorizationList must include the authorization cost")

	cfg := NewSetCodeTxConfigurator(s.from, authority, big.NewInt(0), data, []core.Authorization{auth}).
		WithGasLimit(estimated.Gas() * s.LimitBuffer / 100)
	txn, err := NewSetCodeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test03EstimateIncludesAuthorizationAndDelegatedCode: sent call into delegated authority, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "set code transaction reverted")
	s.Require().Greater(receipt.GasUsed, plain.Uint64(), "executed gas should include the authorization cost")
	s.Require().LessOrEqual(receipt.GasUsed, txn.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	wantCode := "0xef0100" + encoding.Hex.Encode(s.multicall.Bytes())
	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetCode("code", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal(wantCode, strings.ToLower(codeHex))
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	s.T().Logf("SetCode Test03EstimateIncludesAuthorizationAndDelegatedCode Result")
	s.T().Logf("\tEstimate without list %d, with list %d, sent limit %d, used %d", plain.Uint64(), estimated.Gas(), txn.Gas(), receipt.GasUsed)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *SetCodeTxSuite) Test04RevokeDelegation() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	delegate := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(delegate.Sign(authorityKey))
	delegateCfg := NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{delegate}).WithGasLimitBuffer(s.LimitBuffer)
	delegateHash, err := Submit(s.T().Context(), s.client, NewSetCodeTxBuilder(), delegateCfg, s.key)
	s.Require().NoError(err)
	delegateReceipt, err := WaitForReceipt(s.T().Context(), s.client, delegateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(delegateReceipt.Status, "delegation transaction reverted")
	delegatePrice := delegateReceipt.EffectiveGasPrice
	s.Require().NotNil(delegatePrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(delegatePrice, new(big.Int).SetUint64(delegateReceipt.GasUsed)))
	s.mu.Unlock()

	wantCode := "0xef0100" + encoding.Hex.Encode(s.multicall.Bytes())
	var delegatedHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetCode("code", authority.String(), encoding.Hex.EncodeUint64(delegateReceipt.BlockNumber), &delegatedHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the delegation block")
	s.Require().Equal(wantCode, strings.ToLower(delegatedHex))

	revoke := core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: 1}
	s.Require().NoError(revoke.Sign(authorityKey))
	var revokeHash *types.Hash
	s.Require().Eventually(func() bool {
		revokeCfg := NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{revoke}).WithGasLimitBuffer(s.LimitBuffer)
		revokeHash, err = Submit(s.T().Context(), s.client, NewSetCodeTxBuilder(), revokeCfg, s.key)
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "revocation not accepted by the estimating node")
	s.T().Logf("Test04RevokeDelegation: delegated in %s, revoking in %s", delegateHash, revokeHash)

	revokeReceipt, err := WaitForReceipt(s.T().Context(), s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
	revokePrice := revokeReceipt.EffectiveGasPrice
	s.Require().NotNil(revokePrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)
	var revokedHex, nonceHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetCode("code", authority.String(), atBlock, &revokedHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the revocation block")
	s.Require().Equal("0x", revokedHex, "delegation to the zero address should clear the code")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x2", nonceHex, "each applied authorization advances the authority nonce")

	s.T().Logf("SetCode Test04RevokeDelegation Result")
	s.T().Logf("\tAuthority %s code %s -> %s, nonce %s", authority, delegatedHex, revokedHex, nonceHex)
	s.T().Logf("\tTx: %s (block %d, gas %d)", revokeHash, revokeReceipt.BlockNumber, revokeReceipt.GasUsed)
}

func (s *SetCodeTxSuite) Test05AuthorizationForOtherChainIsSkipped() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	auth := core.Authorization{ChainID: new(big.Int).Add(s.ChainID, big.NewInt(1)), Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))

	cfg := NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	_, err = NewSetCodeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().ErrorIs(err, ErrAuthorizationChainID, "Build must reject an authorization for another chain")

	placeholder := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(placeholder.Sign(authorityKey))
	packedCfg := NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{placeholder}).WithGasLimitBuffer(s.LimitBuffer)
	packed, err := NewSetCodeTxBuilder().Build(s.T().Context(), packedCfg, s.client)
	s.Require().NoError(err)
	setCodeTx, ok := packed.(*core.SetCodeTx)
	s.Require().True(ok)
	setCodeTx.AuthList = []core.Authorization{auth}
	s.Require().NoError(setCodeTx.Sign(s.key))
	raw, err := setCodeTx.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test05AuthorizationForOtherChainIsSkipped: sent type-4 tx with a foreign-chain authorization, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "a skipped authorization must not revert the transaction")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	var codeHex, nonceHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal("0x", codeHex, "an authorization for another chain must not delegate")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x0", nonceHex, "a skipped authorization must not advance the authority nonce")

	s.T().Logf("SetCode Test05AuthorizationForOtherChainIsSkipped Result")
	s.T().Logf("\tAuthorization chainId %s on chain %s: code %s, nonce %s", auth.ChainID, s.ChainID, codeHex, nonceHex)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *SetCodeTxSuite) Test06SelfSponsoredDelegateThenRevokeInOneTx() {
	var latestHex, pendingHex, startCodeHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("latest", s.from.String(), rpc.BlockTagLatest, &latestHex)))
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("pending", s.from.String(), rpc.BlockTagPending, &pendingHex)))
	if latestHex != pendingHex {
		s.T().Skipf("Test06SelfSponsoredDelegateThenRevokeInOneTx: %s has pending transactions (latest %s, pending %s)", s.from, latestHex, pendingHex)
	}
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetCode("code", s.from.String(), rpc.BlockTagLatest, &startCodeHex)))
	if startCodeHex != "0x" {
		s.T().Skipf("Test06SelfSponsoredDelegateThenRevokeInOneTx: %s is already delegated (%s)", s.from, startCodeHex)
	}
	txNonce, err := encoding.Hex.DecodeUint64(latestHex)
	s.Require().NoError(err)

	delegate := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: txNonce + 1}
	s.Require().NoError(delegate.Sign(s.key))
	revoke := core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: txNonce + 2}
	s.Require().NoError(revoke.Sign(s.key))
	s.T().Logf("Test06SelfSponsoredDelegateThenRevokeInOneTx: tx nonce %d, delegate to %s at %d, revoke at %d", txNonce, s.multicall, delegate.Nonce, revoke.Nonce)

	cfg := NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{delegate, revoke}).WithNonce(txNonce).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := Submit(s.T().Context(), s.client, NewSetCodeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	s.T().Logf("Test06SelfSponsoredDelegateThenRevokeInOneTx: sent self-sponsored type-4 tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "self-sponsored set code transaction reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	var codeHex, nonceHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetCode("code", s.from.String(), atBlock, &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "sender code not readable at the receipt block")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", s.from.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x", codeHex, "the later revocation must overwrite the earlier delegation")
	s.Require().Equal(encoding.Hex.EncodeUint64(txNonce+3), nonceHex, "the tx and both authorizations each advance the sender nonce")

	s.T().Logf("SetCode Test06SelfSponsoredDelegateThenRevokeInOneTx Result")
	s.T().Logf("\tSender %s: nonce %d -> %s, code %s -> %s", s.from, txNonce, nonceHex, startCodeHex, codeHex)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
