package tx

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ReplaceSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	StuckWindow         time.Duration
	StuckTip            *big.Int
	TransferValue       *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	from      *types.Address
	recipient *types.Address

	totalFee *big.Int
}

func TestReplaceSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)

	suite.Run(t, &ReplaceSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		StuckWindow:         15 * time.Second,
		StuckTip:            big.NewInt(1),
		TransferValue:       big.NewInt(1_000),
	})
}

func (s *ReplaceSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "go-evmkit-tx-replace-%d", time.Now().UnixNano())).Bytes()[12:])

	var latestHex, pendingHex, balanceHex string
	elems := rpc.Elements{}
	elems.With(rpc.ETHGetTransactionCount("latest", s.from.String(), rpc.BlockTagLatest, &latestHex))
	elems.With(rpc.ETHGetTransactionCount("pending", s.from.String(), rpc.BlockTagPending, &pendingHex))
	elems.With(rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &balanceHex))
	s.Require().NoError(s.client.Batch(s.ctx, elems))
	s.Require().Equal(latestHex, pendingHex, "the actor already has pending transactions (latest nonce %s, pending %s); clear them first", latestHex, pendingHex)
	s.T().Logf("SetupSuite: actor %s, nonce %s, balance %s wei, recipient %s, stuck tip %s wei", s.from, latestHex, balanceHex, s.recipient, s.StuckTip)
}

