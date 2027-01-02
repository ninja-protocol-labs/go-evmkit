package savax

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestExtractStakingEvents(t *testing.T) {
	savax := types.MustNewAddressFromHex("0x2b2C81e08f1Af8835a78Bb2A90AE924ACE0eA4bE")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	userTopic := *types.MustNewHashFromHex("0x000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	endTopic := *types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000064")
	one, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(5))
	require.NoError(t, err)
	two, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256), big.NewInt(6), big.NewInt(5))
	require.NoError(t, err)
	three, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1_700_000_000), big.NewInt(5), big.NewInt(6))
	require.NoError(t, err)
	four, err := abi.Pack(abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256), big.NewInt(1_700_000_000), big.NewInt(5), big.NewInt(6), big.NewInt(100))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: savax},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0xbb0070894135d02edfa550b04d7e5e141aa8090b46e57597ad45bfedd6554498"), userTopic}, Data: two},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0xd843ce9ef55b27026be6c5e44e9f58097e0ebfa0d9d2d5823cb8ffa779585170"), userTopic}, Data: one},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0x7a74e1828c0c82a2b291536f39b26a8feef6e0965de2521452f2a501aa7bc6b6"), userTopic}, Data: four},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0xbd5034ffbd47e4e72a94baa2cdb74c6fad73cb3bcdc13036b72ec8306f5a7646"), userTopic}, Data: three},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0xa87756a9b057511d3516165478d812410459785111b595d05e38073303cdec14"), userTopic, endTopic}, Data: one},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0xeaca243f6502ade1b9ea0909306c290366d6ea6778ca407ca4415c4a0f45e353"), userTopic}, Data: one},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0x915149a1670a81177a53d6f73ee6f911abec9e8d13d0ca02a93a28fcc0d54458")}, Data: two},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0x98eaabfe135a9c40c420208962bf81e7926b4d6df3e23502164c0554b7b35224")}, Data: two},
		{Address: savax, Topics: []types.Hash{*types.MustNewHashFromHex("0xbb0070894135d02edfa550b04d7e5e141aa8090b46e57597ad45bfedd6554498")}, Data: two},
	}

	submitted, err := ExtractSubmitted(logs)
	require.NoError(t, err)
	require.Equal(t, []SubmittedEvent{*NewSubmittedEvent(savax, user, big.NewInt(6), big.NewInt(5))}, submitted)
	unlocks, err := ExtractUnlockRequested(logs)
	require.NoError(t, err)
	require.Equal(t, []UnlockRequestedEvent{*NewUnlockRequestedEvent(savax, user, big.NewInt(5))}, unlocks)
	withdrawals, err := ExtractWithdrawalRequested(logs)
	require.NoError(t, err)
	require.Equal(t, []WithdrawalRequestedEvent{*NewWithdrawalRequestedEvent(savax, user, big.NewInt(1_700_000_000), big.NewInt(5), big.NewInt(6), big.NewInt(100))}, withdrawals)
	redeems, err := ExtractRedeem(logs)
	require.NoError(t, err)
	require.Equal(t, []RedeemEvent{*NewRedeemEvent(savax, user, big.NewInt(1_700_000_000), big.NewInt(5), big.NewInt(6))}, redeems)
	redeemed, err := ExtractWithdrawalRedeemed(logs)
	require.NoError(t, err)
	require.Equal(t, []WithdrawalRedeemedEvent{*NewWithdrawalRedeemedEvent(savax, user, big.NewInt(100), big.NewInt(5))}, redeemed)
	overdue, err := ExtractRedeemOverdueShares(logs)
	require.NoError(t, err)
	require.Equal(t, []RedeemOverdueSharesEvent{*NewRedeemOverdueSharesEvent(savax, user, big.NewInt(5))}, overdue)
	rewards, err := ExtractAccrueRewards(logs)
	require.NoError(t, err)
	require.Equal(t, []AccrueRewardsEvent{*NewAccrueRewardsEvent(savax, big.NewInt(6), big.NewInt(5))}, rewards)
	cooldowns, err := ExtractCooldownPeriodUpdated(logs)
	require.NoError(t, err)
	require.Equal(t, []CooldownPeriodUpdatedEvent{*NewCooldownPeriodUpdatedEvent(savax, big.NewInt(6), big.NewInt(5))}, cooldowns)

	_, err = ExtractSubmitted([]core.Log{{Address: savax, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "savax: extractSubmitted: logs[0]: ")
	_, err = ExtractWithdrawalRequested([]core.Log{{Address: savax, Topics: logs[3].Topics, Data: one}})
	require.ErrorContains(t, err, "savax: extractWithdrawalRequested: logs[0]: ")
}
