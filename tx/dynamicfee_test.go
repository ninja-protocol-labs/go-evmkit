package tx

import (
	"context"
	"fmt"
	"math/big"
	"slices"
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

type DynamicFeeTxSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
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
	nicks     *types.Address
	token     *types.Address
	recipient *types.Address

	mu       *sync.Mutex
	totalFee *big.Int
}

func TestDynamicFeeTxSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &DynamicFeeTxSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		ByteCode:            testenv.ERC20ByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		Salt:                core.Keccak256([]byte("go-evmkit-tx-dynamicfee")),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		TransferValue:       new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		NativeValue:         big.NewInt(1_000_000_000_000),
	})
}

func (s *DynamicFeeTxSuite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: signing as %s, Nick's factory %s", s.from, s.nicks)

	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.Constructor.Inputs(), "evmkit dynamic fee test token", "EVDFT", uint8(18))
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
	var mintTx core.Transaction
	s.Require().Eventually(func() bool {
		mintCfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).
			WithGasLimitBuffer(s.LimitBuffer)
		mintTx, err = NewDynamicFeeTxBuilder().Build(s.T().Context(), mintCfg, s.client)
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "token not callable on the estimating node")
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

func (s *DynamicFeeTxSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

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
		s.T().Logf("DynamicFeeTxSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *DynamicFeeTxSuite) Test01SubmitETHTransfer() {
	cfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, s.NativeValue, nil).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := Submit(s.T().Context(), s.client, NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	s.T().Logf("Test01SubmitETHTransfer: sent dynamic fee transfer, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee transfer reverted")
	s.Require().Equal(uint8(2), receipt.Type)
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	var afterHex, beforeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetBalance("after", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balance not readable at the receipt block")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("before", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)))
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	s.Require().Zero(s.NativeValue.Cmp(new(big.Int).Sub(after, before)), "recipient did not receive exactly the native value")

	s.T().Logf("DynamicFee Test01SubmitETHTransfer Result")
	s.T().Logf("\tRecipient %s: %s -> %s", s.recipient, before, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DynamicFeeTxSuite) Test02BuildSignBroadcastTokenTransfer() {
	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, s.TransferValue)
	s.Require().NoError(err)

	cfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), data).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(core.DynamicFeeTxType, txn.Type())
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test02BuildSignBroadcastTokenTransfer: sent dynamic fee token transfer (gas limit %d), tx %s", txn.Gas(), hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee token transfer reverted")
	s.Require().True(hash.Equal(receipt.TxHash))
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

	s.T().Logf("DynamicFee Test02BuildSignBroadcastTokenTransfer Result")
	s.T().Logf("\tTransferred %s of %s to %s", s.TransferValue, s.token, s.recipient)
	s.T().Logf("\tTx: %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, txn.Gas())
}

