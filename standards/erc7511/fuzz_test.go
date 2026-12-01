package erc7511

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1167"
)

// go test -run '^$' -fuzz '^FuzzRuntimeRoundTrip$' -fuzztime=10s ./standards/erc7511
func FuzzRuntimeRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20))
	f.Add([]byte{0xbe})
	f.Add(make([]byte, 32))

	f.Fuzz(func(t *testing.T, implementationRaw []byte) {
		var implementationBytes [20]byte
		copy(implementationBytes[:], implementationRaw)
		implementation := types.NewAddressFromBytes(implementationBytes[:])
		if implementation.IsZero() {
			return
		}

		code, err := EncodeRuntime(implementation)
		require.NoError(t, err)
		require.Len(t, code, RuntimeLength)
		got, ok := ParseClone(code)
		require.True(t, ok)
		require.True(t, got.Equal(implementation))

		creation, err := CreationCode(implementation)
		require.NoError(t, err)
		require.Len(t, creation, CreationLength)
		require.Equal(t, code, creation[CreationLength-RuntimeLength:], "the init code returns exactly the runtime it carries")

		_, _, isEIP1167 := eip1167.ParseClone(code)
		require.False(t, isEIP1167)
	})
}

// go test -run '^$' -fuzz '^FuzzParseCloneDoesNotPanic$' -fuzztime=10s ./standards/erc7511
func FuzzParseCloneDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 44))
	f.Add(append([]byte{0x36, 0x5f, 0x5f, 0x37, 0x5f, 0x5f, 0x36, 0x5f, 0x73}, make([]byte, 35)...))

	f.Fuzz(func(t *testing.T, code []byte) {
		got, ok := ParseClone(code)
		if !ok {
			require.Nil(t, got)
			return
		}
		require.Len(t, code, RuntimeLength)
		rebuilt, err := EncodeRuntime(got)
		if err == nil {
			require.Equal(t, code, rebuilt)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPredictMatchesCreate2$' -fuzztime=10s ./standards/erc7511
func FuzzPredictMatchesCreate2(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 32), make([]byte, 20))
	f.Add([]byte{0x01}, []byte{0x02}, []byte{0x03})

	f.Fuzz(func(t *testing.T, implementationRaw, saltRaw, deployerRaw []byte) {
		var implementationBytes, deployerBytes [20]byte
		var salt [32]byte
		copy(implementationBytes[:], implementationRaw)
		copy(deployerBytes[:], deployerRaw)
		copy(salt[:], saltRaw)
		implementation := types.NewAddressFromBytes(implementationBytes[:])
		deployer := types.NewAddressFromBytes(deployerBytes[:])
		if implementation.IsZero() {
			return
		}

		creation, err := CreationCode(implementation)
		require.NoError(t, err)
		predicted, err := PredictDeterministicAddress(implementation, salt, deployer)
		require.NoError(t, err)
		require.True(t, predicted.Equal(eip1014.Address(deployer, salt, creation)))

		eip1167Predicted, err := eip1167.PredictDeterministicAddress(implementation, salt, deployer)
		require.NoError(t, err)
		require.False(t, predicted.Equal(eip1167Predicted))
	})
}
