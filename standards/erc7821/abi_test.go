package erc7821

import (
	"encoding/json/v2"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	require.Equal(t, "0xe9ae5c53", executeFn.Selector().String())
	require.Equal(t, "0xd03c7914", supportsExecutionModeFn.Selector().String())
	require.Equal(t, "0x7f181275", errUnsupportedExecutionMode.Selector().String())
	require.Equal(t, "0x3995943b", errBatchOfBatchesDecodingError.Selector().String())
	require.Equal(t, "0x3c10b94e", errFnSelectorNotRecognized.Selector().String())
}

func TestModes(t *testing.T) {
	require.Equal(t, "0x0100000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(modeBatch[:]))
	require.Equal(t, "0x0100000000007821000100000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(modeBatchWithOpData[:]))
	require.Equal(t, "0x0100000000007821000200000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(modeBatchOfBatches[:]))
}

func TestEncodeExecutionData(t *testing.T) {
	to := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	data, err := EncodeExecutionData([]Call{*NewCall(to, big.NewInt(5), []byte{0xab, 0xcd})})
	require.NoError(t, err)

	want, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Uint256, abi.Bytes))), [][]any{{to, big.NewInt(5), []byte{0xab, 0xcd}}})
	require.NoError(t, err)
	require.Equal(t, want, data)
}

func TestEncodeExecutionDataDefaultsSelfCall(t *testing.T) {
	data, err := EncodeExecutionData([]Call{{}})
	require.NoError(t, err)

	calls, err := DecodeExecutionData(data)
	require.NoError(t, err)
	require.Len(t, calls, 1)
	require.True(t, calls[0].To.IsZero())
	require.Zero(t, calls[0].Value.Sign())
	require.Empty(t, calls[0].Data)
}

func TestEncodeExecutionDataRoundTrip(t *testing.T) {
	calls := []Call{
		{To: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Value: big.NewInt(0), Data: []byte{0x09, 0x5e, 0xa7, 0xb3}},
		{To: types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), Value: big.NewInt(1_000_000), Data: []byte{}},
	}

	data, err := EncodeExecutionData(calls)
	require.NoError(t, err)
	got, err := DecodeExecutionData(data)
	require.NoError(t, err)
	require.Len(t, got, 2)
	for i := range calls {
		require.True(t, calls[i].To.Equal(got[i].To))
		require.Zero(t, calls[i].Value.Cmp(got[i].Value))
		require.Equal(t, calls[i].Data, got[i].Data)
	}
}

func TestEncodeExecutionDataEmptyBatch(t *testing.T) {
	data, err := EncodeExecutionData(nil)
	require.NoError(t, err)

	calls, err := DecodeExecutionData(data)
	require.NoError(t, err)
	require.Empty(t, calls)
}

func TestEncodeExecutionDataRejectsInvalidCall(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *big.Int
		want  string
	}{
		{"negative value", big.NewInt(-1), "erc7821: encodeExecutionData: calls[1]: invalid request: value must be a uint256"},
		{"value over uint256", new(big.Int).Lsh(big.NewInt(1), 256), "erc7821: encodeExecutionData: calls[1]: invalid request: value must be a uint256"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := EncodeExecutionData([]Call{{}, {Value: tc.value}})
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
			require.Nil(t, data)
		})
	}
}

func TestEncodeExecutionDataWithOpDataRoundTrip(t *testing.T) {
	calls := []Call{{To: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Value: big.NewInt(3), Data: []byte{0x01}}}

	for _, opData := range [][]byte{nil, {}, {0xde, 0xad, 0xbe, 0xef}} {
		data, err := EncodeExecutionDataWithOpData(calls, opData)
		require.NoError(t, err)

		got, gotOpData, err := DecodeExecutionDataWithOpData(data)
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.True(t, calls[0].To.Equal(got[0].To))
		require.Equal(t, len(opData), len(gotOpData))
		if len(opData) > 0 {
			require.Equal(t, opData, gotOpData)
		}
	}
}

func TestEncodeBatchOfBatchesRoundTrip(t *testing.T) {
	first, err := EncodeExecutionData([]Call{{Data: []byte{0x01}}})
	require.NoError(t, err)
	second, err := EncodeExecutionDataWithOpData([]Call{{Data: []byte{0x02}}}, []byte{0xaa})
	require.NoError(t, err)

	data, err := EncodeBatchOfBatches([][]byte{first, second})
	require.NoError(t, err)

	got, err := DecodeBatchOfBatches(data)
	require.NoError(t, err)
	require.Equal(t, [][]byte{first, second}, got)
}

