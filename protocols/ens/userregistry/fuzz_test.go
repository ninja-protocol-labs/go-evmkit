package userregistry

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
)

// go test -run '^$' -fuzz '^FuzzEncodeInitializeRoundTrips$' -fuzztime=10s ./protocols/ens/userregistry
func FuzzEncodeInitializeRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, []byte{0x01}, uint8(1))
	f.Add([]byte{}, []byte{}, uint8(0))
	f.Add(make([]byte, 40), make([]byte, 32), uint8(5))
	f.Fuzz(func(t *testing.T, seed, roleBytes []byte, count uint8) {
		if len(roleBytes) > 32 {
			roleBytes = roleBytes[:32]
		}
		grants := make([]permissionedresolver.Grant, count%8)
		for i := range grants {
			account := types.NewAddressFromBytes(core.Keccak256(append(append([]byte{}, seed...), byte(i))).Bytes()[12:])
			grants[i] = *permissionedresolver.NewGrant(account, new(big.Int).Add(new(big.Int).SetBytes(roleBytes), big.NewInt(int64(i))))
		}

		calldata, err := EncodeInitialize(grants)
		require.NoError(t, err)
		vals, err := initializeFn.DecodeCall(calldata)
		require.NoError(t, err)
		decoded := vals[0].([]any)
		require.Len(t, decoded, len(grants))
		for i, grant := range grants {
			tuple := decoded[i].([]any)
			require.True(t, grant.Account.Equal(tuple[0].(*types.Address)))
			require.Zero(t, grant.RoleBitmap.Cmp(tuple[1].(*big.Int)))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/userregistry
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0xf7, 0x4d, 0x7d, 0xd0})
	f.Add([]byte{0xf7, 0x4d, 0x7d, 0xd0, 0x00})
	f.Add([]byte{0x8c, 0x5d, 0x8c, 0xf3})
	f.Add([]byte{0xca, 0x33, 0x16, 0x87})
	f.Add([]byte{0xde, 0xf5, 0x45, 0xa4})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		own := 0
		for _, sentinel := range []error{ErrUpgradeTargetNotApproved, ErrNestedUpgradeNotAllowed, ErrInvalidOwner, ErrInvalidInitialization, ErrNotInitializing} {
			if errors.Is(err, sentinel) {
				own++
			}
		}
		require.LessOrEqual(t, own, 1)
		if own == 1 {
			require.NotErrorIs(t, err, ErrUnknown)
		}
	})
}
