package gaspriceoracle

import (
	"context"
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzFeeWordsRoundTrip$' -fuzztime=10s ./protocols/optimism/gaspriceoracle
func FuzzFeeWordsRoundTrip(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x18, 0xa7, 0x19, 0x17, 0x83})
	f.Add(make([]byte, 32))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 32 {
			t.Skip()
		}
		want := new(big.Int).SetBytes(raw)
		for _, fn := range []*abi.Function{getL1FeeFn, getL1FeeUpperBoundFn, getOperatorFeeFn} {
			word, err := abi.Pack(fn.Outputs(), want)
			require.NoError(t, err)
			for _, decode := range []func([]byte) (*big.Int, error){DecodeGetL1Fee, DecodeGetL1FeeUpperBound, DecodeGetOperatorFee} {
				got, err := decode(word)
				require.NoError(t, err)
				require.Zero(t, want.Cmp(got))
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeCallsRoundTrip$' -fuzztime=10s ./protocols/optimism/gaspriceoracle
func FuzzEncodeCallsRoundTrip(f *testing.F) {
	f.Add([]byte{0x02, 0xc0}, uint64(200), uint64(21_000))
	f.Add(make([]byte, 1_000), ^uint64(0), uint64(0))
	f.Fuzz(func(t *testing.T, unsigned []byte, size, gas uint64) {
		l1Calldata, err := EncodeGetL1Fee(unsigned)
		require.NoError(t, err)
		vals, err := getL1FeeFn.DecodeCall(l1Calldata)
		require.NoError(t, err)
		require.Equal(t, append([]byte{}, unsigned...), vals[0])

		boundCalldata, err := EncodeGetL1FeeUpperBound(size)
		require.NoError(t, err)
		vals, err = getL1FeeUpperBoundFn.DecodeCall(boundCalldata)
		require.NoError(t, err)
		require.Equal(t, new(big.Int).SetUint64(size).String(), vals[0].(*big.Int).String())

		operatorCalldata, err := EncodeGetOperatorFee(gas)
		require.NoError(t, err)
		vals, err = getOperatorFeeFn.DecodeCall(operatorCalldata)
		require.NoError(t, err)
		require.Equal(t, new(big.Int).SetUint64(gas).String(), vals[0].(*big.Int).String())
	})
}

// go test -run '^$' -fuzz '^FuzzBalanceBudgetMatchesBigMath$' -fuzztime=10s ./protocols/optimism/gaspriceoracle
func FuzzBalanceBudgetMatchesBigMath(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, uint64(21_000), []byte{0x0a}, []byte{0x01, 0xf4}, []byte{}, uint64(20))
	f.Add(make([]byte, 32), ^uint64(0), make([]byte, 32), make([]byte, 32), make([]byte, 32), ^uint64(0))
	f.Add([]byte{}, uint64(0), []byte{}, []byte{}, []byte{}, uint64(0))
	f.Fuzz(func(t *testing.T, value []byte, gasLimit uint64, feeCap, l1Fee, operatorFee []byte, bufferPct uint64) {
		if len(value) > 32 || len(feeCap) > 32 || len(l1Fee) > 32 || len(operatorFee) > 32 {
			t.Skip()
		}
		quote := NewTxFeeQuote("0x1", new(big.Int).SetBytes(l1Fee), new(big.Int).SetBytes(operatorFee), nil)
		want := new(big.Int).SetBytes(value)
		want.Add(want, new(big.Int).Mul(new(big.Int).SetUint64(gasLimit), new(big.Int).SetBytes(feeCap)))
		l1 := new(big.Int).Mul(new(big.Int).SetBytes(l1Fee), new(big.Int).Add(new(big.Int).SetUint64(bufferPct), big.NewInt(100)))
		want.Add(want, l1.Div(l1, big.NewInt(100)))
		want.Add(want, new(big.Int).SetBytes(operatorFee))

		for _, txn := range []core.Transaction{
			&core.LegacyTx{GasLimit: gasLimit, GasPrice: new(big.Int).SetBytes(feeCap), Value: new(big.Int).SetBytes(value)},
			&core.DynamicFeeTx{GasLimit: gasLimit, GasFeeCap: new(big.Int).SetBytes(feeCap), Value: new(big.Int).SetBytes(value)},
			&core.SetCodeTx{GasLimit: gasLimit, GasFeeCap: new(big.Int).SetBytes(feeCap), Value: new(big.Int).SetBytes(value)},
		} {
			got, err := quote.BalanceBudget(txn, bufferPct)
			require.NoError(t, err, "%T", txn)
			require.Zero(t, want.Cmp(got), "%T: got %s want %s", txn, got, want)
			require.Zero(t, new(big.Int).SetBytes(l1Fee).Cmp(quote.L1Fee), "%T", txn)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzSendMaxValueLeavesExactlyTheBudget$' -fuzztime=10s ./protocols/optimism/gaspriceoracle
func FuzzSendMaxValueLeavesExactlyTheBudget(f *testing.F) {
	f.Add([]byte{0x98, 0x96, 0x80}, uint64(21_000), []byte{0x64}, []byte{0x0f, 0x42, 0x40}, []byte{0x13, 0x88}, uint64(25), []byte{})
	f.Add([]byte{0x01}, uint64(21_000), []byte{0x01}, []byte{}, []byte{}, uint64(0), []byte{0xde, 0xad})
	f.Add(make([]byte, 32), ^uint64(0), make([]byte, 16), make([]byte, 16), make([]byte, 8), ^uint64(0), make([]byte, 100))
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	f.Fuzz(func(t *testing.T, balanceBytes []byte, gasLimit uint64, feeCap, bound, operatorFee []byte, bufferPct uint64, data []byte) {
		if len(balanceBytes) > 32 || len(feeCap) > 32 || len(bound) > 32 || len(operatorFee) > 32 {
			t.Skip()
		}
		balance := new(big.Int).SetBytes(balanceBytes)
		txn := &core.DynamicFeeTx{ChainID: big.NewInt(10), GasFeeCap: new(big.Int).SetBytes(feeCap), GasLimit: gasLimit, To: to, Value: new(big.Int).Set(balance), Data: data}
		unsigned, err := txn.SigningPayload()
		require.NoError(t, err)
		boundWord, err := abi.Pack(getL1FeeUpperBoundFn.Outputs(), new(big.Int).SetBytes(bound))
		require.NoError(t, err)
		operatorWord, err := abi.Pack(getOperatorFeeFn.Outputs(), new(big.Int).SetBytes(operatorFee))
		require.NoError(t, err)

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			boundCalldata, err := EncodeGetL1FeeUpperBound(uint64(len(unsigned)))
			require.NoError(t, err)
			require.Equal(t, encoding.Hex.EncodePrefixed(boundCalldata), elems.GetParams(0).([]any)[0].(*rpc.CallArgs).Data)
			*elems.GetResult(0).(*string) = encoding.Hex.EncodePrefixed(boundWord)
			*elems.GetResult(1).(*string) = encoding.Hex.EncodePrefixed(operatorWord)
			return nil
		}).Once()

		got, err := NewGasPriceOracleReader(c).SendMaxValue(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, balance, bufferPct))

		l1 := new(big.Int).Mul(new(big.Int).SetBytes(bound), new(big.Int).Add(new(big.Int).SetUint64(bufferPct), big.NewInt(100)))
		l1.Div(l1, big.NewInt(100))
		budget := new(big.Int).Add(txn.MaxFee(), l1)
		budget.Add(budget, new(big.Int).SetBytes(operatorFee))
		if balance.Cmp(budget) <= 0 {
			require.ErrorIs(t, err, ErrInsufficientBalance)
			require.Nil(t, got)
			return
		}
		require.NoError(t, err)
		require.Positive(t, got.Sign())
		require.Zero(t, balance.Cmp(new(big.Int).Add(got, budget)))
		require.Zero(t, balance.Cmp(txn.Value))
	})
}

// go test -run '^$' -fuzz '^FuzzQuoteTxPricesSigningPayload$' -fuzztime=10s ./protocols/optimism/gaspriceoracle
func FuzzQuoteTxPricesSigningPayload(f *testing.F) {
	f.Add(uint64(0), uint64(21_000), []byte{0x01}, []byte{}, uint64(0), uint8(2))
	f.Add(^uint64(0), ^uint64(0), make([]byte, 32), make([]byte, 300), ^uint64(0), uint8(0))
	f.Add(uint64(7), uint64(60_000), []byte{0x02}, []byte{0xde, 0xad}, uint64(50_000), uint8(4))
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	if err != nil {
		f.Fatal(err)
	}
	auth := core.Authorization{ChainID: big.NewInt(10), Address: to, Nonce: 1}
	if err := auth.Sign(key); err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, nonce, gasLimit uint64, feeCap, data []byte, gasEstimate uint64, kind uint8) {
		if len(feeCap) > 32 {
			t.Skip()
		}
		var txn core.Transaction
		switch kind % 3 {
		case 0:
			txn = &core.LegacyTx{ChainID: big.NewInt(10), Nonce: nonce, GasPrice: new(big.Int).SetBytes(feeCap), GasLimit: gasLimit, To: to, Data: data}
		case 1:
			txn = &core.DynamicFeeTx{ChainID: big.NewInt(10), Nonce: nonce, GasFeeCap: new(big.Int).SetBytes(feeCap), GasLimit: gasLimit, To: to, Data: data}
		default:
			txn = &core.SetCodeTx{ChainID: big.NewInt(10), Nonce: nonce, GasFeeCap: new(big.Int).SetBytes(feeCap), GasLimit: gasLimit, To: to, Data: data, AuthList: []core.Authorization{auth}}
		}
		unsigned, err := txn.SigningPayload()
		require.NoError(t, err)
		word := make([]byte, 32)
		word[31] = 9
		wantElems := 2
		if gasEstimate > 0 {
			wantElems = 3
		}

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, wantElems, elems.Len())
			l1Calldata, err := encoding.Hex.Decode(elems.GetParams(0).([]any)[0].(*rpc.CallArgs).Data)
			require.NoError(t, err)
			vals, err := getL1FeeFn.DecodeCall(l1Calldata)
			require.NoError(t, err)
			require.Equal(t, unsigned, vals[0])
			limitCalldata, err := EncodeGetOperatorFee(gasLimit)
			require.NoError(t, err)
			require.Equal(t, encoding.Hex.EncodePrefixed(limitCalldata), elems.GetParams(1).([]any)[0].(*rpc.CallArgs).Data)
			if gasEstimate > 0 {
				estimateCalldata, err := EncodeGetOperatorFee(gasEstimate)
				require.NoError(t, err)
				require.Equal(t, encoding.Hex.EncodePrefixed(estimateCalldata), elems.GetParams(2).([]any)[0].(*rpc.CallArgs).Data)
			}
			for i := range elems.Len() {
				require.Equal(t, "0x1", elems.GetParams(i).([]any)[1])
				*elems.GetResult(i).(*string) = encoding.Hex.EncodePrefixed(word)
			}
			return nil
		}).Once()

		got, err := NewGasPriceOracleReader(c).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, gasEstimate))
		require.NoError(t, err)
		require.Equal(t, "9", got.L1Fee.String())
		require.Equal(t, "9", got.OperatorFeeLimit.String())
		if gasEstimate > 0 {
			require.Equal(t, "9", got.OperatorFeeEstimate.String())
		} else {
			require.Nil(t, got.OperatorFeeEstimate)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzReceiptFeeTotalsItsParts$' -fuzztime=10s ./protocols/optimism/gaspriceoracle
func FuzzReceiptFeeTotalsItsParts(f *testing.F) {
	f.Add(uint64(0xb361), []byte{0x5b, 0x8d, 0x80}, []byte{0x01, 0x8a, 0x1c, 0x12, 0x8e, 0x6b}, uint8(2))
	f.Add(^uint64(0), make([]byte, 32), make([]byte, 32), uint8(4))
	f.Add(uint64(0), []byte{}, []byte{}, uint8(0x7e))
	f.Fuzz(func(t *testing.T, gasUsed uint64, price, l1Fee []byte, txType uint8) {
		if len(price) > 32 || len(l1Fee) > 32 {
			t.Skip()
		}
		raw := map[string]any{
			"transactionHash":   core.Keccak256([]byte("tx")).String(),
			"blockHash":         core.Keccak256([]byte("block")).String(),
			"blockNumber":       "0x10",
			"status":            "0x1",
			"type":              encoding.Hex.EncodeUint64(uint64(txType)),
			"gasUsed":           encoding.Hex.EncodeUint64(gasUsed),
			"effectiveGasPrice": encoding.Hex.EncodePrefixed(append([]byte{0x00}, price...)),
			"l1Fee":             encoding.Hex.EncodePrefixed(append([]byte{0x00}, l1Fee...)),
			"logs":              []any{},
		}
		receiptJSON, err := json.Marshal(raw)
		require.NoError(t, err)
		receipt := new(core.Receipt)
		err = json.Unmarshal(receiptJSON, receipt)
		require.NoError(t, err)

		got, err := NewGasPriceOracleReader(mocks.NewClient(t)).ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), receipt))
		if txType == 0x7e {
			require.ErrorIs(t, err, ErrDepositTx)
			require.Nil(t, got)
			return
		}
		require.NoError(t, err)
		wantExecution := new(big.Int).Mul(new(big.Int).SetUint64(gasUsed), new(big.Int).SetBytes(price))
		require.Zero(t, wantExecution.Cmp(got.Execution))
		require.Zero(t, new(big.Int).SetBytes(l1Fee).Cmp(got.L1))
		require.Zero(t, got.Operator.Sign())
		require.Zero(t, new(big.Int).Add(wantExecution, new(big.Int).SetBytes(l1Fee)).Cmp(got.Total))
	})
}
