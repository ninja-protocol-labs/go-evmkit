package gaspriceoracle

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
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

func TestGetL1FeeSendsCallAndDecodes(t *testing.T) {
	unsigned := []byte{0x02, 0xc0, 0x01}
	calldata, err := EncodeGetL1Fee(unsigned)
	require.NoError(t, err)
	result, err := abi.Pack(getL1FeeFn.Outputs(), big.NewInt(54_072_275_985))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, DefaultGasPriceOracleAddress().String(), call.To)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		require.Equal(t, "0x10", params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).GetL1Fee(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewGetL1FeeRequest(DefaultGasPriceOracleAddress(), unsigned))
	require.NoError(t, err)
	require.Equal(t, "54072275985", got.String())
}

func TestGetL1FeeUpperBoundSendsCallAndDecodes(t *testing.T) {
	result, err := abi.Pack(getL1FeeUpperBoundFn.Outputs(), big.NewInt(105_882_654_595))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, DefaultGasPriceOracleAddress().String(), call.To)
		require.Equal(t, "0xf1c7a58b00000000000000000000000000000000000000000000000000000000000000c8", call.Data)
		require.Equal(t, rpc.BlockTagLatest, params[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).GetL1FeeUpperBound(t.Context(), nil, NewGetL1FeeUpperBoundRequest(DefaultGasPriceOracleAddress(), 200))
	require.NoError(t, err)
	require.Equal(t, "105882654595", got.String())
}

func TestGetOperatorFeeSendsCallAndDecodes(t *testing.T) {
	result, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(1_234))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, "0x275aedd200000000000000000000000000000000000000000000000000000000000186a0", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).GetOperatorFee(t.Context(), nil, NewGetOperatorFeeRequest(DefaultGasPriceOracleAddress(), 100_000))
	require.NoError(t, err)
	require.Equal(t, "1234", got.String())
}

func TestForkFlagsSendCallAndDecode(t *testing.T) {
	trueWord := make([]byte, 32)
	trueWord[31] = 1

	for _, tc := range []struct {
		name     string
		selector string
		call     func(g *GasPriceOracle) (bool, error)
	}{
		{"isFjord", "0x960e3a23", func(g *GasPriceOracle) (bool, error) {
			return g.IsFjord(t.Context(), nil, NewIsFjordRequest(DefaultGasPriceOracleAddress()))
		}},
		{"isIsthmus", "0xb54501bc", func(g *GasPriceOracle) (bool, error) {
			return g.IsIsthmus(t.Context(), nil, NewIsIsthmusRequest(DefaultGasPriceOracleAddress()))
		}},
		{"isJovian", "0x105d0b81", func(g *GasPriceOracle) (bool, error) {
			return g.IsJovian(t.Context(), nil, NewIsJovianRequest(DefaultGasPriceOracleAddress()))
		}},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, tc.selector, call.Data, tc.name)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(trueWord)
			return nil
		}).Once()

		got, err := tc.call(New(c))
		require.NoError(t, err, tc.name)
		require.True(t, got, tc.name)
	}
}

