package erc1967

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
)

func TestEventTopics(t *testing.T) {
	for _, tc := range []struct {
		signature string
		got       string
	}{
		{"Upgraded(address)", upgradedEvent.Signature()},
		{"AdminChanged(address,address)", adminChangedEvent.Signature()},
		{"BeaconUpgraded(address)", beaconUpgradedEvent.Signature()},
	} {
		require.Equal(t, tc.signature, tc.got)
	}
	topic0, ok := upgradedEvent.Topic0()
	require.True(t, ok)
	require.Equal(t, "0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b", topic0.String())
	require.Equal(t, core.Keccak256([]byte("Upgraded(address)")).Bytes(), topic0[:])
}

func TestExtractUpgraded(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	upgradedTopic, ok := upgradedEvent.Topic0()
	require.True(t, ok)
	beaconTopic, ok := beaconUpgradedEvent.Topic0()
	require.True(t, ok)

	logs := []tx.Log{
		{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(upgradedTopic[:]), types.NewHashFromBytes(append(make([]byte, 12), implementation.Bytes()...))}},
		{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(beaconTopic[:]), types.NewHashFromBytes(append(make([]byte, 12), implementation.Bytes()...))}},
		{Address: proxy},
		{Address: proxy, Topics: []*types.Hash{nil}},
	}

	got, err := ExtractUpgraded(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(proxy))
	require.True(t, got[0].Implementation.Equal(implementation))

	beacons, err := ExtractBeaconUpgraded(logs)
	require.NoError(t, err)
	require.Len(t, beacons, 1)
	require.True(t, beacons[0].Beacon.Equal(implementation))
}

func TestExtractAdminChanged(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	admin := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	topic, ok := adminChangedEvent.Topic0()
	require.True(t, ok)
	data := append(make([]byte, 32), append(make([]byte, 12), admin.Bytes()...)...)

	got, err := ExtractAdminChanged([]tx.Log{{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(topic[:])}, Data: data}})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(proxy))
	require.True(t, got[0].PreviousAdmin.IsZero())
	require.True(t, got[0].NewAdmin.Equal(admin))
}

func TestExtractSkipsOtherTopicCount(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	upgradedTopic, ok := upgradedEvent.Topic0()
	require.True(t, ok)
	beaconTopic, ok := beaconUpgradedEvent.Topic0()
	require.True(t, ok)

	upgraded, err := ExtractUpgraded([]tx.Log{{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(upgradedTopic[:])}}})
	require.NoError(t, err)
	require.Empty(t, upgraded)
	beacons, err := ExtractBeaconUpgraded([]tx.Log{{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(beaconTopic[:])}}})
	require.NoError(t, err)
	require.Empty(t, beacons)
}

func TestExtractRejectsMalformedLogs(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	upgradedTopic, ok := upgradedEvent.Topic0()
	require.True(t, ok)
	adminTopic, ok := adminChangedEvent.Topic0()
	require.True(t, ok)
	beaconTopic, ok := beaconUpgradedEvent.Topic0()
	require.True(t, ok)
	dirtyAddress := types.NewHashFromBytes(append([]byte{0x01}, make([]byte, 31)...))

	_, err := ExtractUpgraded([]tx.Log{{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(upgradedTopic[:]), dirtyAddress}}})
	require.ErrorContains(t, err, "erc1967: extractUpgraded: logs[0]: ")
	_, err = ExtractAdminChanged([]tx.Log{{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(adminTopic[:])}, Data: make([]byte, 32)}})
	require.ErrorContains(t, err, "erc1967: extractAdminChanged: logs[0]: ")
	_, err = ExtractBeaconUpgraded([]tx.Log{{Address: proxy, Topics: []*types.Hash{types.NewHashFromBytes(beaconTopic[:]), dirtyAddress}}})
	require.ErrorContains(t, err, "erc1967: extractBeaconUpgraded: logs[0]: ")
}
