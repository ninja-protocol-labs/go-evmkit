package lockedmigrationcontroller

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
)

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/lockedmigrationcontroller
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x1b, 0xfe, 0x8f, 0x0a})
	f.Add([]byte{0xa4, 0xf0, 0x77, 0x13, 0x00})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0x49, 0xe2, 0x7c, 0xff})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrNameNotLocked) || errors.Is(err, ErrFrozenTokenApproval) {
			require.False(t, errors.Is(err, ErrNameNotLocked) && errors.Is(err, ErrFrozenTokenApproval))
			require.NotErrorIs(t, err, unlockedmigrationcontroller.ErrUnknown)
			return
		}
		if len(data) >= 4 {
			if reason, decErr := abi.DecodeRevert(data); decErr == nil && strings.HasPrefix(reason, unlockedmigrationcontroller.WrappedErrorPrefix) {
				return
			}
		}
		require.Equal(t, unlockedmigrationcontroller.DecodeError(data).Error(), err.Error())
	})
}

// go test -run '^$' -fuzz '^FuzzWrappedErrorRoundTrips$' -fuzztime=10s ./protocols/ens/lockedmigrationcontroller
func FuzzWrappedErrorRoundTrips(f *testing.F) {
	f.Add([]byte{0x1b, 0xfe, 0x8f, 0x0a}, []byte{0x01})
	f.Add([]byte{0xa4, 0xf0, 0x77, 0x13}, make([]byte, 32))
	f.Add([]byte{0x49, 0xe2, 0x7c, 0xff}, []byte{})
	f.Fuzz(func(t *testing.T, selector, args []byte) {
		if len(selector) != 4 {
			return
		}
		inner := append(append([]byte{}, selector...), args...)
		reason := unlockedmigrationcontroller.WrappedErrorPrefix + fmt.Sprintf("%x", inner)
		outer, err := abi.Pack(abi.NewTypes(abi.String), reason)
		require.NoError(t, err)
		wrapped := append([]byte{0x08, 0xc3, 0x79, 0xa0}, outer...)
		require.Equal(t, DecodeError(inner).Error(), DecodeError(wrapped).Error())
	})
}