func TestCallsRejectInvalidRequestsWithoutRPC(t *testing.T) {
	g := NewGasPriceOracleReader(mocks.NewClient(t))

	_, err := g.GetL1Fee(t.Context(), nil, NewGetL1FeeRequest(DefaultGasPriceOracleAddress(), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "gaspriceoracle: getL1Fee: ")
	_, err = g.GetL1FeeUpperBound(t.Context(), nil, NewGetL1FeeUpperBoundRequest(nil, 1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "gaspriceoracle: getL1FeeUpperBound: ")
	_, err = g.GetOperatorFee(t.Context(), nil, NewGetOperatorFeeRequest(nil, 1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "gaspriceoracle: getOperatorFee: ")
	_, err = g.IsFjord(t.Context(), nil, NewIsFjordRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = g.IsIsthmus(t.Context(), nil, NewIsIsthmusRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = g.IsJovian(t.Context(), nil, NewIsJovianRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = g.QuoteTx(t.Context(), nil, NewQuoteTxRequest(DefaultGasPriceOracleAddress(), nil, 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "gaspriceoracle: quoteTx: ")
	_, err = g.SendMaxValue(t.Context(), nil, NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), &core.DynamicFeeTx{Value: big.NewInt(1)}, big.NewInt(2), 0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "gaspriceoracle: sendMaxValue: ")
	_, err = g.ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "gaspriceoracle: receiptFee: ")
}

func TestCallsPropagateRPCErrors(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted: GasPriceOracle: getL1FeeUpperBound only supports Fjord"})).Once()

	got, err := NewGasPriceOracleReader(c).GetL1FeeUpperBound(t.Context(), nil, NewGetL1FeeUpperBoundRequest(DefaultGasPriceOracleAddress(), 200))
	require.ErrorContains(t, err, "gaspriceoracle: getL1FeeUpperBound: rpc: eth_call: ")
	var rpcErr *rpc.ResponseError
	require.True(t, errors.As(err, &rpcErr))
	require.Nil(t, got)
}

func TestQuoteTxPinsLatestBlockAndPricesSigningPayload(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	txn := &core.DynamicFeeTx{ChainID: big.NewInt(84532), Nonce: 3, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(10), GasLimit: 30_000, To: to, Value: big.NewInt(7), Data: []byte{0xde, 0xad}}
	unsigned, err := txn.SigningPayload()
	require.NoError(t, err)
	l1Word, err := abi.Pack(getL1FeeFn.Outputs(), big.NewInt(1_690_000_000_000))
	require.NoError(t, err)
	limitWord, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(300))
	require.NoError(t, err)
	estimateWord, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(210))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHBlockNumber, e.Method)
		*e.Result.(*string) = "0x3fced32"
		return nil
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 3, elems.Len())
		for i := range 3 {
			require.Equal(t, rpc.MethodETHCall, elems.GetMethod(i))
			params := elems.GetParams(i).([]any)
			require.Len(t, params, 2)
			require.Equal(t, "0x3fced32", params[1])
			require.Equal(t, DefaultGasPriceOracleAddress().String(), params[0].(*rpc.CallArgs).To)
		}
		l1Calldata, err := encoding.Hex.Decode(elems.GetParams(0).([]any)[0].(*rpc.CallArgs).Data)
		require.NoError(t, err)
		vals, err := getL1FeeFn.DecodeCall(l1Calldata)
		require.NoError(t, err)
		require.Equal(t, unsigned, vals[0])
		limitCalldata, err := EncodeGetOperatorFee(30_000)
		require.NoError(t, err)
		require.Equal(t, encoding.Hex.EncodePrefixed(limitCalldata), elems.GetParams(1).([]any)[0].(*rpc.CallArgs).Data)
		estimateCalldata, err := EncodeGetOperatorFee(21_000)
		require.NoError(t, err)
		require.Equal(t, encoding.Hex.EncodePrefixed(estimateCalldata), elems.GetParams(2).([]any)[0].(*rpc.CallArgs).Data)

		*elems.GetResult(0).(*string) = encoding.Hex.EncodePrefixed(l1Word)
		*elems.GetResult(1).(*string) = encoding.Hex.EncodePrefixed(limitWord)
		*elems.GetResult(2).(*string) = encoding.Hex.EncodePrefixed(estimateWord)
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).QuoteTx(t.Context(), nil, NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 21_000))
	require.NoError(t, err)
	require.Equal(t, "0x3fced32", got.Block)
	require.Equal(t, "1690000000000", got.L1Fee.String())
	require.Equal(t, "300", got.OperatorFeeLimit.String())
	require.Equal(t, "210", got.OperatorFeeEstimate.String())
}

func TestQuoteTxUsesGivenBlockAndSkipsEstimate(t *testing.T) {
	txn := &core.LegacyTx{ChainID: big.NewInt(10), GasPrice: big.NewInt(1), GasLimit: 21_000, To: types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")}
	word := make([]byte, 32)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 2, elems.Len())
		for i := range 2 {
			require.Equal(t, "0x99", elems.GetParams(i).([]any)[1])
			*elems.GetResult(i).(*string) = encoding.Hex.EncodePrefixed(word)
		}
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock("0x99"), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.NoError(t, err)
	require.Equal(t, "0x99", got.Block)
	require.Zero(t, got.L1Fee.Sign())
	require.Zero(t, got.OperatorFeeLimit.Sign())
	require.Nil(t, got.OperatorFeeEstimate)
}