func (s *ReplaceSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(s.T().Context(), s.Timeout)
	defer cancel()

	for range 5 {
		var latestHex, pendingHex string
		elems := rpc.Elements{}
		elems.With(rpc.ETHGetTransactionCount("latest", s.from.String(), rpc.BlockTagLatest, &latestHex))
		elems.With(rpc.ETHGetTransactionCount("pending", s.from.String(), rpc.BlockTagPending, &pendingHex))
		if !s.Assert().NoError(s.client.Batch(ctx, elems)) || latestHex == pendingHex {
			break
		}
		latest, err := encoding.Hex.DecodeUint64(latestHex)
		if !s.Assert().NoError(err) {
			break
		}
		cfg := NewNonceCancelTxConfigurator(s.from, latest).WithBumpPercent(100)
		cancelHash, err := Submit(ctx, s.client, NewCancelTxBuilder(), cfg, s.key)
		if !s.Assert().NoError(err, "teardown cancel of nonce %d", latest) {
			break
		}
		receipt, err := WaitForReplacement(ctx, s.client, s.from, latest, []*types.Hash{cancelHash}, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err, "teardown cancel of nonce %d not mined", latest) {
			break
		}
		if receipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		}
		s.T().Logf("TearDownSuite: cancelled leftover nonce %d (tx %s)", latest, cancelHash)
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
		s.T().Logf("ReplaceSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ReplaceSuite) Test01SpeedUpByHash() {
	var block map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block)))
	baseFee := new(big.Int)
	if hex, ok := block["baseFeePerGas"].(string); ok {
		var err error
		baseFee, err = encoding.Hex.DecodeBig(hex)
		s.Require().NoError(err)
	}
	stuckFeeCap := new(big.Int).Div(baseFee, big.NewInt(2))
	if stuckFeeCap.Cmp(s.StuckTip) < 0 {
		stuckFeeCap = new(big.Int).Set(s.StuckTip)
	}
	stuckCfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, s.TransferValue, nil).WithGasLimit(21_000).WithGasTipCap(s.StuckTip).WithGasFeeCap(stuckFeeCap)
	stuck, err := NewDynamicFeeTxBuilder().Build(s.ctx, stuckCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(stuck.Sign(s.key))
	stuckRaw, err := stuck.EncodeRLP()
	s.Require().NoError(err)
	stuckHash, err := Broadcast(s.ctx, s.client, stuckRaw)
	if err != nil {
		s.T().Skipf("the node rejects a transaction priced below the market (tip %s, fee cap %s, base fee %s): %v", s.StuckTip, stuckFeeCap, baseFee, err)
	}
	s.T().Logf("Test01SpeedUpByHash: sent low-fee tx %s at nonce %d (tip %s, fee cap %s, base fee %s)", stuckHash, stuck.AddressNonce(), s.StuckTip, stuckFeeCap, baseFee)

	time.Sleep(s.StuckWindow)
	fetched, err := GetTransaction(s.ctx, s.client, stuckHash)
	s.Require().NoError(err)
	if !fetched.Pending {
		s.T().Skipf("this chain mined the low-fee tx in block %d; nothing to speed up", fetched.BlockNumber)
	}
	original := fetched.Tx.(*core.DynamicFeeTx)
	s.Require().Zero(s.StuckTip.Cmp(original.GasTipCap))
	s.T().Logf("Test01SpeedUpByHash: still pending after %s; fetched it back by hash", s.StuckWindow)

	replacement, err := NewSpeedUpTxBuilder().Build(s.ctx, NewSpeedUpTxConfigurator(fetched.Tx), s.client)
	s.Require().NoError(err)
	bumped := replacement.(*core.DynamicFeeTx)
	s.Require().Equal(original.Nonce, bumped.Nonce)
	s.Require().True(original.To.Equal(bumped.To))
	s.Require().Zero(original.Value.Cmp(bumped.Value))
	s.Require().Equal(original.GasLimit, bumped.GasLimit)
	s.Require().NoError(replacement.Sign(s.key))
	replacementRaw, err := replacement.EncodeRLP()
	s.Require().NoError(err)
	replacementHash, err := Broadcast(s.ctx, s.client, replacementRaw)
	s.Require().NoError(err, "the pool rejected the replacement (tip %s, fee cap %s)", bumped.GasTipCap, bumped.GasFeeCap)

	receipt, err := WaitForReplacement(s.ctx, s.client, s.from, original.Nonce, []*types.Hash{stuckHash, replacementHash}, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.TxHash.Equal(replacementHash), "mined %s, expected the replacement %s", receipt.TxHash, replacementHash)
	s.Require().True(receipt.Status, "replacement reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	var beforeHex, afterHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "recipient balance not readable around the replacement block")
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(before, s.TransferValue).Cmp(after), "the sped-up transfer delivers the same value")

	_, err = GetTransaction(s.ctx, s.client, stuckHash)
	s.T().Logf("Test01SpeedUpByHash: replacement %s mined in block %d (tip %s -> %s, fee cap %s -> %s); looking up the replaced tx now gives %v", replacementHash, receipt.BlockNumber, original.GasTipCap, bumped.GasTipCap, original.GasFeeCap, bumped.GasFeeCap, err)
}

