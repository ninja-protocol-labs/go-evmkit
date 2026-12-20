package erc7575

import (
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectorsAndEventTopic(t *testing.T) {
	require.Equal(t, "0xa8d5fd65", shareFn.Selector().String())
	require.Equal(t, "0xf815c03d", vaultFn.Selector().String())
	topic0, ok := vaultUpdateEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xd8c6b8f6ca4977137bd0c05f8e49099e0bbbefe5ed3010bf828a76dbab958313", topic0.String())
	require.Equal(t, 2, vaultUpdateEvent.TopicCount())
}

func TestInterfaceIDs(t *testing.T) {
	vaultID := erc165.NewInterfaceID(
		abi.NewFunction("asset", nil, nil).Selector(),
		abi.NewFunction("totalAssets", nil, nil).Selector(),
		abi.NewFunction("convertToShares", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("convertToAssets", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("maxDeposit", abi.NewTypes(abi.Address), nil).Selector(),
		abi.NewFunction("previewDeposit", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("deposit", abi.NewTypes(abi.Uint256, abi.Address), nil).Selector(),
		abi.NewFunction("maxMint", abi.NewTypes(abi.Address), nil).Selector(),
		abi.NewFunction("previewMint", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("mint", abi.NewTypes(abi.Uint256, abi.Address), nil).Selector(),
		abi.NewFunction("maxWithdraw", abi.NewTypes(abi.Address), nil).Selector(),
		abi.NewFunction("previewWithdraw", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("withdraw", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), nil).Selector(),
		abi.NewFunction("maxRedeem", abi.NewTypes(abi.Address), nil).Selector(),
		abi.NewFunction("previewRedeem", abi.NewTypes(abi.Uint256), nil).Selector(),
		abi.NewFunction("redeem", abi.NewTypes(abi.Uint256, abi.Address, abi.Address), nil).Selector(),
		shareFn.Selector(),
	)
	require.Equal(t, InterfaceID, vaultID)
	require.Equal(t, ShareInterfaceID, erc165.NewInterfaceID(vaultFn.Selector()))
}

func TestEncodeShareAndVault(t *testing.T) {
	require.Equal(t, "0xa8d5fd65", encoding.Hex.EncodePrefixed(EncodeShare()))

	got, err := EncodeVault(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"))
	require.NoError(t, err)
	require.Equal(t, "0xf815c03d0000000000000000000000001111111111111111111111111111111111111111", encoding.Hex.EncodePrefixed(got))

	_, err = EncodeVault(nil)
	require.Error(t, err)
}

func TestDecodeShareAndVault(t *testing.T) {
	word, err := encoding.Hex.Decode("0x0000000000000000000000002222222222222222222222222222222222222222")
	require.NoError(t, err)
	want := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	share, err := DecodeShare(word)
	require.NoError(t, err)
	require.True(t, share.Equal(want))

	vault, err := DecodeVault(word)
	require.NoError(t, err)
	require.True(t, vault.Equal(want))

	for _, data := range [][]byte{nil, {0x01}, make([]byte, 31)} {
		_, err = DecodeShare(data)
		require.Error(t, err)
		_, err = DecodeVault(data)
		require.Error(t, err)
	}
}
