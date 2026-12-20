package erc2309

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractConsecutiveTransfers(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	other := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	consecutiveTopic := types.MustNewHashFromHex("0xdeaa91b6123d068f5821d0fb0678463d1a8a6079fe8af5de3ce5e896dcf9133d")
	transferTopic := types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	fromID := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000064")
	zeroWord := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000")
	holderWord := types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000000000b0b0")
	toID, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000068")
	require.NoError(t, err)

	transfers, err := ExtractConsecutiveTransfers([]core.Log{
		{Address: token, Topics: []types.Hash{*transferTopic, *zeroWord, *holderWord, *fromID}},
		{Address: token, Topics: []types.Hash{*consecutiveTopic, *fromID, *zeroWord, *holderWord}, Data: toID},
		{Address: token, Topics: []types.Hash{*consecutiveTopic, *fromID, *zeroWord}, Data: toID},
		{Address: token},
		{Address: token, Topics: []types.Hash{{}}},
		{Address: other, Topics: []types.Hash{*consecutiveTopic, *fromID, *holderWord, *zeroWord}, Data: toID},
	})
	require.NoError(t, err)
	require.Len(t, transfers, 2, "a Transfer, a three-topic look-alike and topic-less logs are skipped")
	require.True(t, transfers[0].Contract.Equal(token))
	require.Equal(t, int64(100), transfers[0].FromTokenID.Int64())
	require.Equal(t, int64(104), transfers[0].ToTokenID.Int64())
	require.True(t, transfers[0].From.IsZero())
	require.Equal(t, "0x000000000000000000000000000000000000b0b0", transfers[0].To.String())
	require.True(t, transfers[0].IsMint())
	require.True(t, transfers[1].Contract.Equal(other))
	require.True(t, transfers[1].IsBurn())

	none, err := ExtractConsecutiveTransfers(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractConsecutiveTransfers([]core.Log{{Address: token, Topics: []types.Hash{*consecutiveTopic, *fromID, *zeroWord, *holderWord}, Data: toID[:31]}})
	require.ErrorContains(t, err, "erc2309: extractConsecutiveTransfers: logs[0]: ")
}

func TestExtractConsecutiveTransfersFromRealMainnetMint(t *testing.T) {
	token := types.MustNewAddressFromHex("0x38930aae699c4cd99d1d794df9db41111b13092b")
	ownershipTopics := []types.Hash{
		*types.MustNewHashFromHex("0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
		*types.MustNewHashFromHex("0x000000000000000000000000538c4f2afa012911851dadf0655cb61377e7a8eb"),
	}
	consecutiveTopics := []types.Hash{
		*types.MustNewHashFromHex("0xdeaa91b6123d068f5821d0fb0678463d1a8a6079fe8af5de3ce5e896dcf9133d"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000001"),
		*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
		*types.MustNewHashFromHex("0x0000000000000000000000004e142fe48c71092e78be1f1082fa8ce0cb15c354"),
	}
	data, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000003e8")
	require.NoError(t, err)

	transfers, err := ExtractConsecutiveTransfers([]core.Log{
		{Address: token, Topics: ownershipTopics},
		{Address: token, Topics: consecutiveTopics, Data: data},
	})
	require.NoError(t, err)
	require.Len(t, transfers, 1)
	require.True(t, transfers[0].Contract.Equal(token))
	require.Equal(t, int64(1), transfers[0].FromTokenID.Int64())
	require.Equal(t, int64(1000), transfers[0].ToTokenID.Int64())
	require.True(t, transfers[0].IsMint())
	require.Equal(t, "0x4e142fe48C71092E78Be1F1082fa8cE0cB15C354", transfers[0].To.String())
	require.Equal(t, "1000", transfers[0].Count().String())
	require.True(t, transfers[0].Contains(big.NewInt(1000)))
	require.False(t, transfers[0].Contains(big.NewInt(1001)))

	expanded, err := transfers[0].Expand(5000)
	require.NoError(t, err)
	require.Len(t, expanded, 1000)
	require.Equal(t, int64(1), expanded[0].TokenId.Int64())
	require.Equal(t, int64(1000), expanded[999].TokenId.Int64())
	require.True(t, expanded[999].To.Equal(transfers[0].To))
}
