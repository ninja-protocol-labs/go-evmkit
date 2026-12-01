package eip2098

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzCompactRoundTrip$' -fuzztime=10s ./standards/eip2098
func FuzzCompactRoundTrip(f *testing.F) {
	f.Add([]byte("Hello World"), []byte{0x12, 0x34})
	f.Add([]byte("It's a small(er) world"), []byte{0x01})
	f.Add([]byte{}, make([]byte, 32))

	f.Fuzz(func(t *testing.T, message []byte, keySeed []byte) {
		seed := core.Keccak256(append([]byte("go-evmkit-eip2098"), keySeed...))
		key, err := types.NewPrivateKeyFromBytes(seed.Bytes())
		if err != nil {
			t.Skip()
		}
		hash := core.Keccak256(message)
		sig, err := key.Sign(hash)
		require.NoError(t, err)

		compact, err := Compact(sig)
		require.NoError(t, err)
		require.Len(t, compact, types.CompactSignatureLength)
		expanded, err := Expand(compact)
		require.NoError(t, err)
		require.True(t, expanded.Equal(sig))

		legacy, err := FromCompact(compact)
		require.NoError(t, err)
		again, err := ToCompact(legacy)
		require.NoError(t, err)
		require.Equal(t, compact, again)

		pub, err := expanded.ECRecover(hash)
		require.NoError(t, err)
		require.True(t, core.PubkeyToAddress(pub).Equal(core.PubkeyToAddress(key.PublicKey())))
	})
}

// go test -run '^$' -fuzz '^FuzzExpandDoesNotPanic$' -fuzztime=10s ./standards/eip2098
func FuzzExpandDoesNotPanic(f *testing.F) {
	f.Add(make([]byte, 64))
	f.Add(append(make([]byte, 63), 0x01))
	f.Add([]byte{0x80})

	f.Fuzz(func(t *testing.T, data []byte) {
		sig, err := Expand(data)
		if err != nil {
			require.Nil(t, sig)
			return
		}
		require.Len(t, data, types.CompactSignatureLength)
		require.LessOrEqual(t, sig.V().Uint64(), uint64(1))
	})
}

// go test -run '^$' -fuzz '^FuzzToCompactDoesNotPanic$' -fuzztime=10s ./standards/eip2098
func FuzzToCompactDoesNotPanic(f *testing.F) {
	f.Add(make([]byte, 65))
	f.Add(append(make([]byte, 64), 27))
	f.Add(append(make([]byte, 64), 0xff))

	f.Fuzz(func(t *testing.T, data []byte) {
		compact, err := ToCompact(data)
		if err != nil {
			require.Nil(t, compact)
			return
		}
		require.Len(t, compact, types.CompactSignatureLength)
	})
}
