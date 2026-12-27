package gaspriceoracle

import (
	"context"
	"errors"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type GasPriceOracleSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	CounterpartyKeyHex  string
	ChainID             *big.Int
	GasPriceOracleHex   string
	MulticallHex        string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	L1BufferPct         uint64
	TransferValue       *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	oracle   *GasPriceOracle
	contract *types.Address
	key      *types.PrivateKey
	from     *types.Address

	counterpartyKey   *types.PrivateKey
	counterparty      *types.Address
	counterpartyHolds bool
	counterpartyStart *big.Int
	counterpartyGot   *big.Int
	multicall         *types.Address
	recipient         *types.Address

	mu          *sync.Mutex
	totalFee    *big.Int
	wallets     []*types.PrivateKey
	authorities []*types.PrivateKey
}

func TestGasPriceOracleSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Optimism.GasPriceOracle == "" || c.Addresses.Standard.Multicall == "" {
		t.Skip("testenv: no OP Stack GasPriceOracle or Multicall3 configured for this network")
	}
	suite.Run(t, &GasPriceOracleSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		CounterpartyKeyHex:  "",
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		GasPriceOracleHex:   c.Addresses.Protocol.Optimism.GasPriceOracle,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		L1BufferPct:         25,
		TransferValue:       big.NewInt(1_000),
	})
}

func (s *GasPriceOracleSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.oracle = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	if s.CounterpartyKeyHex != "" {
		s.counterpartyKey, err = types.NewPrivateKeyFromHex(s.CounterpartyKeyHex)
		s.Require().NoError(err)
		s.counterparty = core.PubkeyToAddress(s.counterpartyKey.PublicKey())
		s.Require().False(s.counterparty.Equal(s.from), "counterparty must be a different account from the actor")
	}
	s.contract, err = types.NewAddressFromHex(s.GasPriceOracleHex)
	s.Require().NoError(err)
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "go-evmkit-gaspriceoracle-recipient-%d", time.Now().UnixNano())).Bytes()[12:])

	var balanceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &balanceHex)))
	s.T().Logf("SetupSuite: chainId %s, sender %s (balance %s wei), counterparty %v, GasPriceOracle %s, Multicall3 %s, recipient %s", s.ChainID, s.from, balanceHex, s.counterparty, s.contract, s.multicall, s.recipient)
}

