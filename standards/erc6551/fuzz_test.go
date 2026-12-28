package erc6551

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzBindingRoundTrips$' -fuzztime=10s ./standards/erc6551
func FuzzBindingRoundTrips(f *testing.F) {
	f.Add([]byte{0xbe}, []byte{}, uint64(1), []byte{0xcf}, []byte{0x7b})
	f.Add([]byte{0x41, 0xc8}, []byte{0x65, 0x51}, uint64(11155111), []byte{0xde, 0xad}, make([]byte, 32))
	f.Add(make([]byte, 20), make([]byte, 32), uint64(0), []byte{}, []byte{0xff})
	f.Fuzz(func(t *testing.T, implementation, salt []byte, chainID uint64, tokenContract, tokenID []byte) {
		var impl, token [types.AddressLength]byte
		copy(impl[:], implementation)
		copy(token[:], tokenContract)
		var s [32]byte
		copy(s[:], salt)
		if len(tokenID) > 32 {
			tokenID = tokenID[:32]
		}
		b := NewBinding(types.NewAddressFromBytes(impl[:]), s, new(big.Int).SetUint64(chainID), types.NewAddressFromBytes(token[:]), new(big.Int).SetBytes(tokenID))

		runtime, err := b.Runtime()
		if impl == [types.AddressLength]byte{} {
			require.Error(t, err)
			return
		}
		require.NoError(t, err)
		require.Len(t, runtime, AccountRuntimeLength)
		parsed, ok := ParseBinding(runtime)
		require.True(t, ok)
		require.True(t, parsed.Implementation.Equal(b.Implementation))
		require.Equal(t, b.Salt, parsed.Salt)
		require.Zero(t, parsed.ChainID.Cmp(b.ChainID))
		require.True(t, parsed.TokenContract.Equal(b.TokenContract))
		require.Zero(t, parsed.TokenID.Cmp(b.TokenID))

		a, err := b.Address(RegistryAddress())
		require.NoError(t, err)
		other, err := NewBinding(b.Implementation, s, b.ChainID, b.TokenContract, new(big.Int).Add(b.TokenID, big.NewInt(1))).Address(RegistryAddress())
		if err == nil {
			require.False(t, a.Equal(other))
		}

		create, err := EncodeCreateAccount(b)
		require.NoError(t, err)
		vals, err := createAccountFn.DecodeCall(create)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(b.Implementation))
		require.Equal(t, s[:], vals[1].([]byte))
		require.Zero(t, vals[2].(*big.Int).Cmp(b.ChainID))
		require.True(t, vals[3].(*types.Address).Equal(b.TokenContract))
		require.Zero(t, vals[4].(*big.Int).Cmp(b.TokenID))
	})
}

// go test -run '^$' -fuzz '^FuzzParseBindingNeverPanics$' -fuzztime=10s ./standards/erc6551
func FuzzParseBindingNeverPanics(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x36, 0x3d, 0x3d, 0x37, 0x3d, 0x3d, 0x3d, 0x36, 0x3d, 0x73})
	f.Add(make([]byte, AccountRuntimeLength))
	f.Fuzz(func(t *testing.T, code []byte) {
		b, ok := ParseBinding(code)
		if !ok {
			require.Nil(t, b)
			return
		}
		require.Len(t, code, AccountRuntimeLength)
		if b.Implementation.IsZero() {
			return
		}
		runtime, err := b.Runtime()
		require.NoError(t, err)
		require.Equal(t, code, runtime)
	})
}

// go test -run '^$' -fuzz '^FuzzExecuteCalldataRoundTrips$' -fuzztime=10s ./standards/erc6551
func FuzzExecuteCalldataRoundTrips(f *testing.F) {
	f.Add([]byte{0xcf}, uint64(1), []byte{0xab}, uint8(0))
	f.Add([]byte{}, uint64(0), []byte{}, uint8(3))
	f.Add(make([]byte, 20), uint64(1)<<63, make([]byte, 100), uint8(255))
	f.Fuzz(func(t *testing.T, to []byte, value uint64, data []byte, operation uint8) {
		var a [types.AddressLength]byte
		copy(a[:], to)
		calldata, err := EncodeExecute(types.NewAddressFromBytes(a[:]), new(big.Int).SetUint64(value), data, Operation(operation))
		require.NoError(t, err)
		vals, err := executeFn.DecodeCall(calldata)
		require.NoError(t, err)
		require.True(t, vals[0].(*types.Address).Equal(types.NewAddressFromBytes(a[:])))
		require.Zero(t, vals[1].(*big.Int).Cmp(new(big.Int).SetUint64(value)))
		require.Equal(t, len(data), len(vals[2].([]byte)))
		require.Equal(t, operation, vals[3].(uint8))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersNeverPanic$' -fuzztime=10s ./standards/erc6551
func FuzzDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x20, 0x18, 0x8a, 0x59})
	f.Add(make([]byte, 96))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeAddress(data)
		_, _ = DecodeToken(data)
		_, _ = DecodeState(data)
		_, _ = DecodeIsValidSigner(data)
		_, _ = DecodeExecute(data)
		err := DecodeError(data)
		require.True(t, errors.Is(err, ErrAccountCreationFailed) != errors.Is(err, ErrUnknown))
	})
}

// go test -run '^$' -fuzz '^FuzzExtractNeverPanics$' -fuzztime=10s ./standards/erc6551
func FuzzExtractNeverPanics(f *testing.F) {
	f.Add(uint8(4), []byte{0x01}, make([]byte, 96))
	f.Add(uint8(3), []byte{}, make([]byte, 32))
	f.Add(uint8(4), []byte{0xff}, []byte{})
	f.Fuzz(func(t *testing.T, topicCount uint8, word, data []byte) {
		topics := []types.Hash{*types.MustNewHashFromHex("0x79f19b3655ee38b1ce526556b7731a20c8f218fbda4a3990b6cc4172fdf88722")}
		var w [32]byte
		copy(w[:], word)
		for range topicCount % 6 {
			topics = append(topics, *types.NewHashFromBytes(w[:]))
		}
		events, err := ExtractAccountsCreated([]core.Log{{Address: RegistryAddress(), Topics: topics, Data: data}})
		if err == nil {
			require.LessOrEqual(t, len(events), 1)
		}
	})
}
