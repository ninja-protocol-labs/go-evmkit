package unlockedmigrationcontroller

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
)

// go test -run '^$' -fuzz '^FuzzMigrationDataRoundTrips$' -fuzztime=10s ./protocols/ens/unlockedmigrationcontroller
func FuzzMigrationDataRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, "test", "alice")
	f.Add([]byte{}, "a", "b")
	f.Add(make([]byte, 65), "ünïcødé", "a.b")
	f.Fuzz(func(t *testing.T, seed []byte, first, second string) {
		if first == "" || second == "" {
			return
		}
		owner := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		resolver := types.NewAddressFromBytes(core.Keccak256(append([]byte{1}, seed...)).Bytes()[12:])
		mds := []MigrationData{*NewMigrationData(first, owner, owner, resolver), *NewMigrationData(second, resolver, owner, owner)}

		data, err := EncodeMigrationData(&mds[0])
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(data), 7*32)
		vals, err := abi.Unpack(migrationDataArgs, data)
		require.NoError(t, err)
		require.Equal(t, []any{first, owner, owner, resolver}, vals[0])

		batch, err := EncodeMigrationDataBatch(mds)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(batch), 64+2*7*32)
		vals, err = abi.Unpack(migrationDataBatchArgs, batch)
		require.NoError(t, err)
		require.Equal(t, []any{[]any{first, owner, owner, resolver}, []any{second, resolver, owner, owner}}, vals[0])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/unlockedmigrationcontroller
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x5c, 0xb0, 0x45, 0xdb})
	f.Add([]byte{0xed, 0xec, 0x35, 0x69})
	f.Add([]byte{0xd8, 0x6a, 0xd9, 0xcf, 0x00})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		require.NotErrorIs(t, err, permissionedregistry.ErrUnknown)
		known := 0
		for _, sentinel := range []error{ErrInvalidData, ErrInvalidOwner, ErrNameDataMismatch, ErrNameIsLocked, ErrUnauthorizedCaller, ErrInvalidArrayLength, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		if known == 0 {
			require.Equal(t, permissionedregistry.DecodeError(data).Error(), err.Error())
			return
		}
		require.Equal(t, 1, known)
	})
}