func TestQuoteTxResolvesBlockTagsToOneNumber(t *testing.T) {
	txn := &core.DynamicFeeTx{GasFeeCap: big.NewInt(1), GasLimit: 21_000}
	word := make([]byte, 32)

	hash := "0x000000000000000000000000000000000000000000000000000000000000007b"
	for _, tc := range []struct {
		tag, pinned string
	}{
		{rpc.BlockTagLatest, "0x77"},
		{rpc.BlockTagSafe, "0x77"},
		{rpc.BlockTagFinalized, "0x77"},
		{rpc.BlockTagEarliest, "0x0"},
		{hash, hash},
		{"0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6", "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"},
	} {
		c := mocks.NewClient(t)
		switch tc.tag {
		case rpc.BlockTagLatest:
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHBlockNumber, e.Method)
				*e.Result.(*string) = "0x77"
				return nil
			}).Once()
		case rpc.BlockTagSafe, rpc.BlockTagFinalized:
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHGetBlockByNumber, e.Method)
				require.Equal(t, []any{tc.tag, false}, e.Params)
				return json.Unmarshal([]byte(`{"number":"0x77","hash":"0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6","parentHash":"0x0000000000000000000000000000000000000000000000000000000000000000","timestamp":"0x1","gasLimit":"0x1c9c380","gasUsed":"0x0","transactions":[]}`), e.Result)
			}).Once()
		}
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			for i := range elems.Len() {
				require.Equal(t, tc.pinned, elems.GetParams(i).([]any)[1], tc.tag)
				*elems.GetResult(i).(*string) = encoding.Hex.EncodePrefixed(word)
			}
			return nil
		}).Once()

		got, err := NewGasPriceOracleReader(c).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock(tc.tag), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 1))
		require.NoError(t, err, tc.tag)
		require.Equal(t, tc.pinned, got.Block, tc.tag)
	}
}

func TestQuoteTxAndSendMaxRejectPending(t *testing.T) {
	txn := &core.DynamicFeeTx{GasFeeCap: big.NewInt(1), GasLimit: 21_000, Value: big.NewInt(1_000_000)}
	g := NewGasPriceOracleReader(mocks.NewClient(t))

	got, err := g.QuoteTx(t.Context(), bind.NewCallOptions().WithBlock(rpc.BlockTagPending), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "gaspriceoracle: quoteTx: ")
	require.Nil(t, got)

	value, err := g.SendMaxValue(t.Context(), bind.NewCallOptions().WithBlock(rpc.BlockTagPending), NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, big.NewInt(1_000_000), 0))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.ErrorContains(t, err, "gaspriceoracle: sendMaxValue: ")
	require.Nil(t, value)
}

func TestQuoteTxAndSendMaxRejectMissingOrMalformedBlock(t *testing.T) {
	txn := &core.DynamicFeeTx{GasFeeCap: big.NewInt(1), GasLimit: 21_000, Value: big.NewInt(1_000_000)}
	for _, tc := range []struct {
		number  string
		header  string
		sendMax string
	}{
		{"", `null`, "no safe block"},
		{"1b4", `{}`, "core: block: missing number"},
		{"0xzz", `{"number":5}`, "core: block: "},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			if e.Method == rpc.MethodETHBlockNumber {
				*e.Result.(*string) = tc.number
				return nil
			}
			return json.Unmarshal([]byte(tc.header), e.Result)
		}).Twice()

		_, err := NewGasPriceOracleReader(c).QuoteTx(t.Context(), nil, NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
		require.ErrorContains(t, err, "gaspriceoracle: quoteTx: ", tc.header)
		require.ErrorIs(t, err, rpc.ErrInvalidResponse, tc.number)
		_, err = NewGasPriceOracleReader(c).SendMaxValue(t.Context(), bind.NewCallOptions().WithBlock(rpc.BlockTagSafe), NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, big.NewInt(1_000_000), 0))
		require.ErrorContains(t, err, "gaspriceoracle: sendMaxValue: ", tc.header)
		require.ErrorContains(t, err, tc.sendMax, tc.header)
	}
}

