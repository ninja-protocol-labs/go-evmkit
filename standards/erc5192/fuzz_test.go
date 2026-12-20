package erc5192

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc5192
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{}, []byte{})
	f.Add(make([]byte, 32), make([]byte, 32))
	f.Add([]byte{0x01}, []byte{0xff})

	lockedTopic, ok := lockedEvent.Topic0()
	if !ok {
		f.Fatal("Locked has no topic0")
	}
	unlockedTopic, ok := unlockedEvent.Topic0()
	if !ok {
		f.Fatal("Unlocked has no topic0")
	}
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	f.Fuzz(func(t *testing.T, data, extraTopic []byte) {
		locked, err := DecodeLocked(data)
		if err != nil {
			require.False(t, locked)
		}

		locks, err := ExtractLocks([]core.Log{{Address: contract, Topics: []types.Hash{*types.NewHashFromBytes(lockedTopic[:])}, Data: data}})
		if err != nil {
			require.Nil(t, locks)
		} else {
			require.Len(t, locks, 1)
			require.Zero(t, new(big.Int).SetBytes(data[:32]).Cmp(locks[0].TokenID))
		}

		unlocks, err := ExtractUnlocks([]core.Log{{Address: contract, Topics: []types.Hash{*types.NewHashFromBytes(unlockedTopic[:])}, Data: data}})
		if err != nil {
			require.Nil(t, unlocks)
		} else {
			require.Len(t, unlocks, 1)
		}

		skipped, err := ExtractLocks([]core.Log{{Address: contract, Topics: []types.Hash{*types.NewHashFromBytes(unlockedTopic[:]), *types.NewHashFromBytes(extraTopic)}, Data: data}})
		require.NoError(t, err)
		require.Empty(t, skipped)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeLockedRoundTrips$' -fuzztime=10s ./standards/erc5192
func FuzzEncodeLockedRoundTrips(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x01})
	f.Add(make([]byte, 33))

	f.Fuzz(func(t *testing.T, idBytes []byte) {
		id := new(big.Int).SetBytes(idBytes)
		data, err := EncodeLocked(id)
		if id.BitLen() > 256 {
			require.Error(t, err)
			require.Nil(t, data)
			return
		}
		require.NoError(t, err)
		require.Len(t, data, 36)
		decoded, err := lockedFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, id.Cmp(decoded[0].(*big.Int)))
	})
}
