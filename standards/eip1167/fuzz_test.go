package eip1167

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
)

// go test -run '^$' -fuzz '^FuzzRuntimeRoundTrip$' -fuzztime=10s ./standards/eip1167
func FuzzRuntimeRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), []byte{})
	f.Add([]byte{0xbe}, []byte{0xde, 0xad})
	f.Add(make([]byte, 32), make([]byte, 300))

	f.Fuzz(func(t *testing.T, implementationRaw, args []byte) {
		var implementationBytes [20]byte
		copy(implementationBytes[:], implementationRaw)
		implementation := types.NewAddressFromBytes(implementationBytes[:])
		if implementation.IsZero() || len(args) > MaxArgsLength {
			return
		}

		code, err := EncodeRuntime(implementation, args)
		require.NoError(t, err)
		require.Len(t, code, RuntimeLength+len(args))
		got, gotArgs, ok := ParseClone(code)
		require.True(t, ok)
		require.True(t, got.Equal(implementation))
		require.Equal(t, len(args), len(gotArgs))
		require.Equal(t, append([]byte{}, args...), append([]byte{}, gotArgs...))

		creation, err := CreationCodeWithImmutableArgs(implementation, args)
		require.NoError(t, err)
		require.Equal(t, code, creation[10:], "the init code returns exactly the runtime it carries")
		size := int(creation[1])<<8 | int(creation[2])
		require.Equal(t, len(code), size)
	})
}

// go test -run '^$' -fuzz '^FuzzParseCloneDoesNotPanic$' -fuzztime=10s ./standards/eip1167
func FuzzParseCloneDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 45))
	f.Add(append([]byte{0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x36, 0x3d, 0x73}, make([]byte, 40)...))

	f.Fuzz(func(t *testing.T, code []byte) {
		got, args, ok := ParseClone(code)
		if !ok {
			require.Nil(t, got)
			require.Nil(t, args)
			return
		}
		require.GreaterOrEqual(t, len(code), RuntimeLength)
		rebuilt, err := EncodeRuntime(got, args)
		if err == nil {
			require.Equal(t, code, rebuilt)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPredictMatchesCreate2$' -fuzztime=10s ./standards/eip1167
func FuzzPredictMatchesCreate2(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 32), make([]byte, 20), []byte{})
	f.Add([]byte{0x01}, []byte{0x02}, []byte{0x03}, []byte{0x04})

	f.Fuzz(func(t *testing.T, implementationRaw, saltRaw, deployerRaw, args []byte) {
		var implementationBytes, deployerBytes [20]byte
		var salt [32]byte
		copy(implementationBytes[:], implementationRaw)
		copy(deployerBytes[:], deployerRaw)
		copy(salt[:], saltRaw)
		implementation := types.NewAddressFromBytes(implementationBytes[:])
		deployer := types.NewAddressFromBytes(deployerBytes[:])
		if implementation.IsZero() || len(args) > MaxArgsLength {
			return
		}

		plain, err := CreationCode(implementation)
		require.NoError(t, err)
		predicted, err := PredictDeterministicAddress(implementation, salt, deployer)
		require.NoError(t, err)
		require.True(t, predicted.Equal(eip1014.Address(deployer, salt, plain)))

		withArgs, err := CreationCodeWithImmutableArgs(implementation, args)
		require.NoError(t, err)
		predictedArgs, err := PredictDeterministicAddressWithImmutableArgs(implementation, args, salt, deployer)
		require.NoError(t, err)
		require.True(t, predictedArgs.Equal(eip1014.Address(deployer, salt, withArgs)))
		require.False(t, predicted.Equal(predictedArgs))
	})
}
