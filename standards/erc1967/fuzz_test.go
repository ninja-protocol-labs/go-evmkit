package erc1967

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzDecodeSlotAddress$' -fuzztime=10s ./standards/erc1967
func FuzzDecodeSlotAddress(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 12), make([]byte, 20)...))
	f.Add(append([]byte{0x01}, make([]byte, 31)...))
	f.Add(make([]byte, 40))

	f.Fuzz(func(t *testing.T, word []byte) {
		got, err := DecodeSlotAddress(word)
		if err != nil {
			require.ErrorIs(t, err, ErrInvalidSlotValue)
			require.Nil(t, got)
			return
		}
		require.LessOrEqual(t, len(word), 32)
		if got != nil {
			require.False(t, got.IsZero())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./standards/erc1967
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	upgradedTopic, _ := upgradedEvent.Topic0()
	adminTopic, _ := adminChangedEvent.Topic0()
	f.Add(upgradedTopic[:], make([]byte, 32), []byte{})
	f.Add(adminTopic[:], []byte{}, make([]byte, 64))
	f.Add([]byte{}, []byte{}, []byte{})

	f.Fuzz(func(t *testing.T, topic0, topic1, data []byte) {
		topics := []types.Hash{*types.NewHashFromBytes(topic0)}
		if len(topic1) > 0 {
			topics = append(topics, *types.NewHashFromBytes(topic1))
		}
		logs := []core.Log{{Address: types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), Topics: topics, Data: data}}
		_, _ = ExtractUpgraded(logs)
		_, _ = ExtractAdminChanged(logs)
		_, _ = ExtractBeaconUpgraded(logs)
	})
}

// go test -run '^$' -fuzz '^FuzzEncodeUpgradesRoundTrip$' -fuzztime=10s ./standards/erc1967
func FuzzEncodeUpgradesRoundTrip(f *testing.F) {
	f.Add(make([]byte, 20), make([]byte, 20), []byte{})
	f.Add([]byte{0x01}, []byte{0x02}, []byte{0xde, 0xad})
	f.Add(make([]byte, 40), make([]byte, 3), make([]byte, 300))

	f.Fuzz(func(t *testing.T, proxyRaw, implementationRaw, data []byte) {
		var proxyBytes, implementationBytes [20]byte
		copy(proxyBytes[:], proxyRaw)
		copy(implementationBytes[:], implementationRaw)
		proxy := types.NewAddressFromBytes(proxyBytes[:])
		implementation := types.NewAddressFromBytes(implementationBytes[:])

		uups, err := EncodeUpgradeToAndCall(implementation, data)
		require.NoError(t, err)
		out, err := upgradeToAndCallFn.DecodeCall(uups)
		require.NoError(t, err)
		require.True(t, out[0].(*types.Address).Equal(implementation))
		require.Equal(t, len(data), len(out[1].([]byte)))

		beacon, err := EncodeBeaconUpgradeTo(implementation)
		require.NoError(t, err)
		out, err = beaconUpgradeToFn.DecodeCall(beacon)
		require.NoError(t, err)
		require.True(t, out[0].(*types.Address).Equal(implementation))

		admin, err := EncodeProxyAdminUpgradeAndCall(proxy, implementation, data)
		require.NoError(t, err)
		out, err = proxyAdminUpgradeFn.DecodeCall(admin)
		require.NoError(t, err)
		require.True(t, out[0].(*types.Address).Equal(proxy))
		require.True(t, out[1].(*types.Address).Equal(implementation))
		require.Equal(t, len(data), len(out[2].([]byte)))
	})
}