func (s *GasPriceOracleSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(s.T().Context(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, 0, len(s.authorities))
		for _, authorityKey := range s.authorities {
			authority := core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			if err := s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), rpc.BlockTagLatest, &nonceHex)); err != nil {
				s.Assert().NoError(err, "nonce of authority %s", authority)
				continue
			}
			nonce, err := encoding.Hex.DecodeUint64(nonceHex)
			if !s.Assert().NoError(err, "nonce of authority %s", authority) {
				continue
			}
			revocation := core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: nonce}
			if !s.Assert().NoError(revocation.Sign(authorityKey)) {
				continue
			}
			revocations = append(revocations, revocation)
		}
		revokeCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
		revokeHash, err := tx.Submit(ctx, s.client, tx.NewSetCodeTxBuilder(), revokeCfg, s.key)
		if s.Assert().NoError(err, "revocation not sent; authorities stay delegated") {
			revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			if s.Assert().NoError(err, "revocation %s not mined", revokeHash) {
				s.Assert().True(revokeReceipt.Status, "revocation transaction reverted")
				revokeFee, err := s.oracle.ReceiptFee(ctx, NewReceiptFeeRequest(s.contract, revokeReceipt))
				if s.Assert().NoError(err) {
					s.totalFee.Add(s.totalFee, revokeFee.Total)
					s.T().Logf("TearDownSuite: revoked %d delegations (tx %s, fee %s wei = execution %s + L1 %s + operator %s)", len(revocations), revokeHash, revokeFee.Total, revokeFee.Execution, revokeFee.L1, revokeFee.Operator)
				}
			}
		}
	}

	dust := big.NewInt(0)
	sweepKeys := append([]*types.PrivateKey{}, s.wallets...)
	if s.counterpartyHolds {
		s.T().Logf("TearDownSuite: Test05 stopped after hop 1; sending the counterparty %s balance back to the actor", s.counterparty)
		sweepKeys = append(sweepKeys, s.counterpartyKey)
	}
	for _, walletKey := range sweepKeys {
		wallet := core.PubkeyToAddress(walletKey.PublicKey())
		var balanceHex string
		if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", wallet.String(), rpc.BlockTagLatest, &balanceHex)); err != nil {
			s.Assert().NoError(err, "balance of %s; its funds are not swept", wallet)
			continue
		}
		balance, err := encoding.Hex.DecodeBig(balanceHex)
		if !s.Assert().NoError(err, "balance of %s; its funds are not swept", wallet) {
			continue
		}
		if walletKey == s.counterpartyKey {
			gain := new(big.Int).Sub(balance, s.counterpartyStart)
			if gain.Cmp(s.counterpartyGot) > 0 {
				gain.Set(s.counterpartyGot)
			}
			s.T().Logf("TearDownSuite: counterparty %s holds %s wei, held %s before Test05 and got %s from hop 1; returning %s", wallet, balance, s.counterpartyStart, s.counterpartyGot, gain)
			balance = gain
		}
		if balance.Sign() <= 0 {
			continue
		}

		envelopeCfg := tx.NewDynamicFeeTxConfigurator(wallet, s.from, balance, nil).WithChainID(s.ChainID).WithGasLimit(21_000)
		envelope, err := tx.NewDynamicFeeTxBuilder().Build(ctx, envelopeCfg, s.client)
		if !s.Assert().NoError(err, "sweep of %s (%s wei) not packed", wallet, balance) {
			continue
		}
		value, err := s.oracle.SendMaxValue(ctx, nil, NewSendMaxValueRequest(s.contract, envelope, balance, s.L1BufferPct))
		if errors.Is(err, ErrInsufficientBalance) {
			dust.Add(dust, balance)
			s.T().Logf("TearDownSuite: left %s wei in %s (below its send-max fee budget)", balance, wallet)
			continue
		}
		if !s.Assert().NoError(err, "sweep of %s (%s wei) not priced", wallet, balance) {
			continue
		}
		packed := envelope.(*core.DynamicFeeTx)
		sweepCfg := tx.NewDynamicFeeTxConfigurator(wallet, s.from, value, nil).
			WithChainID(s.ChainID).
			WithNonce(packed.Nonce).
			WithGasLimit(packed.GasLimit).
			WithGasFeeCap(packed.GasFeeCap).
			WithGasTipCap(packed.GasTipCap)
		sweep, err := tx.NewDynamicFeeTxBuilder().Build(ctx, sweepCfg, s.client)
		if !s.Assert().NoError(err, "sweep of %s (%s wei) not packed", wallet, balance) {
			continue
		}
		if !s.Assert().NoError(sweep.Sign(walletKey)) {
			continue
		}
		raw, err := sweep.EncodeRLP()
		if !s.Assert().NoError(err) {
			continue
		}
		sweepHash, err := tx.Broadcast(ctx, s.client, raw)
		if !s.Assert().NoError(err, "sweep of %s (%s wei) not accepted", wallet, balance) {
			continue
		}
		sweepReceipt, err := tx.WaitForReceipt(ctx, s.client, sweepHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err, "sweep %s of %s not mined", sweepHash, wallet) {
			continue
		}
		s.Assert().True(sweepReceipt.Status, "sweep transaction reverted")
		sweepFee, err := s.oracle.ReceiptFee(ctx, NewReceiptFeeRequest(s.contract, sweepReceipt))
		if !s.Assert().NoError(err) {
			continue
		}
		s.totalFee.Add(s.totalFee, sweepFee.Total)
		left := new(big.Int).Sub(balance, value)
		left.Sub(left, sweepFee.Total)
		dust.Add(dust, left)
		s.T().Logf("TearDownSuite: swept %s wei from %s back to %s (tx %s, fee %s wei, left %s wei)", value, wallet, s.from, sweepHash, sweepFee.Total, left)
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
		s.T().Logf("GasPriceOracleSuite total fee spent (execution + L1 + operator): %s %s, left in fresh wallets: %s wei", decimal, s.NativeSymbol, dust)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *GasPriceOracleSuite) Test01ForkFlags() {
	fjord, err := s.oracle.IsFjord(s.ctx, nil, NewIsFjordRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(fjord, "every supported OP Stack chain is past Fjord")

	isthmus, err := s.oracle.IsIsthmus(s.ctx, nil, NewIsIsthmusRequest(s.contract))
	s.Require().NoError(err)
	jovian, err := s.oracle.IsJovian(s.ctx, nil, NewIsJovianRequest(s.contract))
	s.Require().NoError(err)
	s.T().Logf("Test01ForkFlags: Fjord %t, Isthmus %t, Jovian %t", fjord, isthmus, jovian)
}

func (s *GasPriceOracleSuite) Test02L1FeeWithinUpperBound() {
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.recipient, s.TransferValue, nil).WithChainID(s.ChainID).WithGasLimit(21_000)
	txn, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)
	unsigned, err := txn.SigningPayload()
	s.Require().NoError(err)

	var blockHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &blockHex)))
	opts := bind.NewCallOptions().WithBlock(blockHex)
	l1Fee, err := s.oracle.GetL1Fee(s.ctx, opts, NewGetL1FeeRequest(s.contract, unsigned))
	s.Require().NoError(err)
	bound, err := s.oracle.GetL1FeeUpperBound(s.ctx, opts, NewGetL1FeeUpperBoundRequest(s.contract, uint64(len(unsigned))))
	s.Require().NoError(err)
	operatorFee, err := s.oracle.GetOperatorFee(s.ctx, opts, NewGetOperatorFeeRequest(s.contract, txn.Gas()))
	s.Require().NoError(err)

	s.Require().LessOrEqual(l1Fee.Cmp(bound), 0, "getL1Fee %s above getL1FeeUpperBound %s", l1Fee, bound)
	if bound.Sign() > 0 {
		s.Require().Positive(l1Fee.Sign(), "L1 fee is 0 while the upper bound is %s", bound)
	}
	s.T().Logf("Test02L1FeeWithinUpperBound: block %s, unsigned tx %d bytes, L1 fee %s, upper bound %s, operator fee(%d) %s, max L2 fee %s", blockHex, len(unsigned), l1Fee, bound, txn.Gas(), operatorFee, txn.MaxFee())
}

