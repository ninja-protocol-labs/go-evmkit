package erc7821

import (
	"context"
	"encoding/json/v2"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSupportsExecutionModeSendsCall(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	calldata, err := EncodeSupportsExecutionMode(ModeBatchWithOpData())
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		result string
		want   bool
	}{
		{"supported", "0x0000000000000000000000000000000000000000000000000000000000000001", true},
		{"unsupported", "0x0000000000000000000000000000000000000000000000000000000000000000", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, contract.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
				require.Equal(t, "0x10", params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			ok, err := NewERC7821Reader(c).SupportsExecutionMode(t.Context(), bind.NewCallOptions().WithBlock("0x10"), NewSupportsExecutionModeRequest(contract, ModeBatchWithOpData()))
			require.NoError(t, err)
			require.Equal(t, tc.want, ok)
		})
	}
}

func TestSupportsExecutionModeRejectsInvalidRequest(t *testing.T) {
	ok, err := NewERC7821Reader(mocks.NewClient(t)).SupportsExecutionMode(t.Context(), nil, NewSupportsExecutionModeRequest(nil, ModeBatch()))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc7821: supportsExecutionMode: invalid request: contract is nil")
	require.False(t, ok)
}

func TestSupportsExecutionModeRejectsMalformedResult(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x01"
		return nil
	}).Once()

	ok, err := NewERC7821Reader(c).SupportsExecutionMode(t.Context(), nil, NewSupportsExecutionModeRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), ModeBatch()))
	require.ErrorContains(t, err, "erc7821: supportsExecutionMode: erc7821: decodeSupportsExecutionMode: ")
	require.False(t, ok)
}

func TestCallExecuteSendsCalldataFromExecutor(t *testing.T) {
	executor := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	executionData, err := EncodeExecutionData([]Call{{Data: []byte{0x01}}})
	require.NoError(t, err)
	calldata, err := EncodeExecute(ModeBatch(), executionData)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, executor.String(), call.To)
		require.Equal(t, executor.String(), call.From)
		require.Equal(t, "0x5", call.Value)
		require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	require.NoError(t, NewERC7821Reader(c).CallExecute(t.Context(), bind.NewCallOptions().WithFrom(executor).WithValue(big.NewInt(5)), NewExecuteRequest(executor, ModeBatch(), executionData)))
}

func TestCallExecuteMapsUnsupportedMode(t *testing.T) {
	raw, err := json.Marshal("0x7f181275")
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Once()

	err = NewERC7821Reader(c).CallExecute(t.Context(), nil, NewExecuteRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Mode{0x02}, []byte{0x01}))
	require.ErrorIs(t, err, ErrUnsupportedExecutionMode)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, 3, rpcErr.Code)
}

func TestCallExecuteKeepsInnerRevert(t *testing.T) {
	raw, err := json.Marshal("0xe450d38c0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000ff")
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}).Once()

	err = NewERC7821Reader(c).CallExecute(t.Context(), nil, NewExecuteRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), ModeBatch(), []byte{0x01}))
	require.NotErrorIs(t, err, ErrUnsupportedExecutionMode)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, raw, []byte(rpcErr.Data))
}

func TestCallExecuteRejectsInvalidRequest(t *testing.T) {
	err := NewERC7821Reader(mocks.NewClient(t)).CallExecute(t.Context(), nil, NewExecuteRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), ModeBatch(), nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc7821: callExecute: invalid request: executionData is empty")
}

func TestExecuteRejectsInvalidRequest(t *testing.T) {
	signed, err := NewERC7821Writer(mocks.NewClient(t)).Execute(t.Context(), nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc7821: execute: invalid request: request is nil")
	require.Nil(t, signed)
}

func TestExecuteRejectsMissingOptions(t *testing.T) {
	signed, err := NewERC7821Writer(mocks.NewClient(t)).Execute(t.Context(), nil, NewExecuteRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), ModeBatch(), []byte{0x01}))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)
	require.Nil(t, signed)
}

func TestExecuteBuildsSelfCallTransaction(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	executor := core.PubkeyToAddress(key.PublicKey())
	executionData, err := EncodeExecutionData([]Call{{Data: []byte{0x01}}})
	require.NoError(t, err)
	calldata, err := EncodeExecute(ModeBatch(), executionData)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(84532)).
		WithNonce(7).
		WithGasLimit(100_000).
		WithGasFeeCap(big.NewInt(30_000_000_000)).
		WithGasTipCap(big.NewInt(1_000_000_000))

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()

	signed, err := NewERC7821Writer(c).Execute(t.Context(), bind.NewTransactOptions(key, tmpl).WithValue(big.NewInt(9)), NewExecuteRequest(executor, ModeBatch(), executionData))
	require.NoError(t, err)
	hash, err := signed.Hash()
	require.NoError(t, err)
	require.True(t, hash.Equal(core.Keccak256(raw)))
	require.Equal(t, uint64(7), signed.AddressNonce())

	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(executor))
	require.Equal(t, int64(9), dyn.Value.Int64())
	require.Equal(t, calldata, dyn.Data)
	from, err := decoded.Sender()
	require.NoError(t, err)
	require.True(t, from.Equal(executor))
}