func (s *ReplaceSuite) Test02CancelFromRawTransaction() {
	var block map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block)))
	baseFee := new(big.Int)
	if hex, ok := block["baseFeePerGas"].(string); ok {
		var err error
		baseFee, err = encoding.Hex.DecodeBig(hex)
		s.Require().NoError(err)
	}
	stuckFeeCap := new(big.Int).Div(baseFee, big.NewInt(2))
	if stuckFeeCap.Cmp(s.StuckTip) < 0 {
		stuckFeeCap = new(big.Int).Set(s.StuckTip)
	}
	stuckCfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, s.TransferValue, nil).WithGasLimit(21_000).WithGasTipCap(s.StuckTip).WithGasFeeCap(stuckFeeCap)
	stuck, err := NewDynamicFeeTxBuilder().Build(s.ctx, stuckCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(stuck.Sign(s.key))
	stuckRaw, err := stuck.EncodeRLP()
	s.Require().NoError(err)
	stuckHash, err := Broadcast(s.ctx, s.client, stuckRaw)
	if err != nil {
		s.T().Skipf("the node rejects a transaction priced below the market: %v", err)
	}
	time.Sleep(s.StuckWindow)
	fetched, err := GetTransaction(s.ctx, s.client, stuckHash)
	s.Require().NoError(err)
	if !fetched.Pending {
		s.T().Skipf("this chain mined the low-fee tx in block %d; nothing to cancel", fetched.BlockNumber)
	}
	s.T().Logf("Test02CancelFromRawTransaction: low-fee tx %s still pending at nonce %d", stuckHash, stuck.AddressNonce())

	original, err := core.DecodeTransaction(stuckRaw)
	s.Require().NoError(err)
	cancelTx, err := NewCancelTxBuilder().Build(s.ctx, NewCancelTxConfigurator(original), s.client)
	s.Require().NoError(err)
	cancelDyn := cancelTx.(*core.DynamicFeeTx)
	s.Require().True(cancelDyn.To.Equal(s.from), "an account without code cancels with a self-transfer")
	s.Require().Zero(cancelDyn.Amount().Sign())
	s.Require().Equal(stuck.AddressNonce(), cancelDyn.Nonce)
	s.Require().NoError(cancelTx.Sign(s.key))
	cancelRaw, err := cancelTx.EncodeRLP()
	s.Require().NoError(err)
	cancelHash, err := Broadcast(s.ctx, s.client, cancelRaw)
	s.Require().NoError(err)

	receipt, err := WaitForReplacement(s.ctx, s.client, s.from, stuck.AddressNonce(), []*types.Hash{stuckHash, cancelHash}, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.TxHash.Equal(cancelHash), "mined %s, expected the cancel %s", receipt.TxHash, cancelHash)
	s.Require().True(receipt.Status)
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	var beforeHex, afterHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.recipient.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "recipient balance not readable around the cancel block")
	s.Require().Equal(beforeHex, afterHex, "the cancelled transfer must not reach the recipient")
	s.T().Logf("Test02CancelFromRawTransaction: cancel %s mined in block %d (tip %s, fee cap %s); recipient unchanged at %s", cancelHash, receipt.BlockNumber, cancelDyn.GasTipCap, cancelDyn.GasFeeCap, afterHex)
}

func (s *ReplaceSuite) Test03CancelByNonce() {
	var block map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block)))
	baseFee := new(big.Int)
	if hex, ok := block["baseFeePerGas"].(string); ok {
		var err error
		baseFee, err = encoding.Hex.DecodeBig(hex)
		s.Require().NoError(err)
	}
	stuckFeeCap := new(big.Int).Div(baseFee, big.NewInt(2))
	if stuckFeeCap.Cmp(s.StuckTip) < 0 {
		stuckFeeCap = new(big.Int).Set(s.StuckTip)
	}
	stuckCfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, s.TransferValue, nil).WithGasLimit(21_000).WithGasTipCap(s.StuckTip).WithGasFeeCap(stuckFeeCap)
	stuck, err := NewDynamicFeeTxBuilder().Build(s.ctx, stuckCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(stuck.Sign(s.key))
	stuckRaw, err := stuck.EncodeRLP()
	s.Require().NoError(err)
	stuckHash, err := Broadcast(s.ctx, s.client, stuckRaw)
	if err != nil {
		s.T().Skipf("the node rejects a transaction priced below the market: %v", err)
	}
	time.Sleep(s.StuckWindow)

	var latestHex, pendingHex string
	elems := rpc.Elements{}
	elems.With(rpc.ETHGetTransactionCount("latest", s.from.String(), rpc.BlockTagLatest, &latestHex))
	elems.With(rpc.ETHGetTransactionCount("pending", s.from.String(), rpc.BlockTagPending, &pendingHex))
	s.Require().NoError(s.client.Batch(s.ctx, elems))
	latest, err := encoding.Hex.DecodeUint64(latestHex)
	s.Require().NoError(err)
	pending, err := encoding.Hex.DecodeUint64(pendingHex)
	s.Require().NoError(err)
	if latest != stuck.AddressNonce() {
		s.T().Skipf("this chain mined the low-fee tx; latest nonce is %d", latest)
	}
	s.Require().Greater(pending, latest, "a stuck tx shows up as latest < pending")
	s.T().Logf("Test03CancelByNonce: detected the stuck nonce %d from latest %s < pending %s, without its hash or fees", latest, latestHex, pendingHex)

	cancelTx, err := NewCancelTxBuilder().Build(s.ctx, NewNonceCancelTxConfigurator(s.from, latest), s.client)
	s.Require().NoError(err)
	s.Require().NoError(cancelTx.Sign(s.key))
	cancelRaw, err := cancelTx.EncodeRLP()
	s.Require().NoError(err)
	cancelHash, err := Broadcast(s.ctx, s.client, cancelRaw)
	s.Require().NoError(err, "market fees should clear a stuck tx that paid less than the market")

	receipt, err := WaitForReplacement(s.ctx, s.client, s.from, latest, []*types.Hash{stuckHash, cancelHash}, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.TxHash.Equal(cancelHash))
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("Test03CancelByNonce: cancel %s mined in block %d at market fees (tip %s, fee cap %s)", cancelHash, receipt.BlockNumber, cancelTx.(*core.DynamicFeeTx).GasTipCap, cancelTx.(*core.DynamicFeeTx).GasFeeCap)
}

