package v3

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzAddressIDPadsRight$' -fuzztime=10s ./protocols/aave/v3
func FuzzAddressIDPadsRight(f *testing.F) {
	f.Add("POOL")
	f.Add("")
	f.Add(strings.Repeat("A", 32))
	f.Add(strings.Repeat("A", 33))

	f.Fuzz(func(t *testing.T, name string) {
		id, err := AddressID(name)
		if len(name) > 32 {
			require.Nil(t, id)
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		b := id.Bytes()
		require.Equal(t, []byte(name), b[:len(name)])
		require.Equal(t, make([]byte, 32-len(name)), b[len(name):])

		data, err := EncodeGetAddress(id)
		require.NoError(t, err)
		sel := getAddressFn.Selector()
		require.Equal(t, sel[:], data[:4])
		require.Equal(t, b, data[4:])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeGetMarketIDNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzDecodeGetMarketIDNeverPanics(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := DecodeGetMarketID(data)
		if err != nil {
			require.Empty(t, got)
			return
		}
		require.GreaterOrEqual(t, len(data), 64)
		require.Equal(t, append(make([]byte, 31), 0x20), data[:32])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeAddressesProviderAddressNeverPanics$' -fuzztime=10s ./protocols/aave/v3
func FuzzDecodeAddressesProviderAddressNeverPanics(f *testing.F) {
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 31))
	f.Add(append([]byte{0x01}, make([]byte, 31)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (any, error){
			func(d []byte) (any, error) { return DecodeGetAddress(d) },
			func(d []byte) (any, error) { return DecodeGetPool(d) },
			func(d []byte) (any, error) { return DecodeGetPoolDataProvider(d) },
			func(d []byte) (any, error) { return DecodeAddressesProvider(d) },
		} {
			got, err := decode(data)
			if err != nil {
				continue
			}
			require.NotNil(t, got)
			require.GreaterOrEqual(t, len(data), 32)
		}
	})
}
