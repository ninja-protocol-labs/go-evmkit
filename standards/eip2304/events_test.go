package eip2304

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractAddressChanges(t *testing.T) {
	resolver := types.MustNewAddressFromHex("0xe7f1725E7734CE288F8367e1Bb143E90bb3F0512")
	node := types.MustNewHashFromHex("0x93cdeb708b7545dc668eb9280176169d1c33cfd8ed6f04690a0bcc88a93fc4ae")
	topic0 := types.MustNewHashFromHex("0x65412581168e88a1e60c6459d7f44ae83ad0832e670826c05a4e2476b57af752")
	bitcoinData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000040000000000000000000000000000000000000000000000000000000000000001976a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac00000000000000")
	require.NoError(t, err)
	ethereumData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000003c00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000014314159265dd8dbb310642f98f50c066173c1259b000000000000000000000000")
	require.NoError(t, err)
	addrChangedData, err := encoding.Hex.Decode("0x000000000000000000000000314159265dd8dbb310642f98f50c066173c1259b")
	require.NoError(t, err)
	logs := []core.Log{
		{Address: resolver, Topics: []types.Hash{*topic0, *node}, Data: bitcoinData},
		{Address: resolver, Topics: []types.Hash{*topic0, *node}, Data: ethereumData},
		{Address: resolver, Topics: []types.Hash{*types.MustNewHashFromHex("0x52d7d861f09ab3d26239d492e8968629f95e9e318cf0b73bfddc441522a15fd2"), *node}, Data: addrChangedData},
		{Address: resolver, Topics: []types.Hash{*topic0}, Data: bitcoinData},
		{Address: resolver},
		{Address: resolver, Topics: []types.Hash{{}}},
	}

	events, err := ExtractAddressChanges(logs)
	require.NoError(t, err)
	script, err := encoding.Hex.Decode("0x76a91462e907b15cbf27d5425399ebf6f0fb50ebb88f1888ac")
	require.NoError(t, err)
	eth, err := encoding.Hex.Decode("0x314159265dd8dbb310642f98f50c066173c1259b")
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.True(t, events[0].Contract.Equal(resolver))
	require.True(t, events[0].Node.Equal(node))
	require.Zero(t, events[0].CoinType.Cmp(big.NewInt(0)))
	require.Equal(t, script, events[0].NewAddress)
	require.True(t, events[1].Contract.Equal(resolver))
	require.True(t, events[1].Node.Equal(node))
	require.Zero(t, events[1].CoinType.Cmp(big.NewInt(60)))
	require.Equal(t, eth, events[1].NewAddress)

	huge, err := encoding.Hex.Decode("0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff00000000000000000000000000000000000000000000000000000000000000400000000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	events, err = ExtractAddressChanges([]core.Log{{Address: resolver, Topics: []types.Hash{*topic0, *node}, Data: huge}})
	require.NoError(t, err)
	require.Zero(t, events[0].CoinType.Cmp(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))))
	require.Empty(t, events[0].NewAddress)

	_, err = ExtractAddressChanges([]core.Log{{Address: resolver, Topics: []types.Hash{*topic0, *node}, Data: bitcoinData[:64]}})
	require.ErrorContains(t, err, "eip2304: extractAddressChanges: logs[0]: ")

	none, err := ExtractAddressChanges(nil)
	require.NoError(t, err)
	require.Empty(t, none)
}
