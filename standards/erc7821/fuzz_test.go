package erc7821

import (
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// go test -run '^$' -fuzz '^FuzzExecutionDataRoundTrip$' -fuzztime=10s ./standards/erc7821
func FuzzExecutionDataRoundTrip(f *testing.F) {
	f.Add([]byte{}, []byte{}, []byte{}, []byte{})
	f.Add([]byte{0x11}, []byte{0x05}, []byte{0x09, 0x5e, 0xa7, 0xb3}, []byte{0xde, 0xad})
	f.Add(make([]byte, 20), make([]byte, 32), make([]byte, 100), make([]byte, 65))

	f.Fuzz(func(t *testing.T, toBytes []byte, valueBytes []byte, data []byte, opData []byte) {
		if len(valueBytes) > 32 {
			valueBytes = valueBytes[:32]
		}
		call := Call{To: types.NewAddressFromBytes(toBytes), Value: new(big.Int).SetBytes(valueBytes), Data: data}

		encoded, err := EncodeExecutionData([]Call{call, {}})
		require.NoError(t, err)
		got, err := DecodeExecutionData(encoded)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.True(t, call.To.Equal(got[0].To))
		require.Zero(t, call.Value.Cmp(got[0].Value))
		require.Equal(t, len(data), len(got[0].Data))
		require.True(t, got[1].To.IsZero())

		withOpData, err := EncodeExecutionDataWithOpData([]Call{call}, opData)
		require.NoError(t, err)
		gotCalls, gotOpData, err := DecodeExecutionDataWithOpData(withOpData)
		require.NoError(t, err)
		require.Len(t, gotCalls, 1)
		require.Equal(t, len(opData), len(gotOpData))

		batches, err := EncodeBatchOfBatches([][]byte{encoded, withOpData})
		require.NoError(t, err)
		gotBatches, err := DecodeBatchOfBatches(batches)
		require.NoError(t, err)
		require.Equal(t, [][]byte{encoded, withOpData}, gotBatches)

		calldata, err := EncodeExecute(ModeBatchOfBatches(), batches)
		require.NoError(t, err)
		mode, gotExecutionData, err := DecodeExecute(calldata)
		require.NoError(t, err)
		require.Equal(t, ModeBatchOfBatches(), mode)
		require.Equal(t, batches, gotExecutionData)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc7821
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0xe9, 0xae, 0x5c, 0x53})
	f.Add(make([]byte, 64))
	f.Add(append([]byte{0xe9, 0xae, 0x5c, 0x53}, make([]byte, 96)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeExecutionData(data)
		_, _, _ = DecodeExecutionDataWithOpData(data)
		_, _ = DecodeBatchOfBatches(data)
		_, _, _ = DecodeExecute(data)
		_, _ = DecodeSupportsExecutionMode(data)
	})
}

// go test -run '^$' -fuzz '^FuzzMapRevertErrorDoesNotPanic$' -fuzztime=10s ./standards/erc7821
func FuzzMapRevertErrorDoesNotPanic(f *testing.F) {
	f.Add("0x7f181275")
	f.Add("0x3995943b")
	f.Add("0x")
	f.Add("zz")

	f.Fuzz(func(t *testing.T, data string) {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Skip()
		}
		original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}
		mapped := MapRevertError(original)
		require.ErrorIs(t, mapped, original)
	})
}