func TestQuoteTxSetCodeKeepsAuthorizationSignatures(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	auth := core.Authorization{ChainID: big.NewInt(1301), Address: to, Nonce: 4}
	require.NoError(t, auth.Sign(key))
	txn := &core.SetCodeTx{ChainID: big.NewInt(1301), Nonce: 3, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), GasLimit: 60_000, To: to, AuthList: []core.Authorization{auth}}
	authList, err := core.EncodeAuthorizationList(txn.AuthList)
	require.NoError(t, err)
	word := make([]byte, 32)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		l1Calldata, err := encoding.Hex.Decode(elems.GetParams(0).([]any)[0].(*rpc.CallArgs).Data)
		require.NoError(t, err)
		vals, err := getL1FeeFn.DecodeCall(l1Calldata)
		require.NoError(t, err)
		priced := vals[0].([]byte)
		require.Equal(t, byte(core.SetCodeTxType), priced[0])
		require.Equal(t, authList, priced[len(priced)-len(authList):])
		for i := range elems.Len() {
			*elems.GetResult(i).(*string) = encoding.Hex.EncodePrefixed(word)
		}
		return nil
	}).Once()

	_, err = NewGasPriceOracleReader(c).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.NoError(t, err)
}

func TestQuoteTxRejectsUnencodableTx(t *testing.T) {
	txn := &core.DynamicFeeTx{GasTipCap: big.NewInt(2), GasFeeCap: big.NewInt(1)}
	got, err := NewGasPriceOracleReader(mocks.NewClient(t)).QuoteTx(t.Context(), nil, NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.ErrorIs(t, err, core.ErrTipAboveFeeCap)
	require.Nil(t, got)
}

func TestQuoteTxPropagatesErrors(t *testing.T) {
	txn := &core.DynamicFeeTx{GasFeeCap: big.NewInt(1), GasLimit: 21_000}

	blockErr := mocks.NewClient(t)
	blockErr.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: refused")).Once()
	_, err := NewGasPriceOracleReader(blockErr).QuoteTx(t.Context(), nil, NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.ErrorContains(t, err, "gaspriceoracle: quoteTx: ")
	require.ErrorContains(t, err, "dial tcp: refused")

	batchErr := mocks.NewClient(t)
	batchErr.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted"})).Once()
	_, err = NewGasPriceOracleReader(batchErr).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	var rpcErr *rpc.ResponseError
	require.True(t, errors.As(err, &rpcErr))

	badHex := mocks.NewClient(t)
	badHex.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(0).(*string) = "0xzz"
		*elems.GetResult(1).(*string) = "0x"
		return nil
	}).Once()
	_, err = NewGasPriceOracleReader(badHex).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.ErrorContains(t, err, "gaspriceoracle: quoteTx: l1Fee: ")

	shortWord := mocks.NewClient(t)
	shortWord.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(0).(*string) = encoding.Hex.EncodePrefixed(make([]byte, 32))
		*elems.GetResult(1).(*string) = "0x01"
		return nil
	}).Once()
	_, err = NewGasPriceOracleReader(shortWord).QuoteTx(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.ErrorContains(t, err, "gaspriceoracle: quoteTx: gaspriceoracle: decodeGetOperatorFee: ")
}

func TestSendMaxValueSubtractsEveryBudget(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	balance := big.NewInt(10_000_000)
	txn := &core.DynamicFeeTx{ChainID: big.NewInt(8453), GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(100), GasLimit: 21_000, To: to, Value: balance}
	unsigned, err := txn.SigningPayload()
	require.NoError(t, err)
	boundWord, err := abi.Pack(getL1FeeUpperBoundFn.Outputs(), big.NewInt(1_000_000))
	require.NoError(t, err)
	limitWord, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(5_000))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHBlockNumber, e.Method)
		*e.Result.(*string) = "0x20"
		return nil
	}).Once()
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		require.Equal(t, 2, elems.Len())
		boundCalldata, err := EncodeGetL1FeeUpperBound(uint64(len(unsigned)))
		require.NoError(t, err)
		require.Equal(t, encoding.Hex.EncodePrefixed(boundCalldata), elems.GetParams(0).([]any)[0].(*rpc.CallArgs).Data)
		limitCalldata, err := EncodeGetOperatorFee(21_000)
		require.NoError(t, err)
		require.Equal(t, encoding.Hex.EncodePrefixed(limitCalldata), elems.GetParams(1).([]any)[0].(*rpc.CallArgs).Data)
		for i := range 2 {
			require.Equal(t, "0x20", elems.GetParams(i).([]any)[1])
		}
		*elems.GetResult(0).(*string) = encoding.Hex.EncodePrefixed(boundWord)
		*elems.GetResult(1).(*string) = encoding.Hex.EncodePrefixed(limitWord)
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).SendMaxValue(t.Context(), nil, NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, balance, 25))
	require.NoError(t, err)
	require.Equal(t, "6645000", got.String())
	require.Equal(t, "10000000", balance.String())
}

