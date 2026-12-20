package eip634

import (
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndInterfaceID(t *testing.T) {
	require.Equal(t, "text(bytes32,string)", textFn.Signature())
	require.Equal(t, "0x59d1d43c", textFn.Selector().String())
	require.Equal(t, "0x59d1d43c", TextInterfaceID.String())
	require.Equal(t, erc165.NewInterfaceID(textFn.Selector()), TextInterfaceID)
}

func TestEncodeText(t *testing.T) {
	vitalik := types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835")
	eth := types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")

	url, err := EncodeText(vitalik, "url")
	require.NoError(t, err)
	require.Equal(t, "0x59d1d43cee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a534758350000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000375726c0000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(url))
	twitter, err := EncodeText(vitalik, KeyTwitter)
	require.NoError(t, err)
	require.Equal(t, "0x59d1d43cee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a534758350000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000000b636f6d2e74776974746572000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(twitter))
	empty, err := EncodeText(vitalik, "")
	require.NoError(t, err)
	require.Equal(t, "0x59d1d43cee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a5347583500000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(empty))
	greek, err := EncodeText(eth, "ξ")
	require.NoError(t, err)
	require.Equal(t, "0x59d1d43c93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000002cebe000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(greek))

	_, err = EncodeText(nil, "url")
	require.EqualError(t, err, "eip634: encodeText: node is nil")
}

func TestDecodeText(t *testing.T) {
	avatar, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a68747470733a2f2f6575632e6c692f766974616c696b2e657468000000000000")
	require.NoError(t, err)
	text, err := DecodeText(avatar)
	require.NoError(t, err)
	require.Equal(t, "https://euc.li/vitalik.eth", text)

	unset, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	text, err = DecodeText(unset)
	require.NoError(t, err)
	require.Empty(t, text)

	for _, data := range [][]byte{nil, {}, avatar[:31], avatar[:64], unset[:32]} {
		_, err = DecodeText(data)
		require.ErrorContains(t, err, "eip634: decodeText: ")
	}
}