func (s *ReplaceSuite) Test04UnderpricedReplacementIsCaughtBeforeBroadcast() {
	var block map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block)))
	baseFee := new(big.Int)
	if hex, ok := block["baseFeePerGas"].(string); ok {
		var err error
		baseFee, err = encoding.Hex.DecodeBig(hex)
		s.Require().NoError(err)
	}
	stuckFeeCap := new(big.Int).Div(baseFee, big.NewInt(2))
	if stuckFeeCap.Cmp(s.StuckTip) < 0 {
		stuckFeeCap = new(big.Int).Set(s.StuckTip)
	}
	stuckCfg := NewDynamicFeeTxConfigurator(s.from, s.recipient, s.TransferValue, nil).WithGasLimit(21_000).WithGasTipCap(s.StuckTip).WithGasFeeCap(stuckFeeCap)
	stuck, err := NewDynamicFeeTxBuilder().Build(s.ctx, stuckCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(stuck.Sign(s.key))
	stuckRaw, err := stuck.EncodeRLP()
	s.Require().NoError(err)
	stuckHash, err := Broadcast(s.ctx, s.client, stuckRaw)
	if err != nil {
		s.T().Skipf("the node rejects a transaction priced below the market: %v", err)
	}

	same, err := NewSpeedUpTxBuilder().Build(s.ctx, NewSpeedUpTxConfigurator(stuck).WithGasTipCap(s.StuckTip).WithGasFeeCap(stuckFeeCap), s.client)
	s.Require().ErrorIs(err, ErrBumpTooSmall, "re-sending the same fees is refused before it reaches the pool")
	s.Require().Nil(same)

	replacement, err := NewSpeedUpTxBuilder().Build(s.ctx, NewSpeedUpTxConfigurator(stuck).WithBumpPercent(50), s.client)
	s.Require().NoError(err)
	s.Require().NoError(replacement.Sign(s.key))
	replacementRaw, err := replacement.EncodeRLP()
	s.Require().NoError(err)
	replacementHash, err := Broadcast(s.ctx, s.client, replacementRaw)
	s.Require().NoError(err)
	receipt, err := WaitForReplacement(s.ctx, s.client, s.from, stuck.AddressNonce(), []*types.Hash{stuckHash, replacementHash}, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("Test04UnderpricedReplacementIsCaughtBeforeBroadcast: same fees refused with ErrBumpTooSmall; a 50%% bump replaced %s with %s (mined %s in block %d)", stuckHash, replacementHash, receipt.TxHash, receipt.BlockNumber)
}
