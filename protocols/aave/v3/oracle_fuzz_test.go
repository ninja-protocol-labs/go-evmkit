package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeGetAssetsPricesNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzDecodeGetAssetsPricesNeverPanics(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := DecodeGetAssetsPrices(data)
		if err != nil {
			require.Nil(t, got)
			return
		}
		require.Equal(t, append(make([]byte, 31), 0x20), data[:32])
		require.Equal(t, new(big.Int).SetBytes(data[32:64]).Int64(), int64(len(got)))
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeGetAssetsPricesRoundTrip$' -fuzztime=10s ./protocols/aave/v3
func FuzzEncodeGetAssetsPricesRoundTrip(f *testing.F) {
	f.Add([]byte{}, uint8(0))
	f.Add(make([]byte, 40), uint8(2))
	f.Add([]byte{0x42}, uint8(5))

	f.Fuzz(func(t *testing.T, seed []byte, count uint8) {
		assets := make([]types.Address, int(count%8))
		for i := range assets {
			assets[i] = *types.NewAddressFromBytes(append(append([]byte{}, seed...), byte(i)))
		}
		data, err := EncodeGetAssetsPrices(assets)
		require.NoError(t, err)
		sel := getAssetsPricesFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := getAssetsPricesFn.DecodeCall(data)
		require.NoError(t, err)
		decoded, ok := vals[0].([]any)
		require.True(t, ok)
		require.Len(t, decoded, len(assets))
		for i, v := range decoded {
			require.True(t, v.(*types.Address).Equal(&assets[i]))
		}
	})
}
