package lido

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractSubmitted(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	sender := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	referral := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	topic0 := types.MustNewHashFromHex("0x96a25c8ce0baabc1fdefd93e9ed25d8e092a3332f3aa9a41722b5697231d1d1a")
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Address), big.NewInt(1_000_000_000_000_000), referral)
	require.NoError(t, err)

	logs := []core.Log{
		{Address: steth},
		{Address: steth, Topics: []types.Hash{*topic0, *types.NewHashFromBytes(sender.Bytes())}, Data: data},
		{Address: steth, Topics: []types.Hash{*topic0}, Data: data},
		{Address: steth, Topics: []types.Hash{*types.MustNewHashFromHex("0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb"), *types.NewHashFromBytes(sender.Bytes())}, Data: data},
	}

	events, err := ExtractSubmitted(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewSubmittedEvent(steth, sender, big.NewInt(1_000_000_000_000_000), referral), events[0])

	none, err := ExtractSubmitted(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractSubmitted([]core.Log{{Address: steth, Topics: []types.Hash{*topic0, {}}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "lido: extractSubmitted: logs[0]: ")
}

func TestExtractTransferShares(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	from := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")
	topic0 := types.MustNewHashFromHex("0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb")
	erc20Topic0 := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	data, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(797949761936416))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: steth, Topics: []types.Hash{*erc20Topic0, *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: data},
		{Address: steth, Topics: []types.Hash{*topic0, *types.NewHashFromBytes(from.Bytes()), *types.NewHashFromBytes(to.Bytes())}, Data: data},
		{Address: steth, Topics: []types.Hash{*topic0, *types.NewHashFromBytes(from.Bytes())}, Data: data},
	}

	events, err := ExtractTransferShares(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewTransferSharesEvent(steth, from, to, big.NewInt(797949761936416)), events[0])

	_, err = ExtractTransferShares([]core.Log{{Address: steth, Topics: []types.Hash{*topic0, {}, {}}, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "lido: extractTransferShares: logs[0]: ")
}

func TestExtractTokenRebased(t *testing.T) {
	steth := types.MustNewAddressFromHex("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")
	topic0 := types.MustNewHashFromHex("0xff08c3ef606d198e316ef5b822193c489965899eb4e3c248cea1a4626c3eda50")
	timestamp, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1766923223))
	require.NoError(t, err)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(86400), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: steth, Topics: []types.Hash{*topic0, *types.NewHashFromBytes(timestamp)}, Data: data},
		{Address: steth, Topics: []types.Hash{*topic0}, Data: data},
	}

	events, err := ExtractTokenRebased(logs)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, *NewTokenRebasedEvent(steth, big.NewInt(1766923223), big.NewInt(86400), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(6), big.NewInt(7)), events[0])

	_, err = ExtractTokenRebased([]core.Log{{Address: steth, Topics: []types.Hash{*topic0, {}}, Data: data[:64]}})
	require.ErrorContains(t, err, "lido: extractTokenRebased: logs[0]: ")
}
