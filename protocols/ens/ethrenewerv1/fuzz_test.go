package ethrenewerv1

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/ethregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/ethrenewerv1
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, "test", "alice")
	f.Add([]byte{}, "", "")
	f.Add(make([]byte, 65), "ünïcødé", "a.b")
	f.Fuzz(func(t *testing.T, seed []byte, first, second string) {
		labels := []string{first, second}
		calldata, err := EncodeSyncWrapper(labels)
		require.NoError(t, err)
		vals, err := syncWrapperFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.Equal(t, []any{first, second}, vals[0])

		addr := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])
		for _, encode := range []func(*types.Address) ([]byte, error){EncodeSetRentPriceOracle, EncodeSetRegistrarResolver, EncodeTransferRegistrarOwnership} {
			calldata, err := encode(addr)
			require.NoError(t, err)
			require.Len(t, calldata, 36)
			require.Equal(t, addr.Bytes(), calldata[16:36])
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/ethrenewerv1
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x11, 0x8c, 0xda, 0xa7})
	f.Add([]byte{0x1e, 0x4f, 0xbd, 0xf7})
	f.Add([]byte{0x1c, 0xae, 0xfa, 0xa0})
	f.Add([]byte{0xa0, 0x96, 0xb8, 0x44})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		known := 0
		for _, sentinel := range []error{erc173.ErrUnauthorizedAccount, erc173.ErrInvalidOwner, ethregistrar.ErrUnexpiredCommitmentExists, ethregistrar.ErrCommitmentTooNew, ethregistrar.ErrCommitmentTooOld, ethregistrar.ErrNameNotAvailable, ethregistrar.ErrDurationTooShort, ethregistrar.ErrNameNotRenewable, ethregistrar.ErrInvalidOwner, ethregistrar.ErrNotValid, ethregistrar.ErrPaymentTokenNotSupported, ethregistrar.ErrSafeERC20FailedOperation, ethregistrar.ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		require.Equal(t, 1, known)
	})
}
