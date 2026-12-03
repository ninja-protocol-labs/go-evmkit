package gaspriceoracle

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

func TestConstructors(t *testing.T) {
	txn := &core.DynamicFeeTx{GasLimit: 21_000, Value: big.NewInt(5)}
	balance := big.NewInt(9)
	receipt := &tx.Receipt{GasUsed: 1}
	l1Fee := big.NewInt(3)
	limit := big.NewInt(4)
	estimate := big.NewInt(2)

	l1Req := NewGetL1FeeRequest(DefaultGasPriceOracleAddress, []byte{0x02})
	require.Same(t, DefaultGasPriceOracleAddress, l1Req.Contract)
	require.Equal(t, []byte{0x02}, l1Req.UnsignedTx)

	boundReq := NewGetL1FeeUpperBoundRequest(DefaultGasPriceOracleAddress, 7)
	require.Same(t, DefaultGasPriceOracleAddress, boundReq.Contract)
	require.Equal(t, uint64(7), boundReq.UnsignedTxSize)

	operatorReq := NewGetOperatorFeeRequest(DefaultGasPriceOracleAddress, 8)
	require.Same(t, DefaultGasPriceOracleAddress, operatorReq.Contract)
	require.Equal(t, uint64(8), operatorReq.Gas)

	require.Same(t, DefaultGasPriceOracleAddress, NewIsFjordRequest(DefaultGasPriceOracleAddress).Contract)
	require.Same(t, DefaultGasPriceOracleAddress, NewIsIsthmusRequest(DefaultGasPriceOracleAddress).Contract)
	require.Same(t, DefaultGasPriceOracleAddress, NewIsJovianRequest(DefaultGasPriceOracleAddress).Contract)

	quoteReq := NewQuoteTxRequest(DefaultGasPriceOracleAddress, txn, 20_000)
	require.Same(t, DefaultGasPriceOracleAddress, quoteReq.Contract)
	require.Same(t, txn, quoteReq.Tx)
	require.Equal(t, uint64(20_000), quoteReq.GasEstimate)

	sendMaxReq := NewSendMaxValueRequest(DefaultGasPriceOracleAddress, txn, balance, 25)
	require.Same(t, DefaultGasPriceOracleAddress, sendMaxReq.Contract)
	require.Same(t, txn, sendMaxReq.Tx)
	require.Same(t, balance, sendMaxReq.Balance)
	require.Equal(t, uint64(25), sendMaxReq.L1BufferPct)

	receiptReq := NewReceiptFeeRequest(DefaultGasPriceOracleAddress, receipt)
	require.Same(t, DefaultGasPriceOracleAddress, receiptReq.Contract)
	require.Same(t, receipt, receiptReq.Receipt)

	quote := NewTxFeeQuote("0x10", l1Fee, limit, estimate)
	require.Equal(t, "0x10", quote.Block)
	require.Same(t, l1Fee, quote.L1Fee)
	require.Same(t, limit, quote.OperatorFeeLimit)
	require.Same(t, estimate, quote.OperatorFeeEstimate)

	fee := NewReceiptFee(big.NewInt(10), big.NewInt(20), big.NewInt(30))
	require.Equal(t, "10", fee.Execution.String())
	require.Equal(t, "20", fee.L1.String())
	require.Equal(t, "30", fee.Operator.String())
	require.Equal(t, "60", fee.Total.String())
}