func (s *GasPriceOracleSuite) Test03QuoteBudgetFundsTransfer() {
	senderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	sender := core.PubkeyToAddress(senderKey.PublicKey())
	s.mu.Lock()
	s.wallets = append(s.wallets, senderKey)
	s.mu.Unlock()

	cfg := tx.NewDynamicFeeTxConfigurator(sender, s.recipient, s.TransferValue, nil).WithChainID(s.ChainID).WithNonce(0).WithGasLimit(21_000)
	txn, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)
	quote, err := s.oracle.QuoteTx(s.ctx, nil, NewQuoteTxRequest(s.contract, txn, 21_000))
	s.Require().NoError(err)
	budget, err := quote.BalanceBudget(txn, s.L1BufferPct)
	s.Require().NoError(err)
	s.T().Logf("Test03QuoteBudgetFundsTransfer: quote at block %s: L1 fee %s, operator fee limit %s / estimate %s, max L2 fee %s, budget %s", quote.Block, quote.L1Fee, quote.OperatorFeeLimit, quote.OperatorFeeEstimate, txn.MaxFee(), budget)

	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, sender, budget, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.ctx, s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding transaction reverted")
	fundFee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, fundReceipt))
	s.Require().NoError(err)

	var fundedHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("funded", sender.String(), encoding.Hex.EncodeUint64(fundReceipt.BlockNumber), &fundedHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "sender balance not readable at the funding block")
	funded, err := encoding.Hex.DecodeBig(fundedHex)
	s.Require().NoError(err)
	s.Require().Zero(budget.Cmp(funded), "fresh sender holds %s, funded %s", funded, budget)

	s.Require().NoError(txn.Sign(senderKey))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	var hash *types.Hash
	broadcastCtx, cancelBroadcast := context.WithTimeout(s.ctx, 20*time.Second)
	defer cancelBroadcast()
	s.Require().Eventually(func() bool {
		sent, err := tx.Broadcast(broadcastCtx, s.client, raw)
		hash = sent
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "transfer funded with exactly the budget was not accepted")
	cancelBroadcast()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer reverted")
	fee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, receipt))
	s.Require().NoError(err)

	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fundFee.Total)
	s.totalFee.Add(s.totalFee, fee.Total)
	s.mu.Unlock()
	ratio := "n/a"
	if quote.L1Fee.Sign() > 0 {
		ratio = new(big.Rat).SetFrac(fee.L1, quote.L1Fee).FloatString(3)
	}
	s.T().Logf("Test03QuoteBudgetFundsTransfer: tx %s in block %d: execution %s, L1 %s (charged / quoted = %s), operator %s, total %s of budget %s", hash, receipt.BlockNumber, fee.Execution, fee.L1, ratio, fee.Operator, fee.Total, budget)
}

func (s *GasPriceOracleSuite) Test04ReceiptFeeMatchesBalanceDelta() {
	senderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	sender := core.PubkeyToAddress(senderKey.PublicKey())
	s.mu.Lock()
	s.wallets = append(s.wallets, senderKey)
	s.mu.Unlock()

	sizingCfg := tx.NewDynamicFeeTxConfigurator(sender, s.recipient, s.TransferValue, nil).WithChainID(s.ChainID).WithNonce(0).WithGasLimit(21_000)
	sizing, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, sizingCfg, s.client)
	s.Require().NoError(err)
	quote, err := s.oracle.QuoteTx(s.ctx, nil, NewQuoteTxRequest(s.contract, sizing, 0))
	s.Require().NoError(err)
	budget, err := quote.BalanceBudget(sizing, s.L1BufferPct)
	s.Require().NoError(err)
	funding := new(big.Int).Mul(budget, big.NewInt(2))

	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, sender, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.ctx, s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding transaction reverted")
	fundFee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, fundReceipt))
	s.Require().NoError(err)

	var beforeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("before", sender.String(), encoding.Hex.EncodeUint64(fundReceipt.BlockNumber), &beforeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "sender balance not readable at the funding block")
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	s.Require().Zero(funding.Cmp(before), "fresh sender holds %s, funded %s", before, funding)

	cfg := tx.NewDynamicFeeTxConfigurator(sender, s.recipient, s.TransferValue, nil).WithChainID(s.ChainID).WithNonce(0).WithGasLimit(21_000)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, senderKey)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer reverted")
	fee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, receipt))
	s.Require().NoError(err)

	var afterHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("after", sender.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "sender balance not readable at the transfer block")
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)

	spent := new(big.Int).Sub(before, after)
	spent.Sub(spent, s.TransferValue)
	s.Require().Zero(spent.Cmp(fee.Total), "balance dropped by %s besides the value, ReceiptFee says %s (execution %s + L1 %s + operator %s)", spent, fee.Total, fee.Execution, fee.L1, fee.Operator)

	s.Require().Equal(uint8(2), receipt.Type)
	s.Require().True(receipt.From.Equal(sender))
	s.Require().True(receipt.To.Equal(s.recipient))
	s.Require().GreaterOrEqual(receipt.CumulativeGasUsed, receipt.GasUsed)
	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	s.Require().Zero(fields.L1Fee.Cmp(fee.L1))
	s.Require().NotNil(fields.L1GasPrice)
	s.Require().NotNil(fields.L1GasUsed)
	s.Require().NotNil(fields.L1BlobBaseFee)
	s.Require().NotNil(fields.L1BaseFeeScalar)
	s.Require().NotNil(fields.L1BlobBaseFeeScalar)
	s.Require().Nil(fields.DepositNonce)
	s.Require().Nil(fields.DepositReceiptVersion)

	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fundFee.Total)
	s.totalFee.Add(s.totalFee, fee.Total)
	s.mu.Unlock()
	s.T().Logf("Test04ReceiptFeeMatchesBalanceDelta: tx %s: balance %s -> %s, value %s, fee %s = execution %s + L1 %s + operator %s", hash, before, after, s.TransferValue, fee.Total, fee.Execution, fee.L1, fee.Operator)
	s.T().Logf("\tl1GasPrice %s, l1GasUsed %s, l1BlobBaseFee %s, l1BaseFeeScalar %s, l1BlobBaseFeeScalar %s", fields.L1GasPrice, fields.L1GasUsed, fields.L1BlobBaseFee, fields.L1BaseFeeScalar, fields.L1BlobBaseFeeScalar)
	s.T().Logf("\toperatorFeeScalar %v, operatorFeeConstant %v, daFootprintGasScalar %v", fields.OperatorFeeScalar, fields.OperatorFeeConstant, fields.DAFootprintGasScalar)
}

