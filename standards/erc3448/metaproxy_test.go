package erc3448

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeRuntimeMatchesTheReferenceFactory(t *testing.T) {
	target := types.MustNewAddressFromHex("0x5FbDB2315678afecb367f032d93F642f64180aa3")
	cases := []struct {
		name     string
		metadata string
		code     string
	}{
		{"createFromBytes abi.encode(a, b, [1,2,3])", "0x000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000c0ffe00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000003000000000000000000000000000000000000000000000000000000000000000100000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000003", "0x363d3d373d3d3d3d60368038038091363936013d735fbdb2315678afecb367f032d93f642f64180aa35af43d3d93803e603457fd5bf3000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000c0ffe0000000000000000000000000000000000000000000000000000000000000060000000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000300000000000000000000000000000000000000000000000000000000000000e0"},
		{"createFromCalldata(a, b, [])", "0x000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000c0ffe00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000000", "0x363d3d373d3d3d3d60368038038091363936013d735fbdb2315678afecb367f032d93f642f64180aa35af43d3d93803e603457fd5bf3000000000000000000000000111111111111111111111111111111111111111100000000000000000000000000000000000000000000000000000000000c0ffe000000000000000000000000000000000000000000000000000000000000006000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			metadata, err := encoding.Hex.Decode(tc.metadata)
			require.NoError(t, err)
			code, err := EncodeRuntime(target, metadata)
			require.NoError(t, err)
			require.Equal(t, tc.code, encoding.Hex.EncodePrefixed(code))

			gotTarget, gotMetadata, ok := ParseMetaProxy(code)
			require.True(t, ok)
			require.True(t, gotTarget.Equal(target))
			require.Equal(t, metadata, gotMetadata)
		})
	}
}

func TestEncodeRuntimeMatchesTheSpecTemplate(t *testing.T) {
	code, err := EncodeRuntime(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe"), nil)
	require.NoError(t, err)
	require.Equal(t, "0x363d3d373d3d3d3d60368038038091363936013d73bebebebebebebebebebebebebebebebebebebebe5af43d3d93803e603457fd5bf30000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(code))
	require.Len(t, code, RuntimeLength+32)
}

func TestCreationCodeAndPrediction(t *testing.T) {
	target := types.MustNewAddressFromHex("0x5FbDB2315678afecb367f032d93F642f64180aa3")
	code, err := CreationCode(target, []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	require.Equal(t, "0x600b380380600b3d393df3363d3d373d3d3d3d60368038038091363936013d735fbdb2315678afecb367f032d93f642f64180aa35af43d3d93803e603457fd5bf3deadbeef0000000000000000000000000000000000000000000000000000000000000004", encoding.Hex.EncodePrefixed(code))

	var salt [32]byte
	big.NewInt(0x6551).FillBytes(salt[:])
	a, err := PredictDeterministicAddress(target, []byte{0xde, 0xad, 0xbe, 0xef}, salt, types.MustNewAddressFromHex("0x4e59b44847b379578588920cA78FbF26c0B4956C"))
	require.NoError(t, err)
	require.Equal(t, "0xa2D67e9836eaab2Cb7cb39a6405A543B5703D6F3", a.String())
}

func TestEncodeRejectsInvalidInput(t *testing.T) {
	target := types.MustNewAddressFromHex("0x5FbDB2315678afecb367f032d93F642f64180aa3")
	_, err := EncodeRuntime(new(types.Address), nil)
	require.ErrorIs(t, err, ErrInvalidTarget)
	_, err = EncodeRuntime(target, make([]byte, MaxMetadataLength+1))
	require.ErrorIs(t, err, ErrMetadataTooLong)
	code, err := EncodeRuntime(target, make([]byte, MaxMetadataLength))
	require.NoError(t, err)
	require.Len(t, code, 24576)
	_, err = CreationCode(new(types.Address), nil)
	require.ErrorIs(t, err, ErrInvalidTarget)
	_, err = PredictDeterministicAddress(target, make([]byte, MaxMetadataLength+1), [32]byte{}, target)
	require.ErrorIs(t, err, ErrMetadataTooLong)
	_, err = EncodeRuntime(nil, nil)
	require.ErrorIs(t, err, ErrInvalidTarget)
	predicted, err := PredictDeterministicAddress(nil, nil, [32]byte{}, target)
	require.ErrorIs(t, err, ErrInvalidTarget)
	require.Nil(t, predicted)
	predicted, err = PredictDeterministicAddress(target, nil, [32]byte{}, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc3448: predictDeterministicAddress: invalid request: deployer is nil")
	require.Nil(t, predicted)
}

func TestParseMetaProxyRejectsOtherCode(t *testing.T) {
	code, err := EncodeRuntime(types.MustNewAddressFromHex("0x5FbDB2315678afecb367f032d93F642f64180aa3"), []byte{0xde, 0xad})
	require.NoError(t, err)
	wrongLength := append([]byte{}, code...)
	wrongLength[len(wrongLength)-1] = 0x03
	highLength := append([]byte{}, code...)
	highLength[len(highLength)-32] = 0x01
	broken := append([]byte{}, code...)
	broken[45] = 0x00
	clone, err := encoding.Hex.Decode("0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3")
	require.NoError(t, err)

	cases := []struct {
		name string
		code []byte
	}{
		{"empty", nil},
		{"no length word", code[:RuntimeLength]},
		{"length word mismatch", wrongLength},
		{"huge length word", highLength},
		{"extra trailing byte", append(append([]byte{}, code...), 0x00)},
		{"broken suffix", broken},
		{"eip-1167 clone", clone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target, metadata, ok := ParseMetaProxy(tc.code)
			require.False(t, ok)
			require.Nil(t, target)
			require.Nil(t, metadata)
		})
	}
}
