package erc2981

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzDecodeRoyaltyInfoDoesNotPanic$' -fuzztime=10s ./standards/erc2981
func FuzzDecodeRoyaltyInfoDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 64))
	f.Add(make([]byte, 65))

	f.Fuzz(func(t *testing.T, data []byte) {
		info, err := DecodeRoyaltyInfo(data)
		if err != nil {
			require.Nil(t, info)
			return
		}
		require.GreaterOrEqual(t, len(data), 64)
		require.Equal(t, data[12:32], info.Receiver.Bytes())
		require.Zero(t, new(big.Int).SetBytes(data[32:64]).Cmp(info.Amount))
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeRoyaltyInfoRoundTrips$' -fuzztime=10s ./standards/erc2981
func FuzzEncodeRoyaltyInfoRoundTrips(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Add([]byte{0x07}, []byte{0x0d, 0xe0, 0xb6, 0xb3, 0xa7, 0x64, 0x00, 0x00})
	f.Add(make([]byte, 33), []byte{0xff})

	f.Fuzz(func(t *testing.T, idBytes, priceBytes []byte) {
		id := new(big.Int).SetBytes(idBytes)
		price := new(big.Int).SetBytes(priceBytes)
		data, err := EncodeRoyaltyInfo(id, price)
		if id.BitLen() > 256 || price.BitLen() > 256 {
			require.Error(t, err)
			require.Nil(t, data)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 68)
		decoded, err := royaltyInfoFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(decoded[0].(*big.Int)))
		require.Zero(t, price.Cmp(decoded[1].(*big.Int)))
	})
}
