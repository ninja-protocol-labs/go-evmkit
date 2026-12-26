package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// go test -run '^$' -fuzz '^FuzzDecodeOracleNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzDecodeOracleNeverPanic(f *testing.F) {
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add(append(append(append(make([]byte, 31), 0x20), append(make([]byte, 31), 0x01)...), make([]byte, 32)...))
	f.Add(append(append(make([]byte, 31), 0x20), append(make([]byte, 28), 0xff, 0xff, 0xff, 0xff)...))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		prices, err := DecodeGetReservesPrices(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 32+32*len(prices))
			for _, p := range prices {
				require.NotNil(t, p)
				require.GreaterOrEqual(t, p.Sign(), 0)
			}
		}
		decimals, err := DecodeOracleDecimals(data)
		if err == nil {
			require.GreaterOrEqual(t, len(data), 32)
			require.Equal(t, data[31], decimals)
		}
		_, _ = DecodeOracleSpoke(data)
		_, _ = DecodeGetReservePrice(data)
		_, _ = DecodeGetReserveSource(data)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeOracleReservesPricesRoundTrip$' -fuzztime=10s ./protocols/aave/v4
func FuzzEncodeOracleReservesPricesRoundTrip(f *testing.F) {
	f.Add([]byte{0x07, 0x00, 0x01, 0x02}, uint8(2))
	f.Add([]byte{}, uint8(0))
	f.Add(make([]byte, 66), uint8(33))

	f.Fuzz(func(t *testing.T, raw []byte, width uint8) {
		size := int(width%40) + 1
		var ids []*big.Int
		wide := false
		for i := 0; i < len(raw); i += size {
			end := min(i+size, len(raw))
			id := new(big.Int).SetBytes(raw[i:end])
			wide = wide || id.BitLen() > 256
			ids = append(ids, id)
		}

		data, err := EncodeGetReservesPrices(ids)
		if wide {
			require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 4+64+32*len(ids))
		sel := getReservesPricesFn.Selector()
		require.Equal(t, sel[:], data[:4])

		vals, err := getReservesPricesFn.DecodeCall(data)
		require.NoError(t, err)
		elems := vals[0].([]any)
		require.Len(t, elems, len(ids))
		for i, e := range elems {
			require.Zero(t, ids[i].Cmp(e.(*big.Int)))
		}
	})
}