func TestSendMaxValueRejectsInsufficientBalance(t *testing.T) {
	for _, tc := range []struct {
		name    string
		balance int64
	}{
		{"exactly the budget", 2_100_000 + 1_000_000 + 5_000},
		{"one wei short", 2_100_000 + 1_000_000 + 5_000 - 1},
		{"zero", 0},
	} {
		txn := &core.DynamicFeeTx{GasFeeCap: big.NewInt(100), GasLimit: 21_000, Value: big.NewInt(tc.balance)}
		boundWord, err := abi.Pack(getL1FeeUpperBoundFn.Outputs(), big.NewInt(1_000_000))
		require.NoError(t, err, tc.name)
		limitWord, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(5_000))
		require.NoError(t, err, tc.name)

		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			*elems.GetResult(0).(*string) = encoding.Hex.EncodePrefixed(boundWord)
			*elems.GetResult(1).(*string) = encoding.Hex.EncodePrefixed(limitWord)
			return nil
		}).Once()

		got, err := NewGasPriceOracleReader(c).SendMaxValue(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, big.NewInt(tc.balance), 0))
		require.ErrorIs(t, err, ErrInsufficientBalance, tc.name)
		require.Nil(t, got, tc.name)
	}
}

func TestSendMaxValuePropagatesErrors(t *testing.T) {
	txn := &core.DynamicFeeTx{GasFeeCap: big.NewInt(1), GasLimit: 21_000, Value: big.NewInt(1_000_000)}

	revert := mocks.NewClient(t)
	revert.EXPECT().Batch(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: 3, Message: "execution reverted: GasPriceOracle: getL1FeeUpperBound only supports Fjord"})).Once()
	_, err := NewGasPriceOracleReader(revert).SendMaxValue(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, big.NewInt(1_000_000), 0))
	var rpcErr *rpc.ResponseError
	require.True(t, errors.As(err, &rpcErr))
	require.ErrorContains(t, err, "gaspriceoracle: sendMaxValue: ")

	blockErr := mocks.NewClient(t)
	blockErr.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("dial tcp: refused")).Once()
	_, err = NewGasPriceOracleReader(blockErr).SendMaxValue(t.Context(), nil, NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, big.NewInt(1_000_000), 0))
	require.ErrorContains(t, err, "gaspriceoracle: sendMaxValue: ")
	require.ErrorContains(t, err, "dial tcp: refused")

	badHex := mocks.NewClient(t)
	badHex.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		*elems.GetResult(0).(*string) = encoding.Hex.EncodePrefixed(make([]byte, 32))
		*elems.GetResult(1).(*string) = "0xzz"
		return nil
	}).Once()
	_, err = NewGasPriceOracleReader(badHex).SendMaxValue(t.Context(), bind.NewCallOptions().WithBlock("0x1"), NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, big.NewInt(1_000_000), 0))
	require.ErrorContains(t, err, "gaspriceoracle: sendMaxValue: operatorFeeLimit: ")
}

func TestReceiptFeeWithoutOperatorFieldsMakesNoRPC(t *testing.T) {
	receiptJSON, err := json.Marshal(map[string]any{
		"transactionHash":     core.Keccak256([]byte("tx")).String(),
		"blockHash":           core.Keccak256([]byte("block")).String(),
		"blockNumber":         "0x3fced32",
		"status":              "0x0",
		"type":                "0x2",
		"gasUsed":             "0xb361",
		"effectiveGasPrice":   "0x5b8d80",
		"l1Fee":               "0x18a1c128e6b",
		"l1GasUsed":           "0x640",
		"l1BaseFeeScalar":     "0x44d",
		"l1BlobBaseFee":       "0x5f9035094",
		"l1BlobBaseFeeScalar": "0xa118b",
		"logs":                []any{},
	})
	require.NoError(t, err)
	receipt := new(core.Receipt)
	err = json.Unmarshal(receiptJSON, receipt)
	require.NoError(t, err)

	got, err := NewGasPriceOracleReader(mocks.NewClient(t)).ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), receipt))
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Mul(big.NewInt(0xb361), big.NewInt(0x5b8d80)).String(), got.Execution.String())
	require.Equal(t, "1692688092779", got.L1.String())
	require.Zero(t, got.Operator.Sign())
	require.Equal(t, new(big.Int).Add(got.Execution, got.L1).String(), got.Total.String())
}

