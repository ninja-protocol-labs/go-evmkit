package erc4906

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractMetadataUpdates(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	other := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	metadataTopic, err := types.NewHashFromHex("0xf8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7")
	require.NoError(t, err)
	transferTopic, err := types.NewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	require.NoError(t, err)
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	big7, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000007")
	require.NoError(t, err)

	updates, err := ExtractMetadataUpdates([]core.Log{
		{Address: token, Topics: []types.Hash{*transferTopic, *metadataTopic, *metadataTopic, *metadataTopic}},
		{Address: token, Topics: []types.Hash{*metadataTopic}, Data: one},
		{Address: token},
		{Address: token, Topics: []types.Hash{{}}},
		{Address: other, Topics: []types.Hash{*metadataTopic, *metadataTopic}, Data: one},
		{Address: other, Topics: []types.Hash{*metadataTopic}, Data: big7},
	})
	require.NoError(t, err)
	require.Len(t, updates, 2, "a Transfer, an indexed look-alike and topic-less logs are skipped")
	require.True(t, updates[0].Contract.Equal(token))
	require.Equal(t, int64(1), updates[0].TokenID.Int64())
	require.True(t, updates[1].Contract.Equal(other))
	require.Equal(t, int64(7), updates[1].TokenID.Int64())

	none, err := ExtractMetadataUpdates(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractMetadataUpdates([]core.Log{{Address: token, Topics: []types.Hash{*metadataTopic}, Data: one[:31]}})
	require.ErrorContains(t, err, "erc4906: extractMetadataUpdates: logs[0]: ")
}

func TestExtractBatchMetadataUpdates(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	batchTopic, err := types.NewHashFromHex("0x6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c")
	require.NoError(t, err)
	metadataTopic, err := types.NewHashFromHex("0xf8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7")
	require.NoError(t, err)
	everything, err := encoding.Hex.Decode("0x" +
		"0000000000000000000000000000000000000000000000000000000000000000" +
		"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
	require.NoError(t, err)
	ranged, err := encoding.Hex.Decode("0x" +
		"000000000000000000000000000000000000000000000000000000000000000a" +
		"0000000000000000000000000000000000000000000000000000000000000014")
	require.NoError(t, err)

	updates, err := ExtractBatchMetadataUpdates([]core.Log{
		{Address: token, Topics: []types.Hash{*batchTopic}, Data: everything},
		{Address: token, Topics: []types.Hash{*metadataTopic}, Data: ranged[:32]},
		{Address: token, Topics: []types.Hash{*batchTopic}, Data: ranged},
	})
	require.NoError(t, err)
	require.Len(t, updates, 2)
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	require.Zero(t, updates[0].FromTokenID.Sign())
	require.Zero(t, maxUint.Cmp(updates[0].ToTokenID))
	require.True(t, updates[0].Contains(maxUint))
	require.Equal(t, int64(10), updates[1].FromTokenID.Int64())
	require.Equal(t, int64(20), updates[1].ToTokenID.Int64())
	require.True(t, updates[1].Contract.Equal(token))

	metadataOnly, err := ExtractMetadataUpdates([]core.Log{{Address: token, Topics: []types.Hash{*batchTopic}, Data: ranged}})
	require.NoError(t, err)
	require.Empty(t, metadataOnly, "the two extractors never pick up each other's logs")

	_, err = ExtractBatchMetadataUpdates([]core.Log{{Address: token, Topics: []types.Hash{*batchTopic}, Data: ranged[:63]}})
	require.ErrorContains(t, err, "erc4906: extractBatchMetadataUpdates: logs[0]: ")
}