func (s *GasPriceOracleSuite) Test05SendMaxRoundTrip() {
	if s.counterpartyKey == nil {
		s.T().Skip("no CounterpartyKeyHex set for the send-max round trip")
	}
	counterpartyKey := s.counterpartyKey
	counterparty := s.counterparty

	var actorStartHex, counterpartyStartHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("actor", s.from.String(), rpc.BlockTagLatest, &actorStartHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("counterparty", counterparty.String(), rpc.BlockTagLatest, &counterpartyStartHex)))
	actorStart, err := encoding.Hex.DecodeBig(actorStartHex)
	s.Require().NoError(err)
	counterpartyStart, err := encoding.Hex.DecodeBig(counterpartyStartHex)
	s.Require().NoError(err)
	s.mu.Lock()
	s.counterpartyStart = new(big.Int).Set(counterpartyStart)
	s.mu.Unlock()
	s.T().Logf("Test05SendMaxRoundTrip: start: actor %s holds %s wei, counterparty %s holds %s wei", s.from, actorStart, counterparty, counterpartyStart)

	firstEnvelopeCfg := tx.NewDynamicFeeTxConfigurator(s.from, counterparty, actorStart, nil).WithChainID(s.ChainID).WithGasLimit(21_000)
	firstEnvelope, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, firstEnvelopeCfg, s.client)
	s.Require().NoError(err)
	firstPacked := firstEnvelope.(*core.DynamicFeeTx)
	firstUnsigned, err := firstEnvelope.SigningPayload()
	s.Require().NoError(err)
	s.T().Logf("Test05SendMaxRoundTrip: hop 1 envelope: nonce %d, gas %d, feeCap %s, tip %s, max L2 fee %s, unsigned %d bytes", firstPacked.Nonce, firstPacked.GasLimit, firstPacked.GasFeeCap, firstPacked.GasTipCap, firstEnvelope.MaxFee(), len(firstUnsigned))
	firstValue, err := s.oracle.SendMaxValue(s.ctx, nil, NewSendMaxValueRequest(s.contract, firstEnvelope, actorStart, s.L1BufferPct))
	s.Require().NoError(err)
	firstCfg := tx.NewDynamicFeeTxConfigurator(s.from, counterparty, firstValue, nil).
		WithChainID(s.ChainID).
		WithNonce(firstPacked.Nonce).
		WithGasLimit(firstPacked.GasLimit).
		WithGasFeeCap(firstPacked.GasFeeCap).
		WithGasTipCap(firstPacked.GasTipCap)
	firstTx, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, firstCfg, s.client)
	s.Require().NoError(err)
	firstQuote, err := s.oracle.QuoteTx(s.ctx, nil, NewQuoteTxRequest(s.contract, firstTx, 21_000))
	s.Require().NoError(err)
	firstNeed, err := firstQuote.BalanceBudget(firstTx, 0)
	s.Require().NoError(err)
	s.T().Logf("Test05SendMaxRoundTrip: hop 1 send-max %s wei (reserved %s); fresh quote at block %s: L1 %s, operator limit %s, txpool needs %s of %s", firstValue, new(big.Int).Sub(actorStart, firstValue), firstQuote.Block, firstQuote.L1Fee, firstQuote.OperatorFeeLimit, firstNeed, actorStart)
	s.Require().LessOrEqual(firstNeed.Cmp(actorStart), 0, "hop 1 send-max %s needs %s at the fresh quote, balance %s", firstValue, firstNeed, actorStart)

	s.Require().NoError(firstTx.Sign(s.key))
	firstRaw, err := firstTx.EncodeRLP()
	s.Require().NoError(err)
	firstHash, err := tx.Broadcast(s.ctx, s.client, firstRaw)
	s.Require().NoError(err, "hop 1 send-max %s of %s was not accepted (fresh L1 quote %s)", firstValue, actorStart, firstQuote.L1Fee)
	firstReceipt, err := tx.WaitForReceipt(s.ctx, s.client, firstHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(firstReceipt.Status, "hop 1 send-max reverted")
	s.mu.Lock()
	s.counterpartyHolds = true
	s.counterpartyGot = new(big.Int).Set(firstValue)
	s.mu.Unlock()
	firstFee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, firstReceipt))
	s.Require().NoError(err)
	firstRatio := "n/a"
	if firstQuote.L1Fee.Sign() > 0 {
		firstRatio = new(big.Rat).SetFrac(firstFee.L1, firstQuote.L1Fee).FloatString(3)
	}
	s.T().Logf("Test05SendMaxRoundTrip: hop 1 tx %s in block %d: gasUsed %d x price %s = %s, L1 %s (charged / quoted = %s), operator %s, total %s", firstHash, firstReceipt.BlockNumber, firstReceipt.GasUsed, firstReceipt.EffectiveGasPrice, firstFee.Execution, firstFee.L1, firstRatio, firstFee.Operator, firstFee.Total)

	var actorBeforeFirstHex, actorAfterFirstHex, counterpartyBeforeFirstHex, counterpartyAfterFirstHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("actorBefore", s.from.String(), encoding.Hex.EncodeUint64(firstReceipt.BlockNumber-1), &actorBeforeFirstHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("actorAfter", s.from.String(), encoding.Hex.EncodeUint64(firstReceipt.BlockNumber), &actorAfterFirstHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("counterpartyBefore", counterparty.String(), encoding.Hex.EncodeUint64(firstReceipt.BlockNumber-1), &counterpartyBeforeFirstHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("counterpartyAfter", counterparty.String(), encoding.Hex.EncodeUint64(firstReceipt.BlockNumber), &counterpartyAfterFirstHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable around the hop 1 block")
	actorBeforeFirst, err := encoding.Hex.DecodeBig(actorBeforeFirstHex)
	s.Require().NoError(err)
	actorAfterFirst, err := encoding.Hex.DecodeBig(actorAfterFirstHex)
	s.Require().NoError(err)
	counterpartyBeforeFirst, err := encoding.Hex.DecodeBig(counterpartyBeforeFirstHex)
	s.Require().NoError(err)
	counterpartyAfterFirst, err := encoding.Hex.DecodeBig(counterpartyAfterFirstHex)
	s.Require().NoError(err)
	s.T().Logf("Test05SendMaxRoundTrip: hop 1 balances: actor %s -> %s, counterparty %s -> %s", actorBeforeFirst, actorAfterFirst, counterpartyBeforeFirst, counterpartyAfterFirst)
	s.Require().Zero(new(big.Int).Add(counterpartyBeforeFirst, firstValue).Cmp(counterpartyAfterFirst), "counterparty gained %s, actor sent %s", new(big.Int).Sub(counterpartyAfterFirst, counterpartyBeforeFirst), firstValue)
	firstSpent := new(big.Int).Sub(actorBeforeFirst, actorAfterFirst)
	firstSpent.Sub(firstSpent, firstValue)
	s.Require().Zero(firstSpent.Cmp(firstFee.Total), "actor paid %s besides the value, ReceiptFee says %s", firstSpent, firstFee.Total)
	s.T().Logf("Test05SendMaxRoundTrip: hop 1 left %s wei in the actor (%s of the value)", actorAfterFirst, new(big.Rat).SetFrac(actorAfterFirst, firstValue).FloatString(6))

	secondEnvelopeCfg := tx.NewDynamicFeeTxConfigurator(counterparty, s.from, counterpartyAfterFirst, nil).WithChainID(s.ChainID).WithGasLimit(21_000)
	secondEnvelope, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, secondEnvelopeCfg, s.client)
	s.Require().NoError(err)
	secondPacked := secondEnvelope.(*core.DynamicFeeTx)
	secondUnsigned, err := secondEnvelope.SigningPayload()
	s.Require().NoError(err)
	s.T().Logf("Test05SendMaxRoundTrip: hop 2 envelope: nonce %d, gas %d, feeCap %s, tip %s, max L2 fee %s, unsigned %d bytes", secondPacked.Nonce, secondPacked.GasLimit, secondPacked.GasFeeCap, secondPacked.GasTipCap, secondEnvelope.MaxFee(), len(secondUnsigned))
	secondValue, err := s.oracle.SendMaxValue(s.ctx, nil, NewSendMaxValueRequest(s.contract, secondEnvelope, counterpartyAfterFirst, s.L1BufferPct))
	s.Require().NoError(err)
	secondCfg := tx.NewDynamicFeeTxConfigurator(counterparty, s.from, secondValue, nil).
		WithChainID(s.ChainID).
		WithNonce(secondPacked.Nonce).
		WithGasLimit(secondPacked.GasLimit).
		WithGasFeeCap(secondPacked.GasFeeCap).
		WithGasTipCap(secondPacked.GasTipCap)
	secondTx, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, secondCfg, s.client)
	s.Require().NoError(err)
	secondQuote, err := s.oracle.QuoteTx(s.ctx, nil, NewQuoteTxRequest(s.contract, secondTx, 21_000))
	s.Require().NoError(err)
	secondNeed, err := secondQuote.BalanceBudget(secondTx, 0)
	s.Require().NoError(err)
	s.T().Logf("Test05SendMaxRoundTrip: hop 2 send-max %s wei (reserved %s); fresh quote at block %s: L1 %s, operator limit %s, txpool needs %s of %s", secondValue, new(big.Int).Sub(counterpartyAfterFirst, secondValue), secondQuote.Block, secondQuote.L1Fee, secondQuote.OperatorFeeLimit, secondNeed, counterpartyAfterFirst)
	s.Require().LessOrEqual(secondNeed.Cmp(counterpartyAfterFirst), 0, "hop 2 send-max %s needs %s at the fresh quote, balance %s", secondValue, secondNeed, counterpartyAfterFirst)

	s.Require().NoError(secondTx.Sign(counterpartyKey))
	secondRaw, err := secondTx.EncodeRLP()
	s.Require().NoError(err)
	secondHash, err := tx.Broadcast(s.ctx, s.client, secondRaw)
	s.Require().NoError(err, "hop 2 send-max %s of %s back to the actor was not accepted; the funds stay in the counterparty %s", secondValue, counterpartyAfterFirst, counterparty)
	secondReceipt, err := tx.WaitForReceipt(s.ctx, s.client, secondHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(secondReceipt.Status, "hop 2 send-max reverted")
	s.mu.Lock()
	s.counterpartyHolds = false
	s.mu.Unlock()
	secondFee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, secondReceipt))
	s.Require().NoError(err)
	secondRatio := "n/a"
	if secondQuote.L1Fee.Sign() > 0 {
		secondRatio = new(big.Rat).SetFrac(secondFee.L1, secondQuote.L1Fee).FloatString(3)
	}
	s.T().Logf("Test05SendMaxRoundTrip: hop 2 tx %s in block %d: gasUsed %d x price %s = %s, L1 %s (charged / quoted = %s), operator %s, total %s", secondHash, secondReceipt.BlockNumber, secondReceipt.GasUsed, secondReceipt.EffectiveGasPrice, secondFee.Execution, secondFee.L1, secondRatio, secondFee.Operator, secondFee.Total)

	var actorBeforeSecondHex, actorAfterSecondHex, counterpartyBeforeSecondHex, counterpartyAfterSecondHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("actorBefore", s.from.String(), encoding.Hex.EncodeUint64(secondReceipt.BlockNumber-1), &actorBeforeSecondHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("actorAfter", s.from.String(), encoding.Hex.EncodeUint64(secondReceipt.BlockNumber), &actorAfterSecondHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("counterpartyBefore", counterparty.String(), encoding.Hex.EncodeUint64(secondReceipt.BlockNumber-1), &counterpartyBeforeSecondHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("counterpartyAfter", counterparty.String(), encoding.Hex.EncodeUint64(secondReceipt.BlockNumber), &counterpartyAfterSecondHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable around the hop 2 block")
	actorBeforeSecond, err := encoding.Hex.DecodeBig(actorBeforeSecondHex)
	s.Require().NoError(err)
	actorAfterSecond, err := encoding.Hex.DecodeBig(actorAfterSecondHex)
	s.Require().NoError(err)
	counterpartyBeforeSecond, err := encoding.Hex.DecodeBig(counterpartyBeforeSecondHex)
	s.Require().NoError(err)
	counterpartyAfterSecond, err := encoding.Hex.DecodeBig(counterpartyAfterSecondHex)
	s.Require().NoError(err)
	s.T().Logf("Test05SendMaxRoundTrip: hop 2 balances: counterparty %s -> %s, actor %s -> %s", counterpartyBeforeSecond, counterpartyAfterSecond, actorBeforeSecond, actorAfterSecond)
	s.Require().Zero(new(big.Int).Add(actorBeforeSecond, secondValue).Cmp(actorAfterSecond), "actor gained %s, counterparty sent %s", new(big.Int).Sub(actorAfterSecond, actorBeforeSecond), secondValue)
	secondSpent := new(big.Int).Sub(counterpartyBeforeSecond, counterpartyAfterSecond)
	secondSpent.Sub(secondSpent, secondValue)
	s.Require().Zero(secondSpent.Cmp(secondFee.Total), "counterparty paid %s besides the value, ReceiptFee says %s", secondSpent, secondFee.Total)

	fees := new(big.Int).Add(firstFee.Total, secondFee.Total)
	actorLoss := new(big.Int).Sub(actorStart, actorAfterSecond)
	counterpartyGain := new(big.Int).Sub(counterpartyAfterSecond, counterpartyStart)
	s.Require().Zero(new(big.Int).Sub(actorLoss, counterpartyGain).Cmp(fees), "actor lost %s, counterparty gained %s, fees %s", actorLoss, counterpartyGain, fees)

	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fees)
	s.mu.Unlock()
	s.T().Logf("Test05SendMaxRoundTrip: round trip done: actor %s -> %s (net change %s), counterparty %s -> %s (net change %s; hop 2 sends its whole balance, so it ends holding only its own reserve minus the fee), fees %s + %s = %s", actorStart, actorAfterSecond, new(big.Int).Neg(actorLoss), counterpartyStart, counterpartyAfterSecond, counterpartyGain, firstFee.Total, secondFee.Total, fees)
}

func (s *GasPriceOracleSuite) Test06SelfSponsoredSetCode() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.wallets = append(s.wallets, authorityKey)
	s.mu.Unlock()

	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 1}
	s.Require().NoError(auth.Sign(authorityKey))
	data, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
	s.Require().NoError(err)
	cfg := tx.NewSetCodeTxConfigurator(authority, authority, big.NewInt(0), data, []core.Authorization{auth}).
		WithChainID(s.ChainID).
		WithNonce(0).
		WithGasLimitBuffer(s.LimitBuffer)
	txn, err := tx.NewSetCodeTxBuilder().Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)
	unsigned, err := txn.SigningPayload()
	s.Require().NoError(err)
	authList, err := core.EncodeAuthorizationList([]core.Authorization{auth})
	s.Require().NoError(err)
	s.Require().Equal(authList, unsigned[len(unsigned)-len(authList):], "the priced payload must end with the signed authorization list")

	quote, err := s.oracle.QuoteTx(s.ctx, nil, NewQuoteTxRequest(s.contract, txn, 0))
	s.Require().NoError(err)
	budget, err := quote.BalanceBudget(txn, s.L1BufferPct)
	s.Require().NoError(err)

	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, authority, budget, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.ctx, s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding transaction reverted")
	fundFee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, fundReceipt))
	s.Require().NoError(err)

	var fundedHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("funded", authority.String(), encoding.Hex.EncodeUint64(fundReceipt.BlockNumber), &fundedHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority balance not readable at the funding block")
	funded, err := encoding.Hex.DecodeBig(fundedHex)
	s.Require().NoError(err)
	s.Require().Zero(budget.Cmp(funded), "fresh authority holds %s, funded %s", funded, budget)

	s.Require().NoError(txn.Sign(authorityKey))
	raw, err := txn.EncodeRLP()
	s.Require().NoError(err)
	var hash *types.Hash
	broadcastCtx, cancelBroadcast := context.WithTimeout(s.ctx, 20*time.Second)
	defer cancelBroadcast()
	s.Require().Eventually(func() bool {
		sent, err := tx.Broadcast(broadcastCtx, s.client, raw)
		hash = sent
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "self-sponsored type-4 funded with its budget %s was not accepted", budget)
	cancelBroadcast()
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "self-sponsored type-4 reverted")
	fee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, receipt))
	s.Require().NoError(err)

	var afterHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("after", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority balance not readable at the type-4 block")
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	spent := new(big.Int).Sub(budget, after)
	s.Require().Zero(spent.Cmp(fee.Total), "authority paid %s, ReceiptFee says %s (execution %s + L1 %s + operator %s)", spent, fee.Total, fee.Execution, fee.L1, fee.Operator)

	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the type-4 block")
	s.Require().Equal(strings.ToLower("0xef0100"+s.multicall.String()[2:]), strings.ToLower(codeHex), "self-sponsored authorization was not applied")

	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fundFee.Total)
	s.totalFee.Add(s.totalFee, fee.Total)
	s.mu.Unlock()
	ratio := "n/a"
	if quote.L1Fee.Sign() > 0 {
		ratio = new(big.Rat).SetFrac(fee.L1, quote.L1Fee).FloatString(3)
	}
	s.T().Logf("Test06SelfSponsoredSetCode: tx %s in block %d (quoted at %s), unsigned %d bytes, quoted L1 %s, charged L1 %s (charged / quoted = %s), fee %s = execution %s + L1 %s + operator %s of budget %s", hash, receipt.BlockNumber, quote.Block, len(unsigned), quote.L1Fee, fee.L1, ratio, fee.Total, fee.Execution, fee.L1, fee.Operator, budget)
}

