package calibur

import (
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
)

// go test -run '^$' -fuzz '^FuzzEncodeExecuteSignedRoundTrip$' -fuzztime=10s ./protocols/uniswap/calibur
func FuzzEncodeExecuteSignedRoundTrip(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0x01}, []byte{0xde, 0xad}, uint64(0), uint64(0), true)
	f.Add(make([]byte, 20), make([]byte, 32), []byte{}, uint64(7), uint64(1_700_000_000), false)

	f.Fuzz(func(t *testing.T, toBytes []byte, valueBytes []byte, data []byte, nonce uint64, deadline uint64, revertOnFailure bool) {
		if len(valueBytes) > 32 {
			valueBytes = valueBytes[:32]
		}
		to := types.NewAddressFromBytes(toBytes)
		call := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{{To: to, Value: new(big.Int).SetBytes(valueBytes), Data: data}}, revertOnFailure), new(big.Int).SetUint64(nonce), RootKeyHash(), nil, new(big.Int).SetUint64(deadline))

		encoded, err := EncodeExecuteSigned(call, []byte{0x01})
		require.NoError(t, err)
		out, err := executeSignedFn.DecodeCall(encoded)
		require.NoError(t, err)
		signed := out[0].([]any)
		calls := signed[0].([]any)[0].([]any)
		require.Len(t, calls, 1)
		require.True(t, calls[0].([]any)[0].(*types.Address).Equal(to))
		require.Equal(t, revertOnFailure, signed[0].([]any)[1])
		require.Equal(t, nonce, signed[1].(*big.Int).Uint64())
		require.Equal(t, deadline, signed[4].(*big.Int).Uint64())

		impl := types.MustNewAddressFromHex("0x000000005c84F8Fd50b21CAC312528A64437030e")
		first, err := call.Hash(NewCaliburDomain(big.NewInt(84532), to, impl, 0))
		require.NoError(t, err)
		second, err := call.Hash(NewCaliburDomain(big.NewInt(84532), to, impl, 0))
		require.NoError(t, err)
		require.True(t, first.Equal(second))
	})
}

// go test -run '^$' -fuzz '^FuzzMapRevertErrorDoesNotPanic$' -fuzztime=10s ./protocols/uniswap/calibur
func FuzzMapRevertErrorDoesNotPanic(f *testing.F) {
	f.Add("0x82b42900")
	f.Add("0xa5fa8d2b")
	f.Add("0x")
	f.Add("zz")

	f.Fuzz(func(t *testing.T, data string) {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Skip()
		}
		original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}
		require.ErrorIs(t, MapRevertError(original), original)
		_, _ = CallFailedReason(original)
	})
}