func TestRequestsValidate(t *testing.T) {
	txn := &core.DynamicFeeTx{GasLimit: 21_000, Value: big.NewInt(5)}
	for _, tc := range []struct {
		name    string
		req     interface{ Validate() error }
		wantErr string
	}{
		{"getL1Fee ok", NewGetL1FeeRequest(DefaultGasPriceOracleAddress, []byte{0x02}), ""},
		{"getL1Fee nil", (*GetL1FeeRequest)(nil), "request is nil"},
		{"getL1Fee no contract", NewGetL1FeeRequest(nil, []byte{0x02}), "contract is nil"},
		{"getL1Fee empty tx", NewGetL1FeeRequest(DefaultGasPriceOracleAddress, nil), "unsigned tx is empty"},
		{"getL1Fee zero-length tx", NewGetL1FeeRequest(DefaultGasPriceOracleAddress, []byte{}), "unsigned tx is empty"},
		{"upperBound ok", NewGetL1FeeUpperBoundRequest(DefaultGasPriceOracleAddress, 1), ""},
		{"upperBound nil", (*GetL1FeeUpperBoundRequest)(nil), "request is nil"},
		{"upperBound no contract", NewGetL1FeeUpperBoundRequest(nil, 1), "contract is nil"},
		{"upperBound zero size", NewGetL1FeeUpperBoundRequest(DefaultGasPriceOracleAddress, 0), "unsigned tx size is 0"},
		{"operatorFee ok", NewGetOperatorFeeRequest(DefaultGasPriceOracleAddress, 0), ""},
		{"operatorFee nil", (*GetOperatorFeeRequest)(nil), "request is nil"},
		{"operatorFee no contract", NewGetOperatorFeeRequest(nil, 1), "contract is nil"},
		{"isFjord ok", NewIsFjordRequest(DefaultGasPriceOracleAddress), ""},
		{"isFjord nil", (*IsFjordRequest)(nil), "request is nil"},
		{"isFjord no contract", NewIsFjordRequest(nil), "contract is nil"},
		{"isIsthmus ok", NewIsIsthmusRequest(DefaultGasPriceOracleAddress), ""},
		{"isIsthmus nil", (*IsIsthmusRequest)(nil), "request is nil"},
		{"isIsthmus no contract", NewIsIsthmusRequest(nil), "contract is nil"},
		{"isJovian ok", NewIsJovianRequest(DefaultGasPriceOracleAddress), ""},
		{"isJovian nil", (*IsJovianRequest)(nil), "request is nil"},
		{"isJovian no contract", NewIsJovianRequest(nil), "contract is nil"},
		{"quoteTx ok", NewQuoteTxRequest(DefaultGasPriceOracleAddress, txn, 0), ""},
		{"quoteTx nil", (*QuoteTxRequest)(nil), "request is nil"},
		{"quoteTx no contract", NewQuoteTxRequest(nil, txn, 0), "contract is nil"},
		{"quoteTx no tx", NewQuoteTxRequest(DefaultGasPriceOracleAddress, nil, 0), "tx is nil"},
		{"sendMax ok", NewSendMaxValueRequest(DefaultGasPriceOracleAddress, txn, big.NewInt(5), 0), ""},
		{"sendMax nil", (*SendMaxValueRequest)(nil), "request is nil"},
		{"sendMax no contract", NewSendMaxValueRequest(nil, txn, big.NewInt(5), 0), "contract is nil"},
		{"sendMax no tx", NewSendMaxValueRequest(DefaultGasPriceOracleAddress, nil, big.NewInt(5), 0), "tx is nil"},
		{"sendMax nil balance", NewSendMaxValueRequest(DefaultGasPriceOracleAddress, txn, nil, 0), "balance is nil or negative"},
		{"sendMax negative balance", NewSendMaxValueRequest(DefaultGasPriceOracleAddress, txn, big.NewInt(-1), 0), "balance is nil or negative"},
		{"sendMax value below balance", NewSendMaxValueRequest(DefaultGasPriceOracleAddress, txn, big.NewInt(6), 0), "tx value 5 is not the balance 6"},
		{"sendMax value above balance", NewSendMaxValueRequest(DefaultGasPriceOracleAddress, txn, big.NewInt(4), 0), "tx value 5 is not the balance 4"},
		{"receiptFee ok", NewReceiptFeeRequest(DefaultGasPriceOracleAddress, &tx.Receipt{}), ""},
		{"receiptFee nil", (*ReceiptFeeRequest)(nil), "request is nil"},
		{"receiptFee no contract", NewReceiptFeeRequest(nil, &tx.Receipt{}), "contract is nil"},
		{"receiptFee no receipt", NewReceiptFeeRequest(DefaultGasPriceOracleAddress, nil), "receipt is nil"},
	} {
		err := tc.req.Validate()
		if tc.wantErr == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.ErrorContains(t, err, tc.wantErr, tc.name)
	}
}

func TestBalanceBudget(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	for _, tc := range []struct {
		name      string
		txn       core.Transaction
		l1Fee     int64
		operator  int64
		bufferPct uint64
		want      string
	}{
		{"dynamic fee no buffer", &core.DynamicFeeTx{GasLimit: 21_000, GasFeeCap: big.NewInt(10), To: to, Value: big.NewInt(1_000)}, 500, 0, 0, "211500"},
		{"dynamic fee 20% buffer", &core.DynamicFeeTx{GasLimit: 21_000, GasFeeCap: big.NewInt(10), To: to, Value: big.NewInt(1_000)}, 500, 0, 20, "211600"},
		{"buffer floors", &core.DynamicFeeTx{GasLimit: 1, GasFeeCap: big.NewInt(1)}, 3, 0, 50, "5"},
		{"operator fee added", &core.DynamicFeeTx{GasLimit: 100, GasFeeCap: big.NewInt(2)}, 0, 7, 100, "207"},
		{"legacy uses gas price", &core.LegacyTx{GasLimit: 21_000, GasPrice: big.NewInt(3), To: to, Value: big.NewInt(2)}, 10, 1, 100, "63023"},
		{"set code tx", &core.SetCodeTx{GasLimit: 50_000, GasFeeCap: big.NewInt(4), To: to}, 1_000, 0, 10, "201100"},
		{"nil value and price", &core.DynamicFeeTx{GasLimit: 21_000}, 9, 0, 0, "9"},
	} {
		quote := NewTxFeeQuote("0x1", big.NewInt(tc.l1Fee), big.NewInt(tc.operator), nil)
		got, err := quote.BalanceBudget(tc.txn, tc.bufferPct)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, got.String(), tc.name)
		require.Equal(t, big.NewInt(tc.l1Fee), quote.L1Fee, tc.name)
		require.Equal(t, big.NewInt(tc.operator), quote.OperatorFeeLimit, tc.name)
	}
}

func TestBalanceBudgetDoesNotAliasTx(t *testing.T) {
	txn := &core.DynamicFeeTx{GasLimit: 1, GasFeeCap: big.NewInt(1), Value: big.NewInt(5)}
	got, err := NewTxFeeQuote("0x1", big.NewInt(0), big.NewInt(0), nil).BalanceBudget(txn, 0)
	require.NoError(t, err)
	got.SetInt64(0)
	require.Equal(t, "5", txn.Value.String())
}

func TestBalanceBudgetRejectsIncompleteQuote(t *testing.T) {
	txn := &core.DynamicFeeTx{GasLimit: 1}
	for _, quote := range []*TxFeeQuote{
		nil,
		NewTxFeeQuote("0x1", nil, big.NewInt(0), nil),
		NewTxFeeQuote("0x1", big.NewInt(0), nil, nil),
	} {
		got, err := quote.BalanceBudget(txn, 0)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.ErrorContains(t, err, "quote is incomplete")
		require.Nil(t, got)
	}

	got, err := NewTxFeeQuote("0x1", big.NewInt(0), big.NewInt(0), nil).BalanceBudget(nil, 0)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "tx is nil")
	require.Nil(t, got)
}
