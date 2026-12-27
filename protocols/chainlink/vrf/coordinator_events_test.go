package vrf

import (
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractSubscriptionEvents(t *testing.T) {
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	other := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	sub := big.NewInt(7)
	subTopic := *types.NewHashFromBytes(sub.FillBytes(make([]byte, 32)))
	noise := core.Log{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes([]byte(strings.Repeat("\x11", 32)))}}

	created, ok := subscriptionCreatedEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Address), user)
	require.NoError(t, err)
	logs := []core.Log{noise, {Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(created[:]), subTopic}, Data: data}, {Address: coord}}
	got, err := ExtractSubscriptionsCreated(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].Contract.Equal(coord))
	require.Zero(t, got[0].SubID.Cmp(sub))
	require.True(t, got[0].Owner.Equal(user))
	logs[1].Data = data[:31]
	_, err = ExtractSubscriptionsCreated(logs)
	require.ErrorContains(t, err, "vrf: extractSubscriptionsCreated: logs[1]: ")

	data, err = abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(100), big.NewInt(350))
	require.NoError(t, err)
	for name, tc := range map[string]struct {
		ev      *abi.Event
		extract func([]core.Log) ([]SubscriptionFundedEvent, error)
	}{
		"extractSubscriptionsFunded":           {subscriptionFundedEvent, ExtractSubscriptionsFunded},
		"extractSubscriptionsFundedWithNative": {subscriptionFundedWithNativeEvent, ExtractSubscriptionsFundedWithNative},
	} {
		topic, ok := tc.ev.Topic0()
		require.True(t, ok, name)
		logs := []core.Log{noise, {Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), subTopic}, Data: data}}
		got, err := tc.extract(logs)
		require.NoError(t, err, name)
		require.Len(t, got, 1, name)
		require.Zero(t, got[0].SubID.Cmp(sub), name)
		require.Equal(t, "100", got[0].OldBalance.String(), name)
		require.Equal(t, "350", got[0].NewBalance.String(), name)
		logs[1].Data = data[:40]
		_, err = tc.extract(logs)
		require.ErrorContains(t, err, "vrf: "+name+": logs[1]: ", name)
	}

	data, err = abi.Pack(abi.NewTypes(abi.Address), other)
	require.NoError(t, err)
	for name, tc := range map[string]struct {
		ev      *abi.Event
		extract func([]core.Log) ([]SubscriptionConsumerEvent, error)
	}{
		"extractSubscriptionConsumersAdded":   {subscriptionConsumerAddedEvent, ExtractSubscriptionConsumersAdded},
		"extractSubscriptionConsumersRemoved": {subscriptionConsumerRemovedEvent, ExtractSubscriptionConsumersRemoved},
	} {
		topic, ok := tc.ev.Topic0()
		require.True(t, ok, name)
		logs := []core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), subTopic}, Data: data}, noise}
		got, err := tc.extract(logs)
		require.NoError(t, err, name)
		require.Len(t, got, 1, name)
		require.Zero(t, got[0].SubID.Cmp(sub), name)
		require.True(t, got[0].Consumer.Equal(other), name)
		logs[0].Data = append(make([]byte, 1), data[1:]...)
		logs[0].Data[0] = 0xff
		_, err = tc.extract(logs)
		require.ErrorContains(t, err, "vrf: "+name+": logs[0]: ", name)
	}

	data, err = abi.Pack(abi.NewTypes(abi.Address, abi.Address), user, other)
	require.NoError(t, err)
	for name, tc := range map[string]struct {
		ev      *abi.Event
		extract func([]core.Log) ([]SubscriptionOwnerTransferEvent, error)
	}{
		"extractSubscriptionOwnerTransferRequests": {subscriptionOwnerTransferRequestedEvent, ExtractSubscriptionOwnerTransferRequests},
		"extractSubscriptionOwnerTransfers":        {subscriptionOwnerTransferredEvent, ExtractSubscriptionOwnerTransfers},
	} {
		topic, ok := tc.ev.Topic0()
		require.True(t, ok, name)
		logs := []core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(topic[:]), subTopic}, Data: data}}
		got, err := tc.extract(logs)
		require.NoError(t, err, name)
		require.Len(t, got, 1, name)
		require.Zero(t, got[0].SubID.Cmp(sub), name)
		require.True(t, got[0].From.Equal(user), name)
		require.True(t, got[0].To.Equal(other), name)
		logs[0].Data = data[:63]
		_, err = tc.extract(logs)
		require.ErrorContains(t, err, "vrf: "+name+": logs[0]: ", name)
	}

	canceled, ok := subscriptionCanceledEvent.Topic0()
	require.True(t, ok)
	data, err = abi.Pack(abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), user, big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	got2, err := ExtractSubscriptionsCanceled([]core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(canceled[:]), subTopic}, Data: data}})
	require.NoError(t, err)
	require.Len(t, got2, 1)
	require.True(t, got2[0].To.Equal(user))
	require.Equal(t, "5", got2[0].AmountLink.String())
	require.Equal(t, "6", got2[0].AmountNative.String())
	_, err = ExtractSubscriptionsCanceled([]core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(canceled[:]), subTopic}, Data: data[:64]}})
	require.ErrorContains(t, err, "vrf: extractSubscriptionsCanceled: logs[0]: ")

	migrated, ok := migrationCompletedEvent.Topic0()
	require.True(t, ok)
	data, err = abi.Pack(abi.NewTypes(abi.Address, abi.Uint256), other, sub)
	require.NoError(t, err)
	got3, err := ExtractMigrationsCompleted([]core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(migrated[:])}, Data: data}})
	require.NoError(t, err)
	require.Len(t, got3, 1)
	require.True(t, got3[0].NewCoordinator.Equal(other))
	require.Zero(t, got3[0].SubID.Cmp(sub))
	_, err = ExtractMigrationsCompleted([]core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(migrated[:])}, Data: data[:32]}})
	require.ErrorContains(t, err, "vrf: extractMigrationsCompleted: logs[0]: ")
}

