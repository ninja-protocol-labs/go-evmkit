package erc5267

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeEIP712DomainRoundTrip$' -fuzztime=10s ./standards/erc5267
func FuzzDecodeEIP712DomainRoundTrip(f *testing.F) {
	f.Add(byte(0x0f), "Token", "1", uint64(1), make([]byte, 20), make([]byte, 32), uint64(0))
	f.Add(byte(0x1f), "Calibur", "1.0.0", uint64(84532), []byte{0x01}, []byte{0xff}, uint64(2))
	f.Add(byte(0x00), "", "", uint64(0), []byte{}, []byte{}, uint64(5))

	f.Fuzz(func(t *testing.T, fields byte, name, version string, chainID uint64, addrRaw, saltRaw []byte, extensionCount uint64) {
		var addrBytes [20]byte
		copy(addrBytes[:], addrRaw)
		var saltBytes [32]byte
		copy(saltBytes[:], saltRaw)
		extensions := make([]*big.Int, extensionCount%4)
		for i := range extensions {
			extensions[i] = big.NewInt(int64(i))
		}
		contract := types.NewAddressFromBytes(addrBytes[:])

		data, err := eip712DomainFn.EncodeReturn([]byte{fields}, name, version, new(big.Int).SetUint64(chainID), contract, saltBytes[:], extensions)
		require.NoError(t, err)
		got, err := DecodeEIP712Domain(data)
		require.NoError(t, err)
		require.Equal(t, fields, got.Fields)
		require.Equal(t, name, got.Name)
		require.Equal(t, version, got.Version)
		require.Zero(t, got.ChainID.Cmp(new(big.Int).SetUint64(chainID)))
		require.True(t, got.VerifyingContract.Equal(contract))
		require.Equal(t, saltBytes[:], got.Salt.Bytes())
		require.Len(t, got.Extensions, len(extensions))
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeEIP712DomainDoesNotPanic$' -fuzztime=10s ./standards/erc5267
func FuzzDecodeEIP712DomainDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 224))
	f.Add(append([]byte{0x0f}, make([]byte, 300)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := DecodeEIP712Domain(data)
		if err != nil {
			require.Nil(t, got)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDomainKeepsOnlyMarkedFields$' -fuzztime=10s ./standards/erc5267
func FuzzDomainKeepsOnlyMarkedFields(f *testing.F) {
	f.Add(byte(0x0f), "Token", "1")
	f.Add(byte(0x1f), "", "")
	f.Add(byte(0xff), "a", "b")

	f.Fuzz(func(t *testing.T, fields byte, name, version string) {
		contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
		salt := types.NewHashFromBytes(make([]byte, 32))

		got, err := NewEIP712Domain(fields, name, version, big.NewInt(1), contract, salt, nil).Domain()
		if err != nil {
			require.ErrorIs(t, err, ErrUnsupportedDomain)
			require.Nil(t, got)
			return
		}
		require.Equal(t, fields&FieldName != 0, got.Name != "")
		require.Equal(t, fields&FieldVersion != 0, got.Version != "")
		require.Equal(t, fields&FieldChainID != 0, got.ChainID != nil)
		require.Equal(t, fields&FieldVerifyingContract != 0, got.VerifyingContract != nil)
		require.Equal(t, fields&FieldSalt != 0, got.Salt != nil)
	})
}