func TestReceiptFeeReadsOperatorFeeAtReceiptBlock(t *testing.T) {
	blockHash := core.Keccak256([]byte("block"))
	for _, fields := range []map[string]any{
		{"operatorFeeScalar": "0x3e8", "operatorFeeConstant": "0x0"},
		{"operatorFeeScalar": "0x0", "operatorFeeConstant": "0x5"},
		{"operatorFeeConstant": "0x5"},
	} {
		raw := map[string]any{
			"transactionHash":   core.Keccak256([]byte("tx")).String(),
			"blockHash":         blockHash.String(),
			"blockNumber":       "0x10",
			"status":            "0x1",
			"gasUsed":           "0x5208",
			"effectiveGasPrice": "0x2",
			"l1Fee":             "0x64",
			"logs":              []any{},
		}
		for k, v := range fields {
			raw[k] = v
		}
		receiptJSON, err := json.Marshal(raw)
		require.NoError(t, err)
		receipt := new(core.Receipt)
		err = json.Unmarshal(receiptJSON, receipt)
		require.NoError(t, err)
		operatorWord, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(2_100_005))
		require.NoError(t, err)

		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHCall, e.Method)
			params := e.Params.([]any)
			require.Equal(t, blockHash.String(), params[1])
			call := params[0].(*rpc.CallArgs)
			require.Equal(t, DefaultGasPriceOracleAddress().String(), call.To)
			calldata, err := EncodeGetOperatorFee(21_000)
			require.NoError(t, err)
			require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(operatorWord)
			return nil
		}).Once()

		got, err := NewGasPriceOracleReader(c).ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), receipt))
		require.NoError(t, err, fields)
		require.Equal(t, "42000", got.Execution.String(), fields)
		require.Equal(t, "100", got.L1.String(), fields)
		require.Equal(t, "2100005", got.Operator.String(), fields)
		require.Equal(t, "2142105", got.Total.String(), fields)
	}
}

func TestReceiptFeeFallsBackToBlockNumberWithoutHash(t *testing.T) {
	receipt := &core.Receipt{TxHash: core.Keccak256([]byte("tx")), BlockNumber: 0x10, Status: true, GasUsed: 21_000, EffectiveGasPrice: big.NewInt(2), Raw: []byte(`{"l1Fee":"0x64","operatorFeeScalar":"0x3e8","operatorFeeConstant":"0x0"}`)}
	operatorWord, err := abi.Pack(getOperatorFeeFn.Outputs(), big.NewInt(21))
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		require.Equal(t, "0x10", e.Params.([]any)[1])
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(operatorWord)
		return nil
	}).Once()

	got, err := NewGasPriceOracleReader(c).ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), receipt))
	require.NoError(t, err)
	require.Equal(t, "21", got.Operator.String())
	require.Equal(t, "42121", got.Total.String())
}

