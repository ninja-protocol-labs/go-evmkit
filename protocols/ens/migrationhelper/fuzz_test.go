package migrationhelper

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/lockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/universalresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
)

// go test -run '^$' -fuzz '^FuzzEncodeMigrateRoundTrips$' -fuzztime=10s ./protocols/ens/migrationhelper
func FuzzEncodeMigrateRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, "abc", "test", "parent.eth")
	f.Add([]byte{}, "a", "b", "eth")
	f.Add(make([]byte, 40), "ünï", "x-y", "a.b.c")
	f.Fuzz(func(t *testing.T, seed []byte, first, second, parent string) {
		if first == "" || second == "" {
			return
		}
		owner := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		a := unlockedmigrationcontroller.NewMigrationData(first, owner, owner, owner)
		b := unlockedmigrationcontroller.NewMigrationData(second, owner, owner, owner)

		calldata, err := EncodeMigrate([]unlockedmigrationcontroller.MigrationData{*a}, [][]unlockedmigrationcontroller.MigrationData{{*a, *b}}, [][]unlockedmigrationcontroller.MigrationData{{*b}}, []LockedChildren{*NewLockedChildren(parent, [][]unlockedmigrationcontroller.MigrationData{{*a}, {*b}})})
		if parent == "" {
			require.Error(t, err)
			return
		}
		if err != nil {
			return
		}
		vals, err := migrateFn.DecodeCall(calldata)
		require.NoError(t, err)
		ta := []any{first, owner, owner, owner}
		tb := []any{second, owner, owner, owner}
		require.Equal(t, []any{ta}, vals[0])
		require.Equal(t, []any{[]any{ta, tb}}, vals[1])
		require.Equal(t, []any{[]any{tb}}, vals[2])
		children := vals[3].([]any)[0].([]any)
		require.Equal(t, []any{[]any{ta}, []any{tb}}, children[1])
		require.Equal(t, byte(0), children[0].([]byte)[len(children[0].([]byte))-1])
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/migrationhelper
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0xd0, 0x43, 0x74, 0xc0})
	f.Add([]byte{0x83, 0xd4, 0x35, 0xf1, 0x00})
	f.Add([]byte{0x1c, 0xf8, 0xfd, 0xfe})
	f.Add([]byte{0x4e, 0x85, 0x47, 0xe9})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		own := 0
		for _, sentinel := range []error{ErrWrappedOwnerMismatch, ErrParentNotMigrated, ErrNotApprovedOperator, universalresolver.ErrResolutionError} {
			if errors.Is(err, sentinel) {
				own++
			}
		}
		if own == 0 {
			require.Equal(t, lockedmigrationcontroller.DecodeError(data).Error(), err.Error())
			return
		}
		require.Equal(t, 1, own)
		require.NotErrorIs(t, err, unlockedmigrationcontroller.ErrUnknown)
	})
}