func (s *DynamicFeeTxSuite) Test03ExplicitFieldsAreMinedAsSet() {
	var nonceHex, tipHex string
	var block core.Block
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagPending, &nonceHex),
		rpc.ETHMaxPriorityFeePerGas("tip", &tipHex),
		rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block),
	}))
	nonce, err := encoding.Hex.DecodeBig(nonceHex)
	s.Require().NoError(err)
	tip, err := encoding.Hex.DecodeBig(tipHex)
	s.Require().NoError(err)
	tip.Add(tip, big.NewInt(1))
	s.Require().NotNil(block.BaseFeePerGas)
	feeCap := new(big.Int).Add(new(big.Int).Mul(block.BaseFeePerGas, big.NewInt(3)), tip)
	gasLimit := uint64(150_000)

	cfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, big.NewInt(1), nil).
		WithChainID(s.ChainID).
		WithNonce(nonce.Uint64()).
		WithGasTipCap(tip).
		WithGasFeeCap(feeCap).
		WithGasLimit(gasLimit)
	txn, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(nonce.Uint64(), txn.AddressNonce())
	s.Require().Equal(gasLimit, txn.Gas())
	s.Require().Zero(new(big.Int).Mul(feeCap, new(big.Int).SetUint64(gasLimit)).Cmp(txn.MaxFee()))
	s.Require().NoError(txn.Sign(s.key))
	sender, err := txn.Sender()
	s.Require().NoError(err)
	s.Require().True(sender.Equal(s.from))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test03ExplicitFieldsAreMinedAsSet: sent dynamic fee tx with explicit fields, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.Require().LessOrEqual(price.Cmp(feeCap), 0, "effective gas price exceeds maxFeePerGas")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	var mined core.TransactionInfo
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetTransactionByHash("tx", hash.String(), &mined)) == nil && mined.Mined()
	}, 20*time.Second, s.ReceiptPollInterval, "mined transaction not readable")
	s.Require().Equal(uint8(2), mined.Type)
	s.Require().Zero(s.ChainID.Cmp(mined.ChainID))
	s.Require().Equal(nonce.Uint64(), mined.Nonce)
	s.Require().Equal(gasLimit, mined.Gas)
	s.Require().Zero(feeCap.Cmp(mined.MaxFeePerGas))
	s.Require().Zero(tip.Cmp(mined.MaxPriorityFeePerGas))
	s.Require().True(mined.Hash.Equal(hash))
	s.Require().True(mined.BlockHash.Equal(receipt.BlockHash))
	s.Require().Equal(receipt.BlockNumber, mined.BlockNumber)
	s.Require().Equal(receipt.TransactionIndex, mined.TransactionIndex)
	s.Require().IsType(&core.DynamicFeeTx{}, mined.Tx)
	minedHash, err := mined.Tx.Hash()
	s.Require().NoError(err)
	s.Require().True(minedHash.Equal(hash))

	s.T().Logf("DynamicFee Test03ExplicitFieldsAreMinedAsSet Result")
	s.T().Logf("\tNonce %d, gas %d, maxFee %s, tip %s, effective %s", nonce.Uint64(), gasLimit, feeCap, tip, price)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *DynamicFeeTxSuite) Test04BaseFeeMultiplierSetsFeeCap() {
	var before core.Block
	var tipHex string
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &before),
		rpc.ETHMaxPriorityFeePerGas("tip", &tipHex),
	}))
	tip, err := encoding.Hex.DecodeBig(tipHex)
	s.Require().NoError(err)
	tip.Add(tip, big.NewInt(1))

	cfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, big.NewInt(1), nil).
		WithGasTipCap(tip).
		WithBaseFeeMultiplier(300).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)

	var after core.Block
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &after)))
	s.Require().NotNil(before.BaseFeePerGas)
	s.Require().NotNil(after.BaseFeePerGas)
	low, high := before.BaseFeePerGas, after.BaseFeePerGas
	if low.Cmp(high) > 0 {
		low, high = high, low
	}

	feeCap := new(big.Int).Div(txn.MaxFee(), new(big.Int).SetUint64(txn.Gas()))
	scaled := new(big.Int).Sub(feeCap, tip)
	s.Require().Zero(new(big.Int).Mod(scaled, big.NewInt(3)).Sign(), "fee cap minus tip must be a 3x base fee")
	impliedBase := new(big.Int).Div(scaled, big.NewInt(3))
	s.Require().GreaterOrEqual(impliedBase.Cmp(new(big.Int).Div(new(big.Int).Mul(low, big.NewInt(7)), big.NewInt(8))), 0)
	s.Require().LessOrEqual(impliedBase.Cmp(new(big.Int).Div(new(big.Int).Mul(high, big.NewInt(9)), big.NewInt(8))), 0)

	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test04BaseFeeMultiplierSetsFeeCap: sent tx with 3x base fee cap, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.Require().LessOrEqual(price.Cmp(feeCap), 0)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("DynamicFee Test04BaseFeeMultiplierSetsFeeCap Result")
	s.T().Logf("\tBase fee %s..%s, implied base %s, fee cap %s, tip %s, effective %s", low, high, impliedBase, feeCap, tip, price)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *DynamicFeeTxSuite) Test05GasLimitBufferScalesEstimate() {
	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, big.NewInt(1))
	s.Require().NoError(err)

	plainCfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), data)
	plain, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), plainCfg, s.client)
	s.Require().NoError(err)
	bufferedCfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), data).WithGasLimitBuffer(200)
	buffered, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), bufferedCfg, s.client)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(buffered.Gas(), plain.Gas()*19/10)
	s.Require().LessOrEqual(buffered.Gas(), plain.Gas()*21/10)

	s.Require().NoError(buffered.Sign(s.key))
	raw, err := buffered.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test05GasLimitBufferScalesEstimate: sent buffered dynamic fee tx, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "buffered dynamic fee transfer reverted")
	s.Require().LessOrEqual(receipt.GasUsed, buffered.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("DynamicFee Test05GasLimitBufferScalesEstimate Result")
	s.T().Logf("\tEstimate %d, buffered limit %d, used %d", plain.Gas(), buffered.Gas(), receipt.GasUsed)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *DynamicFeeTxSuite) Test06AccessListIsMined() {
	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, big.NewInt(1))
	s.Require().NoError(err)
	storageKey := core.Keccak256([]byte("go-evmkit-access-list-key"))
	accessList := core.NewAccessList().With(s.token, *storageKey)

	cfg := NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), data).
		WithAccessList(accessList).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test06AccessListIsMined: sent dynamic fee tx with an access list, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee transfer with access list reverted")
	s.Require().LessOrEqual(receipt.GasUsed, txn.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	var mined core.TransactionInfo
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetTransactionByHash("tx", hash.String(), &mined)) == nil && mined.Mined()
	}, 20*time.Second, s.ReceiptPollInterval, "mined transaction not readable")
	s.Require().Len(mined.AccessList, 1)
	s.Require().True(mined.AccessList[0].Address.Equal(s.token))
	s.Require().Len(mined.AccessList[0].StorageKeys, 1)
	s.Require().True(mined.AccessList[0].StorageKeys[0].Equal(storageKey))

	s.T().Logf("DynamicFee Test06AccessListIsMined Result")
	s.T().Logf("\tAccess list %s [%s]", s.token, storageKey)
	s.T().Logf("\tTx: %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, txn.Gas())
}

