package erc3448

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
)

// go test -run '^$' -fuzz '^FuzzRuntimeRoundTrip$' -fuzztime=10s ./standards/erc3448
func FuzzRuntimeRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{})
	f.Add([]byte{0xbe}, []byte{0xde, 0xad})
	f.Add(make([]byte, 32), make([]byte, 300))

	f.Fuzz(func(t *testing.T, targetRaw, metadata []byte) {
		var targetBytes [20]byte
		copy(targetBytes[:], targetRaw)
		target := types.NewAddressFromBytes(targetBytes[:])
		if target.IsZero() || len(metadata) > MaxMetadataLength {
			return
		}

		code, err := EncodeRuntime(target, metadata)
		require.NoError(t, err)
		require.Len(t, code, RuntimeLength+len(metadata)+32)
		require.Zero(t, new(big.Int).SetBytes(code[len(code)-32:]).Cmp(big.NewInt(int64(len(metadata)))))
		got, gotMetadata, ok := ParseMetaProxy(code)
		require.True(t, ok)
		require.True(t, got.Equal(target))
		require.Equal(t, append([]byte{}, metadata...), append([]byte{}, gotMetadata...))

		creation, err := CreationCode(target, metadata)
		require.NoError(t, err)
		require.Equal(t, code, creation[11:], "the init code returns everything after its 11 bytes")
	})
}

// go test -run '^$' -fuzz '^FuzzParseMetaProxyDoesNotPanic$' -fuzztime=10s ./standards/erc3448
func FuzzParseMetaProxyDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 86))
	f.Add(append([]byte{0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x3d, 0x60, 0x36, 0x80, 0x38, 0x03, 0x80, 0x91, 0x36, 0x39, 0x36, 0x01, 0x3d, 0x73}, make([]byte, 65)...))

	f.Fuzz(func(t *testing.T, code []byte) {
		got, metadata, ok := ParseMetaProxy(code)
		if !ok {
			require.Nil(t, got)
			require.Nil(t, metadata)
			return
		}
		require.GreaterOrEqual(t, len(code), RuntimeLength+32)
		rebuilt, err := EncodeRuntime(got, metadata)
		if err == nil {
			require.Equal(t, code, rebuilt)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPredictMatchesCreate2$' -fuzztime=10s ./standards/erc3448
func FuzzPredictMatchesCreate2(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 32), make([]byte, 20), []byte{})
	f.Add([]byte{0x01}, []byte{0x02}, []byte{0x03}, []byte{0x04})

	f.Fuzz(func(t *testing.T, targetRaw, saltRaw, deployerRaw, metadata []byte) {
		var targetBytes, deployerBytes [20]byte
		var salt [32]byte
		copy(targetBytes[:], targetRaw)
		copy(deployerBytes[:], deployerRaw)
		copy(salt[:], saltRaw)
		target := types.NewAddressFromBytes(targetBytes[:])
		deployer := types.NewAddressFromBytes(deployerBytes[:])
		if target.IsZero() || len(metadata) > MaxMetadataLength {
			return
		}

		code, err := CreationCode(target, metadata)
		require.NoError(t, err)
		predicted, err := PredictDeterministicAddress(target, metadata, salt, deployer)
		require.NoError(t, err)
		require.True(t, predicted.Equal(eip1014.Address(deployer, salt, code)))
		other, err := PredictDeterministicAddress(target, append(append([]byte{}, metadata...), 0x00), salt, deployer)
		if err == nil {
			require.False(t, predicted.Equal(other))
		}
	})
}
