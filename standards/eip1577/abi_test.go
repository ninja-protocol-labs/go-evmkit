package eip1577

import (
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorAndInterfaceID(t *testing.T) {
	require.Equal(t, "contenthash(bytes32)", contenthashFn.Signature())
	require.Equal(t, "0xbc1c58d1", contenthashFn.Selector().String())
	require.Equal(t, "0xbc1c58d1", ContenthashInterfaceID.String())
	require.Equal(t, erc165.NewInterfaceID(contenthashFn.Selector()), ContenthashInterfaceID)
}

func TestEncodeContenthash(t *testing.T) {
	calldata, err := EncodeContenthash(types.MustNewHashFromHex("0xee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835"))
	require.NoError(t, err)
	require.Equal(t, "0xbc1c58d1ee6c4522aab0003e8d14cd40a6af439055fd2577951148c14b6cea9a53475835", encoding.Hex.EncodePrefixed(calldata))

	_, err = EncodeContenthash(nil)
	require.EqualError(t, err, "eip1577: encodeContenthash: node is nil")
}

func TestDecodeContenthash(t *testing.T) {
	vitalik, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000026e301017012207fabe64745b67ef4ac6c186489bbece85baa91c991ec2bb4ebf41b8adaafcdd20000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	contenthash, err := DecodeContenthash(vitalik)
	require.NoError(t, err)
	require.Equal(t, "e301017012207fabe64745b67ef4ac6c186489bbece85baa91c991ec2bb4ebf41b8adaafcdd2", encoding.Hex.Encode(contenthash))

	unset, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	contenthash, err = DecodeContenthash(unset)
	require.NoError(t, err)
	require.Empty(t, contenthash)

	for _, data := range [][]byte{nil, {}, vitalik[:31], vitalik[:64], unset[:32]} {
		_, err = DecodeContenthash(data)
		require.ErrorContains(t, err, "eip1577: decodeContenthash: ")
	}
}
