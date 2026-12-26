package link

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractTransfers(t *testing.T) {
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	from := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	topic0, ok := transferEvent.Topic0()
	require.True(t, ok)
	erc20Topic0 := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")

	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Bytes), big.NewInt(7), []byte{0xca, 0xfe})
	require.NoError(t, err)
	value, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(7))
	require.NoError(t, err)

	logs := []core.Log{
		{
			Address: token,
			Topics:  []types.Hash{*erc20Topic0, *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())},
			Data:    value,
		},
		{
			Address: token,
			Topics:  []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())},
			Data:    data,
		},
		{Address: token},
		{
			Address: token,
			Topics:  []types.Hash{*types.NewHashFromBytes(topic0[:]), *types.NewHashFromBytes(from.Bytes())},
			Data:    data,
		},
	}

	transfers, err := ExtractTransfers(logs)
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.Equal(t, *NewTransferEvent(token, from, to, big.NewInt(7), []byte{0xca, 0xfe}), transfers[0])

	none, err := ExtractTransfers(nil)
	require.NoError(t, err)
	require.Empty(t, none)
}

func TestExtractTransfersRejectsMalformedData(t *testing.T) {
	token := types.MustNewAddressFromHex("0xE4aB69C077896252FAFBD49EFD26B5D171A32410")
	topic0, ok := transferEvent.Topic0()
	require.True(t, ok)

	_, err := ExtractTransfers([]core.Log{{
		Address: token,
		Topics:  []types.Hash{*types.NewHashFromBytes(topic0[:]), {}, {}},
		Data:    []byte{0x01},
	}})
	require.ErrorContains(t, err, "link: extractTransfers: logs[0]: ")
}