func (s *DynamicFeeTxSuite) Test07TipPercentileReadsFeeHistory() {
	var before rpc.FeeHistory
	var minTipBefore string
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHFeeHistory("before", "0xa", rpc.BlockTagLatest, []float64{50}, &before),
		rpc.ETHMaxPriorityFeePerGas("minTipBefore", &minTipBefore),
	}))

	cfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, big.NewInt(1), nil).
		WithTipPercentile(50, 10).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)

	var after rpc.FeeHistory
	var minTipAfter string
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHFeeHistory("after", "0xa", rpc.BlockTagLatest, []float64{50}, &after),
		rpc.ETHMaxPriorityFeePerGas("minTipAfter", &minTipAfter),
	}))

	var tips, baseFees []*big.Int
	for _, history := range []*rpc.FeeHistory{&before, &after} {
		for i := range history.Reward {
			s.Require().Len(history.Reward[i], 1)
			tips = append(tips, history.Reward[i][0])
		}
		baseFees = append(baseFees, history.BaseFeePerGas...)
	}
	s.Require().NotEmpty(tips, "eth_feeHistory reported no rewards")
	slices.SortFunc(tips, func(a, b *big.Int) int { return a.Cmp(b) })
	low, high := tips[0], tips[len(tips)-1]

	packed := txn.(*core.DynamicFeeTx)
	tipHex, err := encoding.Hex.EncodeBig(packed.GasTipCap)
	s.Require().NoError(err)
	raisedToNodeMinimum := tipHex == minTipBefore || tipHex == minTipAfter
	if !raisedToNodeMinimum {
		s.Require().GreaterOrEqual(packed.GasTipCap.Cmp(low), 0, "tip %s below the window's lowest %s", packed.GasTipCap, low)
		s.Require().LessOrEqual(packed.GasTipCap.Cmp(high), 0, "tip %s above the window's highest %s", packed.GasTipCap, high)
	}
	scaled := new(big.Int).Sub(packed.GasFeeCap, packed.GasTipCap)
	s.Require().Zero(new(big.Int).Mod(scaled, big.NewInt(2)).Sign(), "fee cap minus tip must be a 2x base fee")
	impliedBase := new(big.Int).Div(scaled, big.NewInt(2))
	s.Require().True(slices.ContainsFunc(baseFees, func(b *big.Int) bool { return b.Cmp(impliedBase) == 0 }), "implied base fee %s is not a base fee feeHistory reported", impliedBase)

	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.Require().LessOrEqual(price.Cmp(packed.GasFeeCap), 0)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	var mined core.TransactionInfo
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetTransactionByHash("tx", hash.String(), &mined)) == nil && mined.Mined()
	}, 20*time.Second, s.ReceiptPollInterval, "mined transaction not readable")
	s.Require().Zero(packed.GasTipCap.Cmp(mined.MaxPriorityFeePerGas))
	s.Require().Zero(packed.GasFeeCap.Cmp(mined.MaxFeePerGas))

	s.T().Logf("DynamicFee Test07TipPercentileReadsFeeHistory Result")
	s.T().Logf("\t50th percentile tips over 10 blocks: %s..%s, node minimum %s..%s", low, high, minTipBefore, minTipAfter)
	s.T().Logf("\tpacked tip %s (raised to node minimum: %t)", packed.GasTipCap, raisedToNodeMinimum)
	s.T().Logf("\timplied next base fee %s, fee cap %s", impliedBase, packed.GasFeeCap)
	s.T().Logf("\teffective gas price %s, gasUsed %d", price, receipt.GasUsed)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *DynamicFeeTxSuite) Test08GetTransactionKeepsToSeparate() {
	cfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, s.NativeValue, nil).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := Submit(s.T().Context(), s.client, NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "type-2 transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	info, err := GetTransaction(s.T().Context(), s.client, hash)
	s.Require().NoError(err)
	s.Require().IsType(&core.DynamicFeeTx{}, info.Tx)
	s.Require().Zero(s.ChainID.Cmp(info.Tx.Chain()))
	s.Require().Zero(s.ChainID.Cmp(info.ChainID))

	info.To.SetBytes([]byte{0x42})
	rebuilt, err := info.Tx.Hash()
	s.Require().NoError(err)
	s.Require().True(rebuilt.Equal(hash), "editing info.To must not change the verified tx")
	s.Require().True(info.Tx.(*core.DynamicFeeTx).To.Equal(s.recipient))

	s.T().Logf("DynamicFee Test08GetTransactionKeepsToSeparate Result")
	s.T().Logf("\tTx: %s (block %d), chainId %s", hash, receipt.BlockNumber, info.ChainID)
	s.T().Logf("\tinfo.To edited to %s, Tx.To still %s, hash still %s", info.To, info.Tx.(*core.DynamicFeeTx).To, rebuilt)
}

