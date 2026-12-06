package eip205

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndInterfaceID(t *testing.T) {
	require.Equal(t, "ABI(bytes32,uint256)", abiFn.Signature())
	require.Equal(t, "0x2203ab56", abiFn.Selector().String())
	require.Equal(t, "0x2203ab56", encoding.Hex.EncodePrefixed(ABIInterfaceID[:]))
	require.Equal(t, [4]byte(abiFn.Selector()), ABIInterfaceID)
}

func TestEncodeABI(t *testing.T) {
	calldata, err := EncodeABI(types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835"), ContentTypeJSON|ContentTypeCBOR)
	require.NoError(t, err)
	require.Equal(t, "0x2203ab56ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a534758350000000000000000000000000000000000000000000000000000000000000005", encoding.Hex.EncodePrefixed(calldata))

	calldata, err = EncodeABI(types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835"), ^uint64(0))
	require.NoError(t, err)
	require.Equal(t, "0x2203ab56ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835000000000000000000000000000000000000000000000000ffffffffffffffff", encoding.Hex.EncodePrefixed(calldata))

	_, err = EncodeABI(nil, ContentTypeJSON)
	require.EqualError(t, err, "eip205: encodeABI: node is nil")
}

func TestDecodeABI(t *testing.T) {
	cbor, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000005d9010081a0000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	contentType, data, err := DecodeABI(cbor)
	require.NoError(t, err)
	require.Equal(t, big.NewInt(4), contentType)
	require.Equal(t, "d9010081a0", encoding.Hex.Encode(data))

	none, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	contentType, data, err = DecodeABI(none)
	require.NoError(t, err)
	require.Zero(t, contentType.Sign())
	require.Empty(t, data)

	huge, err := encoding.Hex.Decode("0x800000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	contentType, _, err = DecodeABI(huge)
	require.NoError(t, err)
	require.Equal(t, 256, contentType.BitLen())

	for _, data := range [][]byte{nil, {}, cbor[:32], cbor[:64], cbor[:95], none[:64]} {
		contentType, encoded, err := DecodeABI(data)
		require.ErrorContains(t, err, "eip205: decodeABI: ")
		require.Nil(t, contentType)
		require.Nil(t, encoded)
	}
}
