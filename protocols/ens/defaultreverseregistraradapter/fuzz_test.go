package defaultreverseregistraradapter

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/defaultreverseregistrar"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

// go test -run '^$' -fuzz '^FuzzCalldataRoundTrips$' -fuzztime=10s ./protocols/ens/defaultreverseregistraradapter
func FuzzCalldataRoundTrips(f *testing.F) {
	f.Add([]byte{0x11}, "alice.eth")
	f.Add([]byte{}, "")
	f.Add(make([]byte, 65), "ünïcødé.eth")
	f.Fuzz(func(t *testing.T, seed []byte, name string) {
		account := types.NewAddressFromBytes(core.Keccak256(seed).Bytes()[12:])

		for _, fn := range []struct {
			encode func(account *types.Address, name string) ([]byte, error)
			decode func(data []byte) ([]any, error)
		}{
			{EncodeSetName, setNameFn.DecodeCall},
			{EncodeSetNameWithHCA, setNameWithHCAFn.DecodeCall},
		} {
			calldata, err := fn.encode(account, name)
			require.NoError(t, err)
			require.Zero(t, (len(calldata)-4)%32)
			vals, err := fn.decode(calldata)
			require.NoError(t, err)
			require.True(t, account.Equal(vals[0].(*types.Address)))
			require.Equal(t, name, vals[1].(string))
		}
		calldata, err := EncodeIsContractNamer(account)
		require.NoError(t, err)
		vals, err := isContractNamerFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, account.Equal(vals[0].(*types.Address)))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorNeverPanics$' -fuzztime=10s ./protocols/ens/defaultreverseregistraradapter
func FuzzDecodeErrorNeverPanics(f *testing.F) {
	f.Add([]byte{0x0d, 0x1b, 0x7e, 0x4e})
	f.Add([]byte{0x8d, 0x85, 0x90, 0x48, 0x00})
	f.Add([]byte{0xa8, 0xf2, 0x20, 0x5f})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add([]byte{0x8b, 0xaa, 0x57, 0x9f})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		require.NotErrorIs(t, err, defaultreverseregistrar.ErrUnknown)
		known := 0
		for _, sentinel := range []error{ErrUnauthorizedNamer, ErrHCADeploymentNotTrusted, ErrHCAOwnerMismatch, defaultreverseregistrar.ErrInvalidSignature, defaultreverseregistrar.ErrSignatureExpired, defaultreverseregistrar.ErrSignatureExpiryTooHigh, defaultreverseregistrar.ErrNotController, erc173.ErrUnauthorizedAccount, erc173.ErrInvalidOwner, ErrUnknown} {
			if errors.Is(err, sentinel) {
				known++
			}
		}
		require.Equal(t, 1, known)
		if typed, ok := errors.AsType[*AddressError](err); ok {
			require.Equal(t, data[16:36], typed.Address.Bytes())
		}
		if typed, ok := errors.AsType[*HCAOwnerMismatchError](err); ok {
			require.Equal(t, data[16:36], typed.Account.Bytes())
			require.Equal(t, data[48:68], typed.HCAOwner.Bytes())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeReturnsNeverPanic$' -fuzztime=10s ./protocols/ens/defaultreverseregistraradapter
func FuzzDecodeReturnsNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Fuzz(func(t *testing.T, data []byte) {
		if addr, err := DecodeAddress(data); err == nil {
			require.Equal(t, data[12:32], addr.Bytes())
		}
		if namer, err := DecodeIsContractNamer(data); err == nil {
			require.Equal(t, namer, data[31] == 1)
		}
	})
}
