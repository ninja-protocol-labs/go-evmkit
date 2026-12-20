package erc5192

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractLocksAndUnlocks(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	other := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	lockedTopic, err := types.NewHashFromHex("0x032bc66be43dbccb7487781d168eb7bda224628a3b2c3388bdf69b532a3a1611")
	require.NoError(t, err)
	unlockedTopic, err := types.NewHashFromHex("0xf27b6ce5b2f5e68ddb2fd95a8a909d4ecf1daaac270935fff052feacb24f1842")
	require.NoError(t, err)
	transferTopic, err := types.NewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")
	require.NoError(t, err)
	one, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	two, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: token, Topics: []types.Hash{*transferTopic, *transferTopic, *transferTopic, *transferTopic}},
		{Address: token, Topics: []types.Hash{*lockedTopic}, Data: one},
		{Address: token, Topics: []types.Hash{*unlockedTopic}, Data: two},
		{Address: token, Topics: []types.Hash{*lockedTopic, *lockedTopic}, Data: two},
		{Address: token},
		{Address: token, Topics: []types.Hash{{}}},
		{Address: other, Topics: []types.Hash{*lockedTopic}, Data: two},
	}

	locks, err := ExtractLocks(logs)
	require.NoError(t, err)
	require.Len(t, locks, 2, "Unlocked, Transfer, an indexed look-alike and topic-less logs are skipped")
	require.True(t, locks[0].Contract.Equal(token))
	require.Equal(t, int64(1), locks[0].TokenID.Int64())
	require.True(t, locks[1].Contract.Equal(other))
	require.Equal(t, int64(2), locks[1].TokenID.Int64())

	unlocks, err := ExtractUnlocks(logs)
	require.NoError(t, err)
	require.Len(t, unlocks, 1)
	require.True(t, unlocks[0].Contract.Equal(token))
	require.Equal(t, int64(2), unlocks[0].TokenID.Int64())

	none, err := ExtractLocks(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractLocks([]core.Log{{Address: token, Topics: []types.Hash{*lockedTopic}, Data: one[:31]}})
	require.ErrorContains(t, err, "erc5192: extractLocks: logs[0]: ")
	_, err = ExtractUnlocks([]core.Log{{Address: token, Topics: []types.Hash{*unlockedTopic}}})
	require.ErrorContains(t, err, "erc5192: extractUnlocks: logs[0]: ")
}
