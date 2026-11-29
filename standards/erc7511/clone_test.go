package erc7511

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1167"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeRuntimeMatchesSpec(t *testing.T) {
	code, err := EncodeRuntime(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"))
	require.NoError(t, err)
	require.Equal(t, "0x365f5f375f5f365f73bebebebebebebebebebebebebebebebebebebebe5af43d5f5f3e5f3d91602a57fd5bf3", encoding.Hex.EncodePrefixed(code))
	require.Len(t, code, RuntimeLength)
}

func TestCreationCodeMatchesSpec(t *testing.T) {
	code, err := CreationCode(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"))
	require.NoError(t, err)
	require.Equal(t, "0x602c8060095f395ff3365f5f375f5f365f73bebebebebebebebebebebebebebebebebebebebe5af43d5f5f3e5f3d91602a57fd5bf3", encoding.Hex.EncodePrefixed(code))
	require.Len(t, code, CreationLength)
}

func TestPredictDeterministicAddressMatchesCreate2(t *testing.T) {
	var salt [32]byte
	salt[31] = 7

	got, err := PredictDeterministicAddress(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), salt, types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C"))
	require.NoError(t, err)
	require.True(t, got.Equal(types.MustNewAddressFromHex("0xbF92ac9da5209A31044A7306b4Cd92C8231A0D82")))
}

func TestEncodeRejectsInvalidImplementation(t *testing.T) {
	deployer := types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C")

	_, err := EncodeRuntime(nil)
	require.ErrorIs(t, err, ErrInvalidImplementation)
	_, err = EncodeRuntime(types.ZeroAddress())
	require.ErrorIs(t, err, ErrInvalidImplementation)
	_, err = CreationCode(nil)
	require.EqualError(t, err, "erc7511: creationCode: erc7511: encodeRuntime: invalid implementation")
	_, err = PredictDeterministicAddress(types.ZeroAddress(), [32]byte{}, deployer)
	require.ErrorIs(t, err, ErrInvalidImplementation)
}

func TestParseClone(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	code, err := EncodeRuntime(implementation)
	require.NoError(t, err)

	got, ok := ParseClone(code)
	require.True(t, ok)
	require.True(t, got.Equal(implementation))

	eip1167Code, err := eip1167.EncodeRuntime(implementation, nil)
	require.NoError(t, err)
	badPrefix := append([]byte{}, code...)
	badPrefix[1] = 0x3d
	badSuffix := append([]byte{}, code...)
	badSuffix[RuntimeLength-1] = 0x00
	for _, bad := range [][]byte{nil, code[:RuntimeLength-1], append(append([]byte{}, code...), 0x00), badPrefix, badSuffix, eip1167Code} {
		got, ok := ParseClone(bad)
		require.False(t, ok)
		require.Nil(t, got)
	}
}

func TestEIP1167ParserRejectsERC7511(t *testing.T) {
	code, err := EncodeRuntime(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"))
	require.NoError(t, err)

	got, args, ok := eip1167.ParseClone(code)
	require.False(t, ok, "the two proxies share no bytes past CALLDATASIZE, so neither parser accepts the other")
	require.Nil(t, got)
	require.Nil(t, args)
}
