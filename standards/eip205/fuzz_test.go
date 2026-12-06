package eip205

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzABIToJSONIsValidJSON$' -fuzztime=10s ./standards/eip205
func FuzzABIToJSONIsValidJSON(f *testing.F) {
	f.Add(uint64(1), []byte(`[{"type":"function"}]`))
	f.Add(uint64(2), []byte{0x78, 0x9c, 0x8b, 0x8e, 0x05, 0x00, 0x01, 0x15, 0x00, 0xb9})
	f.Add(uint64(4), []byte{0xd9, 0x01, 0x00, 0x82, 0x63, 0x61, 0x62, 0x69, 0xd8, 0x19, 0x00})
	f.Add(uint64(8), []byte("ipfs://x"))

	f.Fuzz(func(t *testing.T, contentType uint64, data []byte) {
		out, err := ABIToJSON(contentType, data)
		if err != nil {
			require.Nil(t, out)
			return
		}
		require.True(t, json.Valid(out), "%d %x -> %s", contentType, data, out)
		for _, encoding := range []uint64{ContentTypeJSON, ContentTypeZlibJSON, ContentTypeCBOR} {
			stored, err := ABIFromJSON(encoding, out)
			if encoding == ContentTypeCBOR && err != nil {
				require.ErrorIs(t, err, ErrInvalidABI, "%s", out)
				continue
			}
			require.NoError(t, err, "%s", out)
			again, err := ABIToJSON(encoding, stored)
			require.NoError(t, err)
			if encoding != ContentTypeCBOR {
				require.Equal(t, out, again)
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzABIFromJSONRoundTrips$' -fuzztime=10s ./standards/eip205
func FuzzABIFromJSONRoundTrips(f *testing.F) {
	f.Add([]byte(`[{"inputs":[],"name":"f","outputs":[],"stateMutability":"view","type":"function"}]`))
	f.Add([]byte(`{"a":[1,-2,1.5,true,null,"ü"]}`))
	f.Add([]byte(`18446744073709551616`))

	f.Fuzz(func(t *testing.T, data []byte) {
		cbor, err := ABIFromJSON(ContentTypeCBOR, data)
		if err != nil {
			require.Nil(t, cbor)
			return
		}
		first, err := ABIToJSON(ContentTypeCBOR, cbor)
		require.NoError(t, err, "%s -> %x", data, cbor)
		again, err := ABIFromJSON(ContentTypeCBOR, first)
		require.NoError(t, err, "%s", first)
		second, err := ABIToJSON(ContentTypeCBOR, again)
		require.NoError(t, err)
		require.Equal(t, first, second, "%s", data)
	})
}
