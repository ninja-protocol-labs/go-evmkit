package stakemanager

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractStakingInfoEvents(t *testing.T) {
	logger := types.MustNewAddressFromHex("0xa59C847Bd5aC0172Ff4FE912C5d29E5A71A7512B")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	idTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000007")
	userTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	amountTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000de0b6b3a7640000")
	one, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(990))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: logger},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0xc9afff0972d33d68c8d330fe0ebd0e9f54491ad8c59ae17330a9206f280f0865"), idTopic, userTopic, amountTopic}, Data: one},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0x7e86625aa6e668407f095af342e0cc237809c4c5086b4d665a0067de122980a9"), idTopic, userTopic, amountTopic}, Data: one},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0x31d1715032654fde9867c0f095aecce1113049e30b9f4ecbaa6954ed6c63b8df"), idTopic, userTopic, amountTopic}},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0x0f9ccdda16b467e719059c85ebd8383fcb7f8ffa5576629fe3b842836e04dad1"), idTopic, userTopic, amountTopic}},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0x770c7c7d8e20347e5080e2ac70e8519793bedaff621f044396fd8d6d052c4aa8"), idTopic, userTopic}, Data: one},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0x35af9eea1f0e7b300b0a14fae90139a072470e44daa3f14b5069bebbc1265bda"), idTopic, idTopic, amountTopic}},
		{Address: logger, Topics: []types.Hash{*types.MustNewHashFromHex("0xc9afff0972d33d68c8d330fe0ebd0e9f54491ad8c59ae17330a9206f280f0865"), idTopic, userTopic}, Data: one},
	}
	seven := big.NewInt(7)
	amount := big.NewInt(1_000_000_000_000_000_000)

	minted, err := ExtractShareMinted(logs)
	require.NoError(t, err)
	require.Equal(t, []ShareMintedEvent{*NewShareMintedEvent(logger, seven, user, amount, big.NewInt(990))}, minted)
	burned, err := ExtractShareBurned(logs)
	require.NoError(t, err)
	require.Equal(t, []ShareBurnedEvent{*NewShareBurnedEvent(logger, seven, user, amount, big.NewInt(990))}, burned)
	claimed, err := ExtractDelegatorClaimedRewards(logs)
	require.NoError(t, err)
	require.Equal(t, []DelegatorClaimedRewardsEvent{*NewDelegatorClaimedRewardsEvent(logger, seven, user, amount)}, claimed)
	restaked, err := ExtractDelegatorRestaked(logs)
	require.NoError(t, err)
	require.Equal(t, []DelegatorRestakedEvent{*NewDelegatorRestakedEvent(logger, seven, user, amount)}, restaked)
	unstaked, err := ExtractDelegatorUnstaked(logs)
	require.NoError(t, err)
	require.Equal(t, []DelegatorUnstakedEvent{*NewDelegatorUnstakedEvent(logger, seven, user, big.NewInt(990))}, unstaked)
	updates, err := ExtractStakeUpdate(logs)
	require.NoError(t, err)
	require.Equal(t, []StakeUpdateEvent{*NewStakeUpdateEvent(logger, seven, seven, amount)}, updates)

	_, err = ExtractShareMinted([]core.Log{{Address: logger, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "stakemanager: extractShareMinted: logs[0]: ")
	_, err = ExtractDelegatorUnstaked([]core.Log{{Address: logger, Topics: logs[5].Topics}})
	require.ErrorContains(t, err, "stakemanager: extractDelegatorUnstaked: logs[0]: ")
}

func TestExtractEventsHubEvents(t *testing.T) {
	hub := types.MustNewAddressFromHex("0x6dF5CB08d3f0193C768C8A01f42ac4424DC5086b")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	to := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	idTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000007")
	userTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	toTopic := *types.MustNewHashFromHex("0x000000000000000000000000773760b0708a5cc369c346993a0c225d8e4043b1")
	amountTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000de0b6b3a7640000")
	tenTopic := *types.MustNewHashFromHex("0x000000000000000000000000000000000000000000000000000000000000000a")
	two, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(990), big.NewInt(3))
	require.NoError(t, err)
	one, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(5))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x502f5a6697a92e602c626b931a4a771fef4360eb9cece7bf906f10c5cec96aaa"), idTopic, userTopic, amountTopic}, Data: two},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x7beb9bef91040fcf7607c78d4fc668370a9036788d7e6f202a4a2db5b0c28c80"), idTopic, userTopic}, Data: two},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x0a11785f16076d5ade1b5a7a0867d5ec042b8ae8c4f0609d0a72bfd062ba2ee0"), idTopic, userTopic, toTopic}, Data: one},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x7d5da5ece9d43013d62ab966f4704ca376b92be29ca6fbb958154baf1c0dc17e"), idTopic, tenTopic, idTopic}},
		{Address: hub, Topics: []types.Hash{*types.MustNewHashFromHex("0x502f5a6697a92e602c626b931a4a771fef4360eb9cece7bf906f10c5cec96aaa"), idTopic, userTopic}, Data: two},
	}
	seven := big.NewInt(7)

	burned, err := ExtractShareBurnedWithID(logs)
	require.NoError(t, err)
	require.Equal(t, []ShareBurnedWithIDEvent{*NewShareBurnedWithIDEvent(hub, seven, user, big.NewInt(1_000_000_000_000_000_000), big.NewInt(990), big.NewInt(3))}, burned)
	unstaked, err := ExtractDelegatorUnstakeWithID(logs)
	require.NoError(t, err)
	require.Equal(t, []DelegatorUnstakeWithIDEvent{*NewDelegatorUnstakeWithIDEvent(hub, seven, user, big.NewInt(990), big.NewInt(3))}, unstaked)
	moved, err := ExtractSharesTransfer(logs)
	require.NoError(t, err)
	require.Equal(t, []SharesTransferEvent{*NewSharesTransferEvent(hub, seven, user, to, big.NewInt(5))}, moved)
	rates, err := ExtractUpdateCommissionRate(logs)
	require.NoError(t, err)
	require.Equal(t, []UpdateCommissionRateEvent{*NewUpdateCommissionRateEvent(hub, seven, big.NewInt(10), seven)}, rates)

	_, err = ExtractSharesTransfer([]core.Log{{Address: hub, Topics: logs[2].Topics}})
	require.ErrorContains(t, err, "stakemanager: extractSharesTransfer: logs[0]: ")
}