func TestExtractRandomWordsEvents(t *testing.T) {
	coord := types.MustNewAddressFromHex("0x5C210eF41CD1a72de73bF76eC39637bB0d3d7BEE")
	consumer := types.MustNewAddressFromHex("0xe68ab4F90Fe026B9873F5F276eD2d7efBbbE42Be")
	key := types.MustNewHashFromHex("0x9e1344a1247c8a1785d0a4681a27152bffdb43666ae5bf7d14d24a5efd44bf71")
	sub := big.NewInt(7)
	req := big.NewInt(42)

	requested, ok := randomWordsRequestedEvent.Topic0()
	require.True(t, ok)
	data, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint16, abi.Uint32, abi.Uint32, abi.Bytes), req, big.NewInt(99), uint16(3), uint32(200_000), uint32(2), EncodeExtraArgsV1(true))
	require.NoError(t, err)
	logs := []core.Log{{
		Address: coord,
		Topics: []types.Hash{
			*types.NewHashFromBytes(requested[:]),
			*key,
			*types.NewHashFromBytes(sub.FillBytes(make([]byte, 32))),
			*types.NewHashFromBytes(consumer.Bytes()),
		},
		Data: data,
	}}
	got, err := ExtractRandomWordsRequests(logs)
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.True(t, got[0].KeyHash.Equal(key))
	require.Zero(t, got[0].RequestID.Cmp(req))
	require.Equal(t, "99", got[0].PreSeed.String())
	require.Zero(t, got[0].SubID.Cmp(sub))
	require.Equal(t, uint16(3), got[0].MinimumRequestConfirmations)
	require.Equal(t, uint32(200_000), got[0].CallbackGasLimit)
	require.Equal(t, uint32(2), got[0].NumWords)
	require.Equal(t, EncodeExtraArgsV1(true), got[0].ExtraArgs)
	require.True(t, got[0].Sender.Equal(consumer))
	logs[0].Data = data[:100]
	_, err = ExtractRandomWordsRequests(logs)
	require.ErrorContains(t, err, "vrf: extractRandomWordsRequests: logs[0]: ")
	logs[0].Topics = logs[0].Topics[:3]
	got, err = ExtractRandomWordsRequests(logs)
	require.NoError(t, err)
	require.Empty(t, got)

	fulfilled, ok := randomWordsFulfilledEvent.Topic0()
	require.True(t, ok)
	data, err = abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint96, abi.Bool, abi.Bool, abi.Bool), big.NewInt(1234), big.NewInt(5_000), true, true, false)
	require.NoError(t, err)
	logs = []core.Log{{
		Address: coord,
		Topics: []types.Hash{
			*types.NewHashFromBytes(fulfilled[:]),
			*types.NewHashFromBytes(req.FillBytes(make([]byte, 32))),
			*types.NewHashFromBytes(sub.FillBytes(make([]byte, 32))),
		},
		Data: data,
	}}
	got2, err := ExtractRandomWordsFulfillments(logs)
	require.NoError(t, err)
	require.Len(t, got2, 1)
	require.Equal(t, RandomWordsFulfilledEvent{Contract: coord, RequestID: req, OutputSeed: big.NewInt(1234), SubID: sub, Payment: big.NewInt(5_000), NativePayment: true, Success: true}, got2[0])
	logs[0].Data[95] = 2
	_, err = ExtractRandomWordsFulfillments(logs)
	require.ErrorContains(t, err, "vrf: extractRandomWordsFulfillments: logs[0]: ")

	used, ok := fallbackWeiPerUnitLinkUsedEvent.Topic0()
	require.True(t, ok)
	data, err = abi.Pack(abi.NewTypes(abi.Uint256, abi.Int256), req, big.NewInt(-5))
	require.NoError(t, err)
	got3, err := ExtractFallbackWeiPerUnitLinkUsages([]core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(used[:])}, Data: data}})
	require.NoError(t, err)
	require.Len(t, got3, 1)
	require.Zero(t, got3[0].RequestID.Cmp(req))
	require.Equal(t, "-5", got3[0].FallbackWeiPerUnitLink.String())
	_, err = ExtractFallbackWeiPerUnitLinkUsages([]core.Log{{Address: coord, Topics: []types.Hash{*types.NewHashFromBytes(used[:])}, Data: data[:33]}})
	require.ErrorContains(t, err, "vrf: extractFallbackWeiPerUnitLinkUsages: logs[0]: ")
}
