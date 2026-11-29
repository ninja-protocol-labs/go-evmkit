package eip1167

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeRuntimeMatchesEIPVector(t *testing.T) {
	code, err := EncodeRuntime(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), nil)
	require.NoError(t, err)
	require.Equal(t, "0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3", encoding.Hex.EncodePrefixed(code))
	require.Len(t, code, RuntimeLength)
}

func TestEncodeRuntimeWithArgsMatchesOpenZeppelin(t *testing.T) {
	args, err := encoding.Hex.Decode("0xdeadbeefcafe")
	require.NoError(t, err)

	code, err := EncodeRuntime(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), args)
	require.NoError(t, err)
	require.Equal(t, "0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3deadbeefcafe", encoding.Hex.EncodePrefixed(code))
}

func TestCreationCodes(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")

	plain, err := CreationCode(implementation)
	require.NoError(t, err)
	require.Equal(t, "0x3d602d80600a3d3981f3363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3", encoding.Hex.EncodePrefixed(plain))

	withArgs, err := CreationCodeWithImmutableArgs(implementation, []byte{0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe})
	require.NoError(t, err)
	require.Equal(t, "0x6100333d81600a3d39f3363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3deadbeefcafe", encoding.Hex.EncodePrefixed(withArgs))

	emptyArgs, err := CreationCodeWithImmutableArgs(implementation, nil)
	require.NoError(t, err)
	require.Equal(t, "0x61002d3d81600a3d39f3363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3", encoding.Hex.EncodePrefixed(emptyArgs))
	require.NotEqual(t, plain, emptyArgs)
}

func TestPredictDeterministicAddressMatchesOpenZeppelin(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	deployer := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")
	var salt [32]byte
	salt[31] = 42
	args, err := encoding.Hex.Decode("0xdeadbeefcafe")
	require.NoError(t, err)

	plain, err := PredictDeterministicAddress(implementation, salt, deployer)
	require.NoError(t, err)
	require.True(t, plain.Equal(types.MustNewAddressFromHex("0x43405e44F2E8eA6F9c5539e801190F865C76053e")))

	withArgs, err := PredictDeterministicAddressWithImmutableArgs(implementation, args, salt, deployer)
	require.NoError(t, err)
	require.True(t, withArgs.Equal(types.MustNewAddressFromHex("0xbEbae41fAb59f7188fD5946ae137743B5056612B")))

	emptyArgs, err := PredictDeterministicAddressWithImmutableArgs(implementation, nil, salt, deployer)
	require.NoError(t, err)
	require.True(t, emptyArgs.Equal(types.MustNewAddressFromHex("0x7976D61Fc6Dde428c73fAA5C80BE8AF98b3DC7EC")))
	require.False(t, emptyArgs.Equal(plain), "empty immutable args still use the other init code")
}

func TestEncodeRejectsInvalidInput(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	deployer := types.MustNewAddressFromHex("0x5fbdb2315678afecb367f032d93f642f64180aa3")

	_, err := EncodeRuntime(nil, nil)
	require.ErrorIs(t, err, ErrInvalidImplementation)
	_, err = EncodeRuntime(types.ZeroAddress(), nil)
	require.ErrorIs(t, err, ErrInvalidImplementation)
	_, err = EncodeRuntime(implementation, make([]byte, MaxArgsLength+1))
	require.ErrorIs(t, err, ErrArgsTooLong)
	code, err := EncodeRuntime(implementation, make([]byte, MaxArgsLength))
	require.NoError(t, err)
	require.Len(t, code, 24576)

	_, err = CreationCode(nil)
	require.EqualError(t, err, "eip1167: creationCode: eip1167: encodeRuntime: invalid implementation")
	_, err = CreationCodeWithImmutableArgs(implementation, make([]byte, MaxArgsLength+1))
	require.ErrorIs(t, err, ErrArgsTooLong)
	_, err = PredictDeterministicAddress(nil, [32]byte{}, deployer)
	require.ErrorIs(t, err, ErrInvalidImplementation)
	_, err = PredictDeterministicAddressWithImmutableArgs(types.ZeroAddress(), nil, [32]byte{}, deployer)
	require.ErrorIs(t, err, ErrInvalidImplementation)
}

func TestParseClone(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	plain, err := EncodeRuntime(implementation, nil)
	require.NoError(t, err)
	withArgs, err := EncodeRuntime(implementation, []byte{0x01, 0x02})
	require.NoError(t, err)

	got, args, ok := ParseClone(plain)
	require.True(t, ok)
	require.True(t, got.Equal(implementation))
	require.Empty(t, args)

	got, args, ok = ParseClone(withArgs)
	require.True(t, ok)
	require.True(t, got.Equal(implementation))
	require.Equal(t, []byte{0x01, 0x02}, args)
	withArgs[len(withArgs)-1] = 0xff
	require.Equal(t, []byte{0x01, 0x02}, args, "args must not alias the code")

	badSuffix := append([]byte{}, plain...)
	badSuffix[44] = 0x00
	badPrefix := append([]byte{}, plain...)
	badPrefix[0] = 0x00
	for _, code := range [][]byte{nil, plain[:44], badPrefix, badSuffix, {0xef, 0x01, 0x00}} {
		got, args, ok := ParseClone(code)
		require.False(t, ok)
		require.Nil(t, got)
		require.Nil(t, args)
	}
}
