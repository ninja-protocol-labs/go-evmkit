package eip7951

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256r1"
)

// go test -run '^$' -fuzz '^FuzzDecodeInputRoundTrips$' -fuzztime=10s ./standards/eip7951
func FuzzDecodeInputRoundTrips(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 160))
	f.Add(make([]byte, 161))

	f.Fuzz(func(t *testing.T, data []byte) {
		in, err := DecodeInput(data)
		if err != nil {
			require.Nil(t, in)
			require.NotEqual(t, InputLength, len(data))
			return
		}
		require.Equal(t, data, in.Encode())
	})
}

// go test -run '^$' -fuzz '^FuzzVerifyOffchainNeverAcceptsInvalidInput$' -fuzztime=10s ./standards/eip7951
func FuzzVerifyOffchainNeverAcceptsInvalidInput(f *testing.F) {
	f.Add(make([]byte, 160))
	f.Add(append(make([]byte, 159), 0x01))

	f.Fuzz(func(t *testing.T, data []byte) {
		in, err := DecodeInput(append(data, make([]byte, InputLength)...)[:InputLength])
		require.NoError(t, err)
		if in.Validate() != nil {
			require.False(t, in.VerifyOffchain())
		}
		require.NotPanics(t, func() { _, _ = DecodeVerify(data) })
	})
}

// go test -run '^$' -fuzz '^FuzzSignedInputBindsEveryBit$' -fuzztime=10s ./standards/eip7951
func FuzzSignedInputBindsEveryBit(f *testing.F) {
	f.Add([]byte("evmkit p256"), uint8(0))
	f.Add([]byte{}, uint8(159))

	key, err := secp256r1.GeneratePrivateKey()
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, seed []byte, index uint8) {
		var hash [32]byte
		copy(hash[:], seed)
		sig, err := secp256r1.Sign(key, hash[:])
		require.NoError(t, err)
		in, err := NewInput(hash, sig, key.PublicKey())
		require.NoError(t, err)
		require.True(t, in.VerifyOffchain())

		encoded := in.Encode()
		encoded[int(index)%InputLength] ^= 0x01
		tampered, err := DecodeInput(encoded)
		require.NoError(t, err)
		require.False(t, tampered.VerifyOffchain())
	})
}
