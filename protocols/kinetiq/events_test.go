package kinetiq

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractStakingEvents(t *testing.T) {
	manager := types.MustNewAddressFromHex("0x393D0B87Ed38fc779FD9611144aE649BA6082109")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	managerTopic := *types.MustNewHashFromHex("0x000000000000000000000000393d0b87ed38fc779fd9611144ae649ba6082109")
	userTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	idTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000002")
	one, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(5))
	require.NoError(t, err)
	three, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(4), big.NewInt(5), big.NewInt(1))
	require.NoError(t, err)
	six, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(7), big.NewInt(6), big.NewInt(3), big.NewInt(10), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: manager},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0xf40353ee0e00d004d05af85c621cb17f88485d244663a0b100a14c765a3e86f7"), managerTopic, userTopic}, Data: one},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0xbf9e917c1f92e31fa45b297f9a8c22993a560478bbb765b3fc430d7fa62e083c"), managerTopic, userTopic, idTopic}, Data: three},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0x7a099160986916546b56e28a205ffd6c46adbedd273beac728fc0e6faf2dfb4c"), userTopic, idTopic}, Data: one},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0x17019b3be63dd0e3a8a8f082d312a7d0c3fedf98992250f39dccb0f802096c57"), userTopic}, Data: six},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0xf40353ee0e00d004d05af85c621cb17f88485d244663a0b100a14c765a3e86f7"), managerTopic}, Data: one},
	}

	stakes, err := ExtractStakeReceived(logs)
	require.NoError(t, err)
	require.Equal(t, []StakeReceivedEvent{*NewStakeReceivedEvent(manager, manager, user, big.NewInt(5))}, stakes)
	queued, err := ExtractWithdrawalQueued(logs)
	require.NoError(t, err)
	require.Equal(t, []WithdrawalQueuedEvent{*NewWithdrawalQueuedEvent(manager, manager, user, big.NewInt(2), big.NewInt(4), big.NewInt(5), big.NewInt(1))}, queued)
	confirmed, err := ExtractWithdrawalConfirmed(logs)
	require.NoError(t, err)
	require.Equal(t, []WithdrawalConfirmedEvent{*NewWithdrawalConfirmedEvent(manager, user, big.NewInt(2), big.NewInt(5))}, confirmed)
	instant, err := ExtractInstantUnstakeExecuted(logs)
	require.NoError(t, err)
	require.Equal(t, []InstantUnstakeExecutedEvent{*NewInstantUnstakeExecutedEvent(manager, user, big.NewInt(7), big.NewInt(6), big.NewInt(3), big.NewInt(10), big.NewInt(1), big.NewInt(2))}, instant)

	_, err = ExtractStakeReceived([]core.Log{{Address: manager, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "kinetiq: extractStakeReceived: logs[0]: ")
	_, err = ExtractInstantUnstakeExecuted([]core.Log{{Address: manager, Topics: logs[4].Topics, Data: one}})
	require.ErrorContains(t, err, "kinetiq: extractInstantUnstakeExecuted: logs[0]: ")
}
