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

type LegacyTxSuite struct {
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
	PriceBuffer         uint64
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

func TestLegacyTxSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &LegacyTxSuite{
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
		PriceBuffer:         120,
		ByteCode:            testenv.ERC20ByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		Salt:                core.Keccak256([]byte("go-evmkit-tx-legacy")),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		TransferValue:       new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
		NativeValue:         big.NewInt(1_000_000_000_000),
	})
}

func (s *LegacyTxSuite) SetupSuite() {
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
	args, err := abi.Pack(s.Constructor.Inputs(), "evmkit legacy test token", "EVLGT", uint8(18))
	s.Require().NoError(err)
	initCode := append(append([]byte{}, bytecode...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(runtime).Bytes())

	deployCfg := NewLegacyTxConfigurator(s.from, s.nicks, big.NewInt(0), append(append([]byte{}, salt[:]...), initCode...)).
		WithGasLimitBuffer(s.LimitBuffer).WithGasPriceBuffer(s.PriceBuffer)
	deployTx, err := NewLegacyTxBuilder().Build(s.T().Context(), deployCfg, s.client)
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
		mintCfg := NewLegacyTxConfigurator(s.from, s.token, big.NewInt(0), mintData).
			WithGasLimitBuffer(s.LimitBuffer).WithGasPriceBuffer(s.PriceBuffer)
		mintTx, err = NewLegacyTxBuilder().Build(s.T().Context(), mintCfg, s.client)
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

func (s *LegacyTxSuite) TearDownSuite() {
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
			burnCfg := NewLegacyTxConfigurator(s.from, s.token, big.NewInt(0), burnData).
				WithGasLimitBuffer(s.LimitBuffer).WithGasPriceBuffer(s.PriceBuffer)
			burnTx, err := NewLegacyTxBuilder().Build(ctx, burnCfg, s.client)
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
		s.T().Logf("LegacyTxSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *LegacyTxSuite) Test01SubmitETHTransfer() {
	cfg := NewLegacyTxConfigurator(s.from, s.recipient, s.NativeValue, nil).WithGasLimitBuffer(s.LimitBuffer).WithGasPriceBuffer(s.PriceBuffer)
	hash, err := Submit(s.T().Context(), s.client, NewLegacyTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	s.T().Logf("Test01SubmitETHTransfer: sent legacy transfer, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "legacy transfer reverted")
	s.Require().Equal(uint8(0), receipt.Type)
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

	s.T().Logf("Legacy Test01SubmitETHTransfer Result")
	s.T().Logf("\tRecipient %s: %s -> %s", s.recipient, before, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *LegacyTxSuite) Test02BuildSignBroadcastTokenTransfer() {
	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, s.TransferValue)
	s.Require().NoError(err)

	cfg := NewLegacyTxConfigurator(s.from, s.token, big.NewInt(0), data).
		WithGasLimitBuffer(s.LimitBuffer).WithGasPriceBuffer(s.PriceBuffer)
	txn, err := NewLegacyTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(core.LegacyTxType, txn.Type())
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test02BuildSignBroadcastTokenTransfer: sent legacy token transfer (gas limit %d), tx %s", txn.Gas(), hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "legacy token transfer reverted")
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

	s.T().Logf("Legacy Test02BuildSignBroadcastTokenTransfer Result")
	s.T().Logf("\tTransferred %s of %s to %s", s.TransferValue, s.token, s.recipient)
	s.T().Logf("\tTx: %s (block %d, gas %d / limit %d)", hash, receipt.BlockNumber, receipt.GasUsed, txn.Gas())
}

func (s *LegacyTxSuite) Test03ExplicitFieldsAreMinedAsSet() {
	var nonceHex, gasPriceHex string
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagPending, &nonceHex),
		rpc.ETHGasPrice("gasPrice", &gasPriceHex),
	}))
	nonce, err := encoding.Hex.DecodeBig(nonceHex)
	s.Require().NoError(err)
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	gasPrice.Mul(gasPrice, big.NewInt(2))
	gasLimit := uint64(150_000)

	cfg := NewLegacyTxConfigurator(s.from, s.recipient, big.NewInt(1), nil).
		WithChainID(s.ChainID).
		WithNonce(nonce.Uint64()).
		WithGasPrice(gasPrice).
		WithGasLimit(gasLimit)
	txn, err := NewLegacyTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(nonce.Uint64(), txn.AddressNonce())
	s.Require().Equal(gasLimit, txn.Gas())
	s.Require().Zero(new(big.Int).Mul(gasPrice, new(big.Int).SetUint64(gasLimit)).Cmp(txn.MaxFee()))
	s.Require().NoError(txn.Sign(s.key))
	sender, err := txn.Sender()
	s.Require().NoError(err)
	s.Require().True(sender.Equal(s.from))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test03ExplicitFieldsAreMinedAsSet: sent legacy tx with explicit fields, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "legacy transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.Require().LessOrEqual(price.Cmp(gasPrice), 0, "effective gas price exceeds the signed gas price")
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	var mined core.TransactionInfo
	s.Require().Eventually(func() bool {
		return s.client.Call(s.T().Context(), rpc.ETHGetTransactionByHash("tx", hash.String(), &mined)) == nil && mined.Mined()
	}, 20*time.Second, s.ReceiptPollInterval, "mined transaction not readable")
	s.Require().Equal(uint8(0), mined.Type)
	s.Require().Equal(nonce.Uint64(), mined.Nonce)
	s.Require().Equal(gasLimit, mined.Gas)
	s.Require().Zero(gasPrice.Cmp(mined.GasPrice))
	legacy, ok := mined.Tx.(*core.LegacyTx)
	s.Require().True(ok)
	s.Require().Zero(s.ChainID.Cmp(legacy.ChainID), "v is not EIP-155 for chain %s", s.ChainID)
	minedHash, err := mined.Tx.Hash()
	s.Require().NoError(err)
	s.Require().True(minedHash.Equal(hash))

	s.T().Logf("Legacy Test03ExplicitFieldsAreMinedAsSet Result")
	s.T().Logf("\tNonce %d, gas %d, gasPrice %s, chainId from v %s", nonce.Uint64(), gasLimit, gasPrice, legacy.ChainID)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *LegacyTxSuite) Test04GasLimitBufferScalesEstimate() {
	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, big.NewInt(1))
	s.Require().NoError(err)

	plainCfg := NewLegacyTxConfigurator(s.from, s.token, big.NewInt(0), data)
	plain, err := NewLegacyTxBuilder().Build(s.T().Context(), plainCfg, s.client)
	s.Require().NoError(err)
	bufferedCfg := NewLegacyTxConfigurator(s.from, s.token, big.NewInt(0), data).WithGasLimitBuffer(200).WithGasPriceBuffer(s.PriceBuffer)
	buffered, err := NewLegacyTxBuilder().Build(s.T().Context(), bufferedCfg, s.client)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(buffered.Gas(), plain.Gas()*19/10)
	s.Require().LessOrEqual(buffered.Gas(), plain.Gas()*21/10)

	s.Require().NoError(buffered.Sign(s.key))
	raw, err := buffered.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test04GasLimitBufferScalesEstimate: sent buffered legacy tx, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "buffered legacy transfer reverted")
	s.Require().LessOrEqual(receipt.GasUsed, buffered.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("Legacy Test04GasLimitBufferScalesEstimate Result")
	s.T().Logf("\tEstimate %d, buffered limit %d, used %d", plain.Gas(), buffered.Gas(), receipt.GasUsed)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *LegacyTxSuite) Test05GetTransactionMatchesSignedChain() {
	cfg := NewLegacyTxConfigurator(s.from, s.recipient, s.NativeValue, nil).WithGasLimitBuffer(s.LimitBuffer).WithGasPriceBuffer(s.PriceBuffer)
	hash, err := Submit(s.T().Context(), s.client, NewLegacyTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "legacy transfer reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	info, err := GetTransaction(s.T().Context(), s.client, hash)
	s.Require().NoError(err)
	s.Require().True(info.Mined())
	s.Require().IsType(&core.LegacyTx{}, info.Tx)
	s.Require().Zero(s.ChainID.Cmp(info.Tx.Chain()), "signature must commit to the suite chain")
	s.Require().Zero(s.ChainID.Cmp(info.ChainID))
	s.Require().True(info.To.Equal(s.recipient))

	info.To.SetBytes([]byte{0x42})
	rebuilt, err := info.Tx.Hash()
	s.Require().NoError(err)
	s.Require().True(rebuilt.Equal(hash), "editing info.To must not change the verified tx")
	s.Require().True(info.Tx.(*core.LegacyTx).To.Equal(s.recipient))

	s.T().Logf("Legacy Test05GetTransactionMatchesSignedChain Result")
	s.T().Logf("\tTx: %s (block %d), chainId field %s, signed for %s", hash, receipt.BlockNumber, info.ChainID, info.Tx.Chain())
	s.T().Logf("\tinfo.To edited to %s, Tx.To still %s, hash still %s", info.To, info.Tx.(*core.LegacyTx).To, rebuilt)
}

func (s *LegacyTxSuite) Test06PresetFieldsReachEstimate() {
	var nonceHex, gasPriceHex string
	s.Require().NoError(s.client.Batch(s.T().Context(), rpc.Elements{
		rpc.ETHGetTransactionCount("nonce", s.from.String(), rpc.BlockTagPending, &nonceHex),
		rpc.ETHGasPrice("gasPrice", &gasPriceHex),
	}))
	nonce, err := encoding.Hex.DecodeUint64(nonceHex)
	s.Require().NoError(err)
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	gasPrice.Mul(gasPrice, big.NewInt(2))

	cfg := NewLegacyTxConfigurator(s.from, s.recipient, big.NewInt(1), nil).
		WithChainID(s.ChainID).
		WithNonce(nonce).
		WithGasPrice(gasPrice).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := NewLegacyTxBuilder().Build(s.T().Context(), cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(nonce, txn.AddressNonce())
	s.Require().NoError(txn.Sign(s.key))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	hash, err := Broadcast(s.T().Context(), s.client, raw)
	s.Require().NoError(err)
	s.T().Logf("Test06PresetFieldsReachEstimate: sent legacy tx with preset nonce and gasPrice, tx %s", hash)

	receipt, err := WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "legacy transfer with preset fields reverted")
	s.Require().LessOrEqual(receipt.GasUsed, txn.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.Require().Zero(price.Cmp(gasPrice))
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("Legacy Test06PresetFieldsReachEstimate Result")
	s.T().Logf("\tNonce %d, gasPrice %s, estimated limit %d, used %d", nonce, gasPrice, txn.Gas(), receipt.GasUsed)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}
