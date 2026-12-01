package erc1271

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzEncodeIsValidSignatureRoundTrip$' -fuzztime=10s ./standards/erc1271
func FuzzEncodeIsValidSignatureRoundTrip(f *testing.F) {
	f.Add(make([]byte, 32), []byte{})
	f.Add([]byte{0x01}, append(make([]byte, 64), 0x1b))
	f.Add(make([]byte, 40), make([]byte, 300))

	f.Fuzz(func(t *testing.T, hashBytes []byte, signature []byte) {
		var hash [32]byte
		copy(hash[:], hashBytes)

		data, err := EncodeIsValidSignature(hash, signature)
		require.NoError(t, err)
		out, err := isValidSignatureFn.DecodeCall(data)
		require.NoError(t, err)
		require.Equal(t, hash[:], out[0])
		require.Equal(t, len(signature), len(out[1].([]byte)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeIsValidSignatureDoesNotPanic$' -fuzztime=10s ./standards/erc1271
func FuzzDecodeIsValidSignatureDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(append([]byte{0x16, 0x26, 0xba, 0x7e}, make([]byte, 28)...))
	f.Add(make([]byte, 64))

	f.Fuzz(func(t *testing.T, data []byte) {
		magic, err := DecodeIsValidSignature(data)
		if err != nil {
			require.Equal(t, [4]byte{}, magic)
		}
	})
}
