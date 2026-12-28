package erc6551

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestRuntimeMatchesTheSpecExample(t *testing.T) {
	b := NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123))
	runtime, err := b.Runtime()
	require.NoError(t, err)
	require.Equal(t, "0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf300000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001000000000000000000000000cfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf000000000000000000000000000000000000000000000000000000000000007b", encoding.Hex.EncodePrefixed(runtime))
	require.Len(t, runtime, AccountRuntimeLength)

	code, err := b.CreationCode()
	require.NoError(t, err)
	require.Equal(t, "0x3d60ad80600a3d3981f3", encoding.Hex.EncodePrefixed(code[:10]))
	require.Equal(t, runtime, code[10:])

	parsed, ok := ParseBinding(runtime)
	require.True(t, ok)
	require.Equal(t, b, parsed)
}

func TestAddressMatchesTheSepoliaRegistry(t *testing.T) {
	cases := []struct {
		name    string
		binding *Binding
		want    string
	}{
		{"spec example", NewBinding(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), [32]byte{}, big.NewInt(1), types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf"), big.NewInt(123)), "0x3B81C21f0be3B5380b62d6DDB02246dfF803dF5A"},
		{"tokenbound v3, max token id", NewBinding(types.MustNewAddressFromHex("0x41C8f39463A868d3A88af00cd0fe7102F30E44eC"), [32]byte(types.MustNewHashFromHex("0x6551655165516551655165516551655165516551655165516551655165516551").Bytes()), big.NewInt(11155111), types.MustNewAddressFromHex("0x00000000000000000000000000000000DeaDBeef"), new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))), "0x8B930aEA04B12572b7dA89a0F37FADA249a2Fc20"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := tc.binding.Address(RegistryAddress())
			require.NoError(t, err)
			require.Equal(t, tc.want, a.String())
		})
	}
}

func TestBindingRejectsInvalidFields(t *testing.T) {
	impl := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	token := types.MustNewAddressFromHex("0xcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf")
	huge := new(big.Int).Lsh(big.NewInt(1), 256)

	cases := []struct {
		name    string
		binding *Binding
		want    string
	}{
		{"nil", nil, "binding is nil"},
		{"zero implementation", NewBinding(new(types.Address), [32]byte{}, big.NewInt(1), token, big.NewInt(1)), "implementation is zero"},
		{"nil chain id", NewBinding(impl, [32]byte{}, nil, token, big.NewInt(1)), "chainId must be a uint256"},
		{"negative chain id", NewBinding(impl, [32]byte{}, big.NewInt(-1), token, big.NewInt(1)), "chainId must be a uint256"},
		{"wide chain id", NewBinding(impl, [32]byte{}, huge, token, big.NewInt(1)), "chainId must be a uint256"},
		{"nil token contract", NewBinding(impl, [32]byte{}, big.NewInt(1), nil, big.NewInt(1)), "token contract is nil"},
		{"nil token id", NewBinding(impl, [32]byte{}, big.NewInt(1), token, nil), "tokenId must be a uint256"},
		{"wide token id", NewBinding(impl, [32]byte{}, big.NewInt(1), token, huge), "tokenId must be a uint256"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.binding.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.ErrorContains(t, err, tc.want)
			_, err = tc.binding.Runtime()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			_, err = tc.binding.CreationCode()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			_, err = tc.binding.Address(RegistryAddress())
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
		})
	}

	_, err := NewBinding(impl, [32]byte{}, big.NewInt(1), token, big.NewInt(1)).Address(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestParseBindingRejectsOtherCode(t *testing.T) {
	runtime, err := encoding.Hex.Decode("0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf300000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001000000000000000000000000cfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcfcf000000000000000000000000000000000000000000000000000000000000007b")
	require.NoError(t, err)
	dirty := append([]byte{}, runtime...)
	dirty[45+64] = 0x01
	broken := append([]byte{}, runtime...)
	broken[0] = 0x00

	cases := []struct {
		name string
		code []byte
	}{
		{"empty", nil},
		{"plain clone", runtime[:45]},
		{"short args", runtime[:len(runtime)-1]},
		{"long args", append(append([]byte{}, runtime...), 0x00)},
		{"dirty token contract word", dirty},
		{"not a proxy", broken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b, ok := ParseBinding(tc.code)
			require.False(t, ok)
			require.Nil(t, b)
		})
	}
}
