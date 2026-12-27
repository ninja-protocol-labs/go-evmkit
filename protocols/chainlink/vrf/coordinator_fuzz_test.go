package vrf

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeExtraArgsV1NeverPanic$' -fuzztime=10s ./protocols/chainlink/vrf
func FuzzDecodeExtraArgsV1NeverPanic(f *testing.F) {
	f.Add(EncodeExtraArgsV1(true))
	f.Add(EncodeExtraArgsV1(false))
	f.Add([]byte{0x92, 0xfd, 0x13, 0x38})
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		native, err := DecodeExtraArgsV1(data)
		if err != nil {
			return
		}
		if len(data) == 0 {
			require.False(t, native)
			return
		}
		require.GreaterOrEqual(t, len(data), 36)
		require.Equal(t, ExtraArgsV1Tag[:], data[:4])
		require.Equal(t, native, data[35] == 1)
		require.Equal(t, EncodeExtraArgsV1(native), data[:36])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeGetSubscriptionNeverPanic$' -fuzztime=10s ./protocols/chainlink/vrf
func FuzzDecodeGetSubscriptionNeverPanic(f *testing.F) {
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	seed, err := abi.Pack(getSubscriptionFn.Outputs(), big.NewInt(5), big.NewInt(6), uint64(2), user, []any{user})
	require.NoError(f, err)
	f.Add(seed)
	f.Add(seed[:160])
	f.Add(make([]byte, 192))

	f.Fuzz(func(t *testing.T, data []byte) {
		sub, err := DecodeGetSubscription(data)
		if err != nil {
			return
		}
		require.LessOrEqual(t, sub.Balance.BitLen(), 96)
		require.LessOrEqual(t, sub.NativeBalance.BitLen(), 96)
		require.NotNil(t, sub.Owner)
		consumers := make([]any, len(sub.Consumers))
		for i := range sub.Consumers {
			consumers[i] = sub.Consumers[i]
		}
		again, err := abi.Pack(getSubscriptionFn.Outputs(), sub.Balance, sub.NativeBalance, sub.ReqCount, sub.Owner, consumers)
		require.NoError(t, err)
		decoded, err := DecodeGetSubscription(again)
		require.NoError(t, err)
		require.Equal(t, sub, decoded)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeRequestRandomWordsRoundTrip$' -fuzztime=10s ./protocols/chainlink/vrf
func FuzzEncodeRequestRandomWordsRoundTrip(f *testing.F) {
	f.Add(make([]byte, 32), []byte{0x07}, uint16(3), uint32(200_000), uint32(2), true)
	f.Add([]byte{0x9e, 0x13}, make([]byte, 33), uint16(0), uint32(0), uint32(500), false)
	f.Add([]byte{}, []byte{}, uint16(200), uint32(2_500_000), uint32(1), true)

	f.Fuzz(func(t *testing.T, keyBytes, subBytes []byte, confirmations uint16, gasLimit, numWords uint32, native bool) {
		key := types.NewHashFromBytes(keyBytes)
		sub := new(big.Int).SetBytes(subBytes)

		data, err := EncodeRequestRandomWords(key, sub, confirmations, gasLimit, numWords, EncodeExtraArgsV1(native))
		if sub.BitLen() > 256 {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		sel := requestRandomWordsFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := requestRandomWordsFn.DecodeCall(data)
		require.NoError(t, err)
		req := vals[0].([]any)
		require.Equal(t, key.Bytes(), req[0].([]byte))
		require.Zero(t, sub.Cmp(req[1].(*big.Int)))
		require.Equal(t, confirmations, req[2].(uint16))
		require.Equal(t, gasLimit, req[3].(uint32))
		require.Equal(t, numWords, req[4].(uint32))
		got, err := DecodeExtraArgsV1(req[5].([]byte))
		require.NoError(t, err)
		require.Equal(t, native, got)
	})
}