func TestReceiptFeeRejectsUnusableReceipts(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mutate  func(raw map[string]any)
		wantIs  error
		wantErr string
	}{
		{"deposit", func(raw map[string]any) { raw["type"] = "0x7e"; raw["l1Fee"] = "0x0" }, ErrDepositTx, "gaspriceoracle: receiptFee: gaspriceoracle: deposit transactions pay no fees"},
		{"missing l1Fee", func(raw map[string]any) { delete(raw, "l1Fee") }, ErrMissingL1Fee, "gaspriceoracle: receiptFee: gaspriceoracle: receipt has no l1Fee"},
		{"null l1Fee", func(raw map[string]any) { raw["l1Fee"] = nil }, ErrMissingL1Fee, ""},
		{"non-string l1Fee", func(raw map[string]any) { raw["l1Fee"] = 100 }, nil, "gaspriceoracle: receiptFee: gaspriceoracle: decodeReceiptFields: "},
		{"bad l1Fee hex", func(raw map[string]any) { raw["l1Fee"] = "0xzz" }, nil, "gaspriceoracle: receiptFee: gaspriceoracle: decodeReceiptFields: l1Fee: "},
		{"missing effectiveGasPrice", func(raw map[string]any) { delete(raw, "effectiveGasPrice") }, bind.ErrInvalidRequest, "receipt has no effectiveGasPrice"},
	} {
		raw := map[string]any{
			"transactionHash":   core.Keccak256([]byte("tx")).String(),
			"blockHash":         core.Keccak256([]byte("block")).String(),
			"blockNumber":       "0x10",
			"status":            "0x1",
			"type":              "0x2",
			"gasUsed":           "0x5208",
			"effectiveGasPrice": "0x2",
			"l1Fee":             "0x64",
			"logs":              []any{},
		}
		tc.mutate(raw)
		receiptJSON, err := json.Marshal(raw)
		require.NoError(t, err)
		receipt := new(core.Receipt)
		err = json.Unmarshal(receiptJSON, receipt)
		require.NoError(t, err, tc.name)

		got, err := NewGasPriceOracleReader(mocks.NewClient(t)).ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), receipt))
		require.Nil(t, got, tc.name)
		if tc.wantIs != nil {
			require.ErrorIs(t, err, tc.wantIs, tc.name)
		}
		require.ErrorContains(t, err, tc.wantErr, tc.name)
	}
}

func TestReceiptFeePropagatesOperatorFeeError(t *testing.T) {
	receiptJSON, err := json.Marshal(map[string]any{
		"transactionHash":     core.Keccak256([]byte("tx")).String(),
		"blockHash":           core.Keccak256([]byte("block")).String(),
		"blockNumber":         "0x10",
		"status":              "0x1",
		"gasUsed":             "0x5208",
		"effectiveGasPrice":   "0x2",
		"l1Fee":               "0x64",
		"operatorFeeScalar":   "0x1",
		"operatorFeeConstant": "0x0",
		"logs":                []any{},
	})
	require.NoError(t, err)
	receipt := new(core.Receipt)
	err = json.Unmarshal(receiptJSON, receipt)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: %s: %w", rpc.MethodETHCall, &rpc.ResponseError{Code: -32000, Message: "missing trie node"})).Once()

	got, err := NewGasPriceOracleReader(c).ReceiptFee(t.Context(), NewReceiptFeeRequest(DefaultGasPriceOracleAddress(), receipt))
	require.ErrorContains(t, err, "gaspriceoracle: receiptFee: gaspriceoracle: getOperatorFee: rpc: eth_call: ")
	var rpcErr *rpc.ResponseError
	require.True(t, errors.As(err, &rpcErr))
	require.Nil(t, got)
}

func TestQuoteTxAndSendMaxValueKeepCanonicalHashOnEveryCall(t *testing.T) {
	hash := "0x00000000000000000000000000000000000000000000000000000000000000cc"
	txn := &core.DynamicFeeTx{ChainID: big.NewInt(8453), GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(100), GasLimit: 21_000, To: types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"), Value: big.NewInt(1)}
	word := make([]byte, 32)
	var sizes []int

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
		sizes = append(sizes, elems.Len())
		for i := range elems.Len() {
			require.Equal(t, rpc.NewCanonicalBlockRef(hash), elems.GetParams(i).([]any)[1])
			*elems.GetResult(i).(*string) = encoding.Hex.EncodePrefixed(word)
		}
		return nil
	}).Twice()

	opts := bind.NewCallOptions().WithBlock(hash).WithRequireCanonical()
	got, err := NewGasPriceOracleReader(c).QuoteTx(t.Context(), opts, NewQuoteTxRequest(DefaultGasPriceOracleAddress(), txn, 0))
	require.NoError(t, err)
	require.Equal(t, hash, got.Block)
	txn.Value = big.NewInt(10_000_000)
	_, err = NewGasPriceOracleReader(c).SendMaxValue(t.Context(), opts, NewSendMaxValueRequest(DefaultGasPriceOracleAddress(), txn, txn.Value, 25))
	require.NoError(t, err)
	require.Equal(t, []int{2, 2}, sizes)
}