func (s *GasPriceOracleSuite) Test07SponsoredSetCode() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))
	data, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
	s.Require().NoError(err)

	cfg := tx.NewSetCodeTxConfigurator(s.from, authority, big.NewInt(0), data, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewSetCodeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "sponsored type-4 reverted")
	fee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, receipt))
	s.Require().NoError(err)

	var beforeHex, afterHex, authorityHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.from.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &beforeHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.from.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &afterHex)) == nil &&
			s.client.Call(s.ctx, rpc.ETHGetBalance("authority", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &authorityHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "balances not readable around the sponsored block")
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	authorityBalance, err := encoding.Hex.DecodeBig(authorityHex)
	s.Require().NoError(err)

	spent := new(big.Int).Sub(before, after)
	s.Require().Zero(spent.Cmp(fee.Total), "sponsor paid %s, ReceiptFee says %s (execution %s + L1 %s + operator %s)", spent, fee.Total, fee.Execution, fee.L1, fee.Operator)
	s.Require().Zero(authorityBalance.Sign(), "authority paid nothing, holds %s", authorityBalance)

	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the sponsored block")
	s.Require().Equal(strings.ToLower("0xef0100"+s.multicall.String()[2:]), strings.ToLower(codeHex), "sponsored authorization was not applied")

	s.mu.Lock()
	s.totalFee.Add(s.totalFee, fee.Total)
	s.mu.Unlock()
	s.T().Logf("Test07SponsoredSetCode: %s sponsored %s's delegation (tx %s, block %d): fee %s = execution %s + L1 %s + operator %s", s.from, authority, hash, receipt.BlockNumber, fee.Total, fee.Execution, fee.L1, fee.Operator)
}

