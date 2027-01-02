package kelp

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractKelpEvents(t *testing.T) {
	pool := types.MustNewAddressFromHex("0x036676389e48133B63a802f8635AD39E752D375D")
	manager := types.MustNewAddressFromHex("0x62De59c08eB5dAE4b7E6F7a8cAd3006d6965ec16")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	eth := types.MustNewAddressFromHex("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	userTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	ethTopic := *types.MustNewHashFromHex("0x000000000000000000000000eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee")
	nonceTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000001c48")
	deposit, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.String), big.NewInt(15), big.NewInt(13), "ninja")
	require.NoError(t, err)
	assetDeposit, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.String), big.NewInt(9), big.NewInt(8), "")
	require.NoError(t, err)
	one, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(13))
	require.NoError(t, err)
	two, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(13), big.NewInt(14))
	require.NoError(t, err)
	four, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(13), big.NewInt(14), big.NewInt(1_088), big.NewInt(1_000))
	require.NoError(t, err)
	referral, err := abi.Pack(abi.NewTypes(abi.String), "ninja")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: pool},
		{Address: pool, Topics: []types.Hash{*types.MustNewHashFromHex("0x8b0422d41caf5eb583695377e98b5041a1d241a7c80483cf182b1311c48c93b7"), userTopic}, Data: deposit},
		{Address: pool, Topics: []types.Hash{*types.MustNewHashFromHex("0x07c31fccf51996f0f4ea01c3a55191786b3a8cd89f696db4d42adaa99b0e15f1"), userTopic, ethTopic}, Data: assetDeposit},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0xd1ff36888873897951eaf991bca7db625b8ed70bf2b0d54441907bdab02b08d7"), userTopic, ethTopic, nonceTopic}, Data: one},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0xca13475b00c46ee0ce4a479bd18ed747ff89395e96e93779ba7f18cbe1735fb4"), userTopic, ethTopic}, Data: two},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0x5e94c841c11b8b2ec5be817ed833f18a2bbbe626e93b79121a1dcf072e33e6a2"), userTopic, ethTopic}, Data: one},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0xca2245f2aaa9833d42448c503592e50a442e18ee2614801ddb97b8e94fe29783")}, Data: referral},
		{Address: manager, Topics: []types.Hash{*types.MustNewHashFromHex("0x72e38cd9e650a56d27bba7e1a9a8d6f77dc5cc382bb38a7e56f4f1e845be910d"), ethTopic}, Data: four},
		{Address: pool, Topics: []types.Hash{*types.MustNewHashFromHex("0x8d3b19635cf6f25b423571483e205b44b40c0c8f35f76e22089c6750c717bf17")}, Data: two},
		{Address: pool, Topics: []types.Hash{*types.MustNewHashFromHex("0x8b0422d41caf5eb583695377e98b5041a1d241a7c80483cf182b1311c48c93b7")}, Data: deposit},
	}

	ethDeposits, err := ExtractETHDeposit(logs)
	require.NoError(t, err)
	require.Equal(t, []ETHDepositEvent{*NewETHDepositEvent(pool, user, big.NewInt(15), big.NewInt(13), "ninja")}, ethDeposits)
	assetDeposits, err := ExtractAssetDeposit(logs)
	require.NoError(t, err)
	require.Equal(t, []AssetDepositEvent{*NewAssetDepositEvent(pool, user, eth, big.NewInt(9), big.NewInt(8), "")}, assetDeposits)
	queued, err := ExtractAssetWithdrawalQueued(logs)
	require.NoError(t, err)
	require.Equal(t, []AssetWithdrawalQueuedEvent{*NewAssetWithdrawalQueuedEvent(manager, user, eth, big.NewInt(13), big.NewInt(7240))}, queued)
	finalized, err := ExtractAssetWithdrawalFinalized(logs)
	require.NoError(t, err)
	require.Equal(t, []AssetWithdrawalFinalizedEvent{*NewAssetWithdrawalFinalizedEvent(manager, user, eth, big.NewInt(13), big.NewInt(14))}, finalized)
	fees, err := ExtractInstantWithdrawalFeeCollected(logs)
	require.NoError(t, err)
	require.Equal(t, []InstantWithdrawalFeeCollectedEvent{*NewInstantWithdrawalFeeCollectedEvent(manager, user, eth, big.NewInt(13))}, fees)
	referrals, err := ExtractReferralIDEmitted(logs)
	require.NoError(t, err)
	require.Equal(t, []ReferralIDEmittedEvent{*NewReferralIDEmittedEvent(manager, "ninja")}, referrals)
	unlocked, err := ExtractAssetUnlocked(logs)
	require.NoError(t, err)
	require.Equal(t, []AssetUnlockedEvent{*NewAssetUnlockedEvent(manager, eth, big.NewInt(13), big.NewInt(14), big.NewInt(1_088), big.NewInt(1_000))}, unlocked)
	prices, err := ExtractRSETHPriceUpdate(logs)
	require.NoError(t, err)
	require.Equal(t, []RSETHPriceUpdateEvent{*NewRSETHPriceUpdateEvent(pool, big.NewInt(13), big.NewInt(14))}, prices)

	_, err = ExtractETHDeposit([]core.Log{{Address: pool, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "kelp: extractETHDeposit: logs[0]: ")
	_, err = ExtractAssetUnlocked([]core.Log{{Address: manager, Topics: logs[7].Topics, Data: one}})
	require.ErrorContains(t, err, "kelp: extractAssetUnlocked: logs[0]: ")
}
