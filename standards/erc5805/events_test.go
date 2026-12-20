package erc5805

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractDelegateChanges(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	votesData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000003e8")
	require.NoError(t, err)
	logs := []core.Log{
		{Address: token, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x3134e8a2e6d97e929a7e54011ea5485d7d196dd5f0ba4d4ef95803e8e3fc257f"),
			*types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222"),
			*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			*types.MustNewHashFromHex("0x0000000000000000000000003333333333333333333333333333333333333333"),
		}},
		{Address: token, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xdec2bacdd2f05b59de34da9b523dff8be42e5e38e818c82fdb0bae774387a724"),
			*types.MustNewHashFromHex("0x0000000000000000000000003333333333333333333333333333333333333333"),
		}, Data: votesData},
		{Address: token, Topics: []types.Hash{
			*types.MustNewHashFromHex("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"),
			*types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000"),
			*types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222"),
		}, Data: votesData[32:]},
	}

	changes, err := ExtractDelegateChanges(logs)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	require.True(t, changes[0].Contract.Equal(token))
	require.True(t, changes[0].Delegator.Equal(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")))
	require.True(t, changes[0].FromDelegate.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
	require.True(t, changes[0].ToDelegate.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))

	votes, err := ExtractDelegateVotesChanges(logs)
	require.NoError(t, err)
	require.Len(t, votes, 1)
	require.True(t, votes[0].Contract.Equal(token))
	require.True(t, votes[0].Delegate.Equal(types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")))
	require.Zero(t, votes[0].PreviousBalance.Sign())
	require.Equal(t, int64(1000), votes[0].NewBalance.Int64())
}

func TestExtractSkipsMisshapenAndRejectsMalformed(t *testing.T) {
	changed := types.MustNewHashFromHex("0x3134e8a2e6d97e929a7e54011ea5485d7d196dd5f0ba4d4ef95803e8e3fc257f")
	votesChanged := types.MustNewHashFromHex("0xdec2bacdd2f05b59de34da9b523dff8be42e5e38e818c82fdb0bae774387a724")
	addr := types.MustNewHashFromHex("0x0000000000000000000000002222222222222222222222222222222222222222")
	dirty := types.MustNewHashFromHex("0x0000000000000000000000012222222222222222222222222222222222222222")

	skipped, err := ExtractDelegateChanges([]core.Log{
		{Topics: nil},
		{Topics: []types.Hash{{}}},
		{Topics: []types.Hash{*changed, *addr, *addr}},
		{Topics: []types.Hash{*votesChanged, *addr}},
	})
	require.NoError(t, err)
	require.Empty(t, skipped)

	skippedVotes, err := ExtractDelegateVotesChanges([]core.Log{
		{Topics: []types.Hash{*votesChanged, *addr, *addr}, Data: make([]byte, 64)},
		{Topics: []types.Hash{*changed, *addr, *addr, *addr}},
	})
	require.NoError(t, err)
	require.Empty(t, skippedVotes)

	malformed, err := ExtractDelegateChanges([]core.Log{{Topics: []types.Hash{*changed, *addr, *dirty, *addr}}})
	require.ErrorContains(t, err, "erc5805: extractDelegateChanges: logs[0]: ")
	require.Nil(t, malformed)

	malformedVotes, err := ExtractDelegateVotesChanges([]core.Log{{Topics: []types.Hash{*votesChanged, *addr}, Data: make([]byte, 63)}})
	require.ErrorContains(t, err, "erc5805: extractDelegateVotesChanges: logs[0]: ")
	require.Nil(t, malformedVotes)
}