func (s *DynamicFeeTxSuite) Test09PresetFieldsReachEstimate() {
	var nonceHex, tipHex string
	var block core.Block
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagPending, &nonceHex),
		rpc.ETHMaxPriorityFeePerGas("tip", &tipHex),
		rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block),
	}))
	nonce, err := encoding.Hex.DecodeUint64(nonceHex)
	s.Require().NoError(err)
	tip, err := encoding.Hex.DecodeBig(tipHex)
	s.Require().NoError(err)
	tip.Add(tip, big.NewInt(1))
	s.Require().NotNil(block.BaseFeePerGas)
	feeCap := new(big.Int).Add(new(big.Int).Mul(block.BaseFeePerGas, big.NewInt(3)), tip)

	_, err = NewDynamicFeeTxBuilder().Build(s.T().Context(), NewDynamicFeeTxConfigurator(s.from, s.recipient, nil, nil).WithChainID(s.ChainID).WithNonce(nonce).WithGasTipCap(big.NewInt(1)).WithGasFeeCap(big.NewInt(1)), s.client)
	s.Require().Error(err, "estimate ignored a preset maxFeePerGas below the base fee")

	cfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, big.NewInt(1), nil).
		WithChainID(s.ChainID).
		WithNonce(nonce).
		WithGasTipCap(tip).
		WithGasFeeCap(feeCap).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewDynamicFeeTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(nonce, txn.AddressNonce())
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test09PresetFieldsReachEstimate: sent dynamic fee tx with preset nonce and fees, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "dynamic fee transfer with preset fields reverted")
	s.Require().LessOrEqual(receipt.GasUsed, txn.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.Require().LessOrEqual(price.Cmp(feeCap), 0, "effective gas price exceeds maxFeePerGas")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("DynamicFee Test09PresetFieldsReachEstimate Result")
	s.T().Logf("\tNonce %d, maxFee %s, tip %s, estimated limit %d, used %d", nonce, feeCap, tip, txn.Gas(), receipt.GasUsed)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}