func (s *GasPriceOracleSuite) Test08DepositReceipt() {
	var blockHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &blockHex)))

	var receipts []core.Receipt
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockReceipts("receipts", blockHex, &receipts)))
	s.Require().NotEmpty(receipts)

	s.Require().True(receipts[0].Mined())
	s.Require().Equal(uint8(0x7e), receipts[0].Type, "an OP Stack block starts with the L1 attributes deposit")
	fields, err := DecodeReceiptFields(&receipts[0])
	s.Require().NoError(err)
	s.Require().NotNil(fields.DepositNonce)
	s.Require().NotNil(fields.DepositReceiptVersion)

	fee, err := s.oracle.ReceiptFee(s.ctx, NewReceiptFeeRequest(s.contract, &receipts[0]))
	s.Require().ErrorIs(err, ErrDepositTx)
	s.Require().Nil(fee)

	s.T().Logf("Test08DepositReceipt: block %s, deposit tx %s", blockHex, receipts[0].TxHash)
	s.T().Logf("\tdepositNonce %s, depositReceiptVersion %s, receipts in block %d", fields.DepositNonce, fields.DepositReceiptVersion, len(receipts))
}

func (s *GasPriceOracleSuite) Test09HashPinnedQuoteMatchesNumberPin() {
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.recipient, s.TransferValue, nil).WithChainID(s.ChainID).WithGasLimit(21_000)
	txn, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)

	byNumber, err := bind.PinBlock(s.ctx, s.client, nil)
	s.Require().NoError(err)
	byHash, err := bind.PinBlockHash(s.ctx, s.client, byNumber)
	s.Require().NoError(err)
	s.Require().NotEqual(byNumber.Block, byHash.Block)

	numberQuote, err := s.oracle.QuoteTx(s.ctx, byNumber, NewQuoteTxRequest(s.contract, txn, 21_000))
	s.Require().NoError(err)
	hashQuote, err := s.oracle.QuoteTx(s.ctx, byHash, NewQuoteTxRequest(s.contract, txn, 21_000))
	s.Require().NoError(err)
	s.Require().Equal(byNumber.Block, numberQuote.Block)
	s.Require().Equal(byHash.Block, hashQuote.Block)
	s.Require().Zero(numberQuote.L1Fee.Cmp(hashQuote.L1Fee), "L1 fee %s by number, %s by hash", numberQuote.L1Fee, hashQuote.L1Fee)
	s.Require().Zero(numberQuote.OperatorFeeLimit.Cmp(hashQuote.OperatorFeeLimit))
	s.Require().Zero(numberQuote.OperatorFeeEstimate.Cmp(hashQuote.OperatorFeeEstimate))

	balance := big.NewInt(1_000_000_000_000_000_000)
	sweepCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.recipient, balance, nil).WithChainID(s.ChainID).WithGasLimit(21_000)
	sweep, err := tx.NewDynamicFeeTxBuilder().Build(s.ctx, sweepCfg, s.client)
	s.Require().NoError(err)
	numberMax, err := s.oracle.SendMaxValue(s.ctx, byNumber, NewSendMaxValueRequest(s.contract, sweep, balance, s.L1BufferPct))
	s.Require().NoError(err)
	hashMax, err := s.oracle.SendMaxValue(s.ctx, byHash, NewSendMaxValueRequest(s.contract, sweep, balance, s.L1BufferPct))
	s.Require().NoError(err)
	s.Require().Zero(numberMax.Cmp(hashMax), "send max %s by number, %s by hash", numberMax, hashMax)

	s.T().Logf("Test09HashPinnedQuoteMatchesNumberPin: block %s = %s, L1 fee %s, operator fee limit %s / estimate %s, send max of %s: %s", byNumber.Block, byHash.Block, hashQuote.L1Fee, hashQuote.OperatorFeeLimit, hashQuote.OperatorFeeEstimate, balance, hashMax)
}
