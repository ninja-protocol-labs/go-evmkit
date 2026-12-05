package erc6492

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzWrappedSignatureRoundTrip$' -fuzztime=10s ./standards/erc6492
func FuzzWrappedSignatureRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{}, []byte{})
	f.Add([]byte{0x4e, 0x59}, append(make([]byte, 32), 0x60, 0x80), append(make([]byte, 64), 0x1b))
	f.Add(make([]byte, 20), []byte{0x64, 0x92}, []byte{0x64, 0x92, 0x64, 0x92})

	f.Fuzz(func(t *testing.T, factoryBytes, factoryCalldata, signature []byte) {
		factory := types.NewAddressFromBytes(factoryBytes)

		wrapped, err := EncodeWrappedSignature(NewWrappedSignature(factory, factoryCalldata, signature))
		require.NoError(t, err)
		require.True(t, IsWrappedSignature(wrapped))
		require.Zero(t, len(wrapped)%32)

		got, err := DecodeWrappedSignature(wrapped)
		require.NoError(t, err)
		require.True(t, got.Factory.Equal(factory))
		require.Equal(t, len(factoryCalldata), len(got.FactoryCalldata))
		require.Equal(t, len(signature), len(got.Signature))
		if len(factoryCalldata) > 0 {
			require.Equal(t, factoryCalldata, got.FactoryCalldata)
		}
		if len(signature) > 0 {
			require.Equal(t, signature, got.Signature)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc6492
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x01})
	f.Add(MagicBytes[:])
	f.Add(append(make([]byte, 96), MagicBytes[:]...))

	f.Fuzz(func(t *testing.T, data []byte) {
		wrapped := IsWrappedSignature(data)
		got, err := DecodeWrappedSignature(data)
		if !wrapped {
			require.ErrorIs(t, err, ErrNotWrapped)
			require.Nil(t, got)
		}
		if err == nil {
			require.NotNil(t, got.Factory)
		}

		valid, err := DecodeValidateSigOffchain(data)
		if err != nil {
			require.False(t, valid)
		} else {
			require.Len(t, data, 1)
		}

		for _, decode := range []func([]byte) (bool, error){DecodeIsValidSig, DecodeIsValidSigWithSideEffects, DecodeIsValidSigImpl} {
			out, err := decode(data)
			if err != nil {
				require.False(t, out)
			}
		}
	})
}
