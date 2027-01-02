package sgho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractRateEventsFromMainnetLogs(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	closing, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000003516ba8890d88fbe1af3f5800000000000000000000000000000000000000000000000000000000000001c2000000000000000000000000000000000000000000000000000000006b2c4e4f")
	require.NoError(t, err)
	scheduled, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000000001b9000000000000000000000000000000000000000000000000000000006b2c4e4f")
	require.NoError(t, err)
	opening, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000003516ba8890d88fbe1af3f5800000000000000000000000000000000000000000000000000000000000001b9000000000000000000000000000000000000000000000000000000006b2c4e4f")
	require.NoError(t, err)
	yieldTopic := []types.Hash{*types.MustNewHashFromHex("0x5250a38a2d30d036e9551d0ffebae487372c83817a8d740854c5d4768587bf77")}

	logs := []core.Log{
		{Address: vault},
		{Address: vault, Topics: yieldTopic, Data: closing},
		{Address: vault, Topics: []types.Hash{*types.MustNewHashFromHex("0xa9aeed6f9e49844bdc2e29cb8d3da3c05eb6eb0f8c6ab973cffc0a6601fe0092")}, Data: scheduled},
		{Address: vault, Topics: yieldTopic, Data: opening},
	}

	index, _ := new(big.Int).SetString("1026886422995191777865973592", 10)
	updates, err := ExtractYieldUpdated(logs)
	require.NoError(t, err)
	require.Equal(t, []YieldUpdatedEvent{
		*NewYieldUpdatedEvent(vault, index, big.NewInt(450), big.NewInt(1798065743)),
		*NewYieldUpdatedEvent(vault, index, big.NewInt(441), big.NewInt(1798065743)),
	}, updates)
	rates, err := ExtractTargetRateScheduled(logs)
	require.NoError(t, err)
	require.Equal(t, []TargetRateScheduledEvent{*NewTargetRateScheduledEvent(vault, big.NewInt(441), big.NewInt(1798065743))}, rates)

	none, err := ExtractPendingTargetRateCancelled(logs)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractYieldUpdated([]core.Log{{Address: vault, Topics: yieldTopic, Data: scheduled}})
	require.ErrorContains(t, err, "sgho: extractYieldUpdated: logs[0]: ")
	_, err = ExtractTargetRateScheduled([]core.Log{{Address: vault, Topics: logs[2].Topics}})
	require.ErrorContains(t, err, "sgho: extractTargetRateScheduled: logs[0]: ")
}

func TestExtractCapAndCancelEvents(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xE1753F2e00940cC31213dd92013cF019DFE4ca1d")
	capData, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(400_000_000))
	require.NoError(t, err)
	cancelData, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(500), big.NewInt(1800000000))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: vault, Topics: []types.Hash{*types.MustNewHashFromHex("0x4e44c8be34d12f1b7f56b13b4bbe97e64ca37a91916f86c73412da80c21748e2")}, Data: capData},
		{Address: vault, Topics: []types.Hash{*types.MustNewHashFromHex("0x9a61e8333f78bad2e6dd3a091884f2278508748ce520c24627480aa6ca00925f")}, Data: cancelData},
	}

	caps, err := ExtractSupplyCapUpdated(logs)
	require.NoError(t, err)
	require.Equal(t, []SupplyCapUpdatedEvent{*NewSupplyCapUpdatedEvent(vault, big.NewInt(400_000_000))}, caps)
	cancelled, err := ExtractPendingTargetRateCancelled(logs)
	require.NoError(t, err)
	require.Equal(t, []PendingTargetRateCancelledEvent{*NewPendingTargetRateCancelledEvent(vault, big.NewInt(500), big.NewInt(1800000000))}, cancelled)

	_, err = ExtractSupplyCapUpdated([]core.Log{{Address: vault, Topics: logs[0].Topics}})
	require.ErrorContains(t, err, "sgho: extractSupplyCapUpdated: logs[0]: ")
	_, err = ExtractPendingTargetRateCancelled([]core.Log{{Address: vault, Topics: logs[1].Topics, Data: capData}})
	require.ErrorContains(t, err, "sgho: extractPendingTargetRateCancelled: logs[0]: ")
}