func TestEncodeBatchOfBatchesRejectsEmpty(t *testing.T) {
	data, err := EncodeBatchOfBatches(nil)
	require.EqualError(t, err, "erc7821: encodeBatchOfBatches: batches is empty")
	require.Nil(t, data)

	data, err = EncodeBatchOfBatches([][]byte{{0x01}, {}})
	require.EqualError(t, err, "erc7821: encodeBatchOfBatches: batch 1 is empty")
	require.Nil(t, data)
}

func TestEncodeDecodeExecute(t *testing.T) {
	executionData, err := EncodeExecutionData([]Call{{Data: []byte{0x01}}})
	require.NoError(t, err)

	calldata, err := EncodeExecute(ModeBatch(), executionData)
	require.NoError(t, err)
	require.Equal(t, []byte{0xe9, 0xae, 0x5c, 0x53}, calldata[:4])

	mode, gotData, err := DecodeExecute(calldata)
	require.NoError(t, err)
	require.Equal(t, ModeBatch(), mode)
	require.Equal(t, executionData, gotData)
}

func TestDecodeExecuteRejectsGarbage(t *testing.T) {
	for _, data := range [][]byte{nil, {0xe9, 0xae, 0x5c, 0x53}, {0x00, 0x00, 0x00, 0x00, 0x01}} {
		_, _, err := DecodeExecute(data)
		require.ErrorContains(t, err, "erc7821: decodeExecute: ")
	}
}

func TestDecodeExecutionDataRejectsGarbage(t *testing.T) {
	for _, data := range [][]byte{nil, {0x01}, make([]byte, 31)} {
		_, err := DecodeExecutionData(data)
		require.ErrorContains(t, err, "erc7821: decodeExecutionData: ")
		_, _, err = DecodeExecutionDataWithOpData(data)
		require.ErrorContains(t, err, "erc7821: decodeExecutionDataWithOpData: ")
		_, err = DecodeBatchOfBatches(data)
		require.ErrorContains(t, err, "erc7821: decodeBatchOfBatches: ")
	}
}

func TestEncodeDecodeSupportsExecutionMode(t *testing.T) {
	calldata, err := EncodeSupportsExecutionMode(ModeBatchOfBatches())
	require.NoError(t, err)
	require.Equal(t, "0xd03c79140100000000007821000200000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(calldata))

	ok, err := DecodeSupportsExecutionMode(append(make([]byte, 31), 0x01))
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = DecodeSupportsExecutionMode(make([]byte, 32))
	require.NoError(t, err)
	require.False(t, ok)

	_, err = DecodeSupportsExecutionMode([]byte{0x01})
	require.ErrorContains(t, err, "erc7821: decodeSupportsExecutionMode: ")
}

func TestMapRevertError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   string
		target error
	}{
		{"unsupported execution mode", "0x7f181275", ErrUnsupportedExecutionMode},
		{"batch of batches decoding", "0x3995943b", ErrBatchOfBatchesDecoding},
		{"function selector not recognized", "0x3c10b94e", ErrFnSelectorNotRecognized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.data)
			require.NoError(t, err)
			original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}

			mapped := MapRevertError(original)
			require.ErrorIs(t, mapped, tc.target)
			rpcErr, ok := errors.AsType[*rpc.ResponseError](mapped)
			require.True(t, ok)
			require.Same(t, original, rpcErr)
		})
	}
}

func TestMapRevertErrorPassesInnerRevertsThrough(t *testing.T) {
	insufficientBalance, err := json.Marshal("0xe450d38c0000000000000000000000001111111111111111111111111111111111111111000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000ff")
	require.NoError(t, err)
	emptyRevert, err := json.Marshal("0x")
	require.NoError(t, err)

	for _, original := range []error{
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: insufficientBalance},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: emptyRevert},
		&rpc.ResponseError{Code: 3, Message: "execution reverted"},
		&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`42`)},
		errors.New("rpc: send http request: connection refused"),
	} {
		require.Same(t, original, MapRevertError(original))
	}
}

func TestMapRevertErrorNil(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var typedNil *rpc.ResponseError
	require.NoError(t, MapRevertError(typedNil))
}
