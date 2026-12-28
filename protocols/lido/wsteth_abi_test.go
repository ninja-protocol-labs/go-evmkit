package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestWstETHEncodersMatchCast(t *testing.T) {
	wrap, err := EncodeWrap(big.NewInt(1000))
	require.NoError(t, err)
	unwrap, err := EncodeUnwrap(big.NewInt(1000))
	require.NoError(t, err)
	byStETH, err := EncodeGetWstETHByStETH(big.NewInt(1000))
	require.NoError(t, err)
	byWstETH, err := EncodeGetStETHByWstETH(big.NewInt(1000))
	require.NoError(t, err)

	for _, tc := range []struct {
		got  []byte
		want string
	}{
		{wrap, "0xea598cb000000000000000000000000000000000000000000000000000000000000003e8"},
		{unwrap, "0xde0e9a3e00000000000000000000000000000000000000000000000000000000000003e8"},
		{byStETH, "0xb0e3890000000000000000000000000000000000000000000000000000000000000003e8"},
		{byWstETH, "0xbb2952fc00000000000000000000000000000000000000000000000000000000000003e8"},
		{EncodeStEthPerToken(), "0x035faf82"},
		{EncodeTokensPerStEth(), "0x9576a0c8"},
		{EncodeStETH(), "0xc1fe3e48"},
	} {
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
	}
}

func TestWstETHEncodersRejectOutOfRangeAmounts(t *testing.T) {
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	_, err := EncodeWrap(tooBig)
	require.ErrorContains(t, err, "lido: encodeWrap: ")
	_, err = EncodeUnwrap(big.NewInt(-1))
	require.ErrorContains(t, err, "lido: encodeUnwrap: ")
	_, err = EncodeGetWstETHByStETH(tooBig)
	require.ErrorContains(t, err, "lido: encodeGetWstETHByStETH: ")
	_, err = EncodeGetStETHByWstETH(tooBig)
	require.ErrorContains(t, err, "lido: encodeGetStETHByWstETH: ")
}

func TestWstETHDecoders(t *testing.T) {
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1253211727983050187))
	require.NoError(t, err)

	for name, decode := range map[string]func([]byte) (*big.Int, error){
		"decodeWrap":             DecodeWrap,
		"decodeUnwrap":           DecodeUnwrap,
		"decodeGetWstETHByStETH": DecodeGetWstETHByStETH,
		"decodeGetStETHByWstETH": DecodeGetStETHByWstETH,
		"decodeStEthPerToken":    DecodeStEthPerToken,
		"decodeTokensPerStEth":   DecodeTokensPerStEth,
	} {
		got, err := decode(word)
		require.NoError(t, err, name)
		require.Equal(t, "1253211727983050187", got.String(), name)

		for _, bad := range [][]byte{nil, {0x01}, word[:31]} {
			got, err = decode(bad)
			require.Nil(t, got, name)
			require.ErrorContains(t, err, "lido: "+name+": ", name)
		}
	}

	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	stethWord, err := abi.Pack(abi.NewTypes(abi.Address), steth)
	require.NoError(t, err)
	got, err := DecodeStETH(stethWord)
	require.NoError(t, err)
	require.True(t, got.Equal(steth))
	got, err = DecodeStETH(append([]byte{0x01}, stethWord[1:]...))
	require.Nil(t, got)
	require.ErrorContains(t, err, "lido: decodeStETH: ")
}
