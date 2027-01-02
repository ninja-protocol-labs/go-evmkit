package safetymodule

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestExtractStakedAndRedeemFromMainnetLogs(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	staker := types.MustNewAddressFromHex("0x13DD98E88F2466869034e136a33fe730fbff8074")
	redeemer := types.MustNewAddressFromHex("0x756C89f08DdE3B06BE2ad09baFa57468169879CA")
	stakedData, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000015af1d78b58c400000000000000000000000000000000000000000000000000015af1d78b58c400000")
	require.NoError(t, err)
	redeemData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000009c37ccb700c780000000000000000000000000000000000000000000000000009c37ccb700c78000")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: stk},
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x6c86f3fd5118b3aa8bb4f389a617046de0a3d3d477de1a1673d227f802f616dc"),
			*types.MustNewHashFromHex("0x00000000000000000000000013dd98e88f2466869034e136a33fe730fbff8074"),
			*types.MustNewHashFromHex("0x00000000000000000000000013dd98e88f2466869034e136a33fe730fbff8074"),
		}, Data: stakedData},
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x3f693fff038bb8a046aa76d9516190ac7444f7d69cf952c4cbdc086fdef2d6fc"),
			*types.MustNewHashFromHex("0x000000000000000000000000756c89f08dde3b06be2ad09bafa57468169879ca"),
			*types.MustNewHashFromHex("0x000000000000000000000000756c89f08dde3b06be2ad09bafa57468169879ca"),
		}, Data: redeemData},
		{Address: stk, Topics: []types.Hash{*types.MustNewHashFromHex("0x6c86f3fd5118b3aa8bb4f389a617046de0a3d3d477de1a1673d227f802f616dc")}, Data: stakedData},
	}

	staked, err := ExtractStaked(logs)
	require.NoError(t, err)
	require.Len(t, staked, 1)
	stakedAmount, _ := new(big.Int).SetString("400000000000000000000", 10)
	require.Equal(t, *NewStakedEvent(stk, staker, staker, stakedAmount, stakedAmount), staked[0])

	redeemed, err := ExtractRedeem(logs)
	require.NoError(t, err)
	require.Len(t, redeemed, 1)
	redeemAmount := new(big.Int).SetUint64(11256690880000000000)
	require.Equal(t, *NewRedeemEvent(stk, redeemer, redeemer, redeemAmount, redeemAmount), redeemed[0])

	none, err := ExtractStaked(nil)
	require.NoError(t, err)
	require.Empty(t, none)

	_, err = ExtractRedeem([]core.Log{{Address: stk, Topics: logs[2].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "safetymodule: extractRedeem: logs[0]: ")
	_, err = ExtractStaked([]core.Log{{Address: stk, Topics: logs[1].Topics, Data: []byte{0x01}}})
	require.ErrorContains(t, err, "safetymodule: extractStaked: logs[0]: ")
}

func TestExtractCooldownAndRewardsFromMainnetLogs(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	cooler := types.MustNewAddressFromHex("0xE7930252f8c5F0B590401eF86c935fD3DD024c5f")
	claimer := types.MustNewAddressFromHex("0xFadAFCE89EA2221fa33005640Acf2C923312F2b9")
	accrued := types.MustNewAddressFromHex("0x44B99957787f63e2E0d659a1031e844Ce08e8BFd")
	cooldownData, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000009985000bf2b3f882")
	require.NoError(t, err)
	claimedData, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000161f22d01abf83491")
	require.NoError(t, err)
	accruedData, err := encoding.Hex.Decode("0x00000000000000000000000044b99957787f63e2e0d659a1031e844ce08e8bfd0000000000000000000000000000000000000000000000000000142b9c9bd4ce")
	require.NoError(t, err)

	logs := []core.Log{
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x8a05f911d8ab7fc50fec37ef4ba7f9bfcb1a3c191c81dcd824ad0946c4e20d65"),
			*types.MustNewHashFromHex("0x000000000000000000000000e7930252f8c5f0b590401ef86c935fd3dd024c5f"),
		}, Data: cooldownData},
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x9310ccfcb8de723f578a9e4282ea9f521f05ae40dc08f3068dfad528a65ee3c7"),
			*types.MustNewHashFromHex("0x000000000000000000000000fadafce89ea2221fa33005640acf2c923312f2b9"),
			*types.MustNewHashFromHex("0x0000000000000000000000004da27a545c0c5b758a6ba100e3a049001de870f5"),
		}, Data: claimedData},
		{Address: stk, Topics: []types.Hash{*types.MustNewHashFromHex("0x2468f9268c60ad90e2d49edb0032c8a001e733ae888b3ab8e982edf535be1a76")}, Data: accruedData},
	}

	cooldowns, err := ExtractCooldown(logs)
	require.NoError(t, err)
	require.Equal(t, []CooldownEvent{*NewCooldownEvent(stk, cooler, new(big.Int).SetUint64(11062248111022012546))}, cooldowns)

	claimed, err := ExtractRewardsClaimed(logs)
	require.NoError(t, err)
	claimAmount, _ := new(big.Int).SetString("25504497124955927697", 10)
	require.Equal(t, []RewardsClaimedEvent{*NewRewardsClaimedEvent(stk, claimer, stk, claimAmount)}, claimed)

	accruals, err := ExtractRewardsAccrued(logs)
	require.NoError(t, err)
	require.Equal(t, []RewardsAccruedEvent{*NewRewardsAccruedEvent(stk, accrued, big.NewInt(22177543607502))}, accruals)

	_, err = ExtractRewardsAccrued([]core.Log{{Address: stk, Topics: logs[2].Topics, Data: accruedData[:63]}})
	require.ErrorContains(t, err, "safetymodule: extractRewardsAccrued: logs[0]: ")
	_, err = ExtractCooldown([]core.Log{{Address: stk, Topics: logs[0].Topics}})
	require.ErrorContains(t, err, "safetymodule: extractCooldown: logs[0]: ")
	_, err = ExtractRewardsClaimed([]core.Log{{Address: stk, Topics: logs[1].Topics}})
	require.ErrorContains(t, err, "safetymodule: extractRewardsClaimed: logs[0]: ")
}

func TestExtractSlashingEvents(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	dest := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	amount, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(5e17))
	require.NoError(t, err)
	rate, err := abi.Pack(abi.NewTypes(abi.Uint216), big.NewInt(9e17))
	require.NoError(t, err)
	seconds, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(172800))
	require.NoError(t, err)

	logs := []core.Log{
		{Address: stk, Topics: []types.Hash{
			*types.MustNewHashFromHex("0x4ed05e9673c26d2ed44f7ef6a7f2942df0ee3b5e1e17db4b99f9dcd261a339cd"),
			*types.NewHashFromBytes(dest.Bytes()),
		}, Data: amount},
		{Address: stk, Topics: []types.Hash{*types.MustNewHashFromHex("0xa9c433f9734baa3cf48b209454bb0ace054e191f677ba50e74b696c0d35ef262")}, Data: rate},
		{Address: stk, Topics: []types.Hash{*types.MustNewHashFromHex("0xbbf67247b5c97564e30ffc0a355e71c006836de7b9149e09e3d5d6054cb03355")}, Data: seconds},
	}

	slashed, err := ExtractSlashed(logs)
	require.NoError(t, err)
	require.Equal(t, []SlashedEvent{*NewSlashedEvent(stk, dest, big.NewInt(5e17))}, slashed)

	rates, err := ExtractExchangeRateChanged(logs)
	require.NoError(t, err)
	require.Equal(t, []ExchangeRateChangedEvent{*NewExchangeRateChangedEvent(stk, big.NewInt(9e17))}, rates)

	changes, err := ExtractCooldownSecondsChanged(logs)
	require.NoError(t, err)
	require.Equal(t, []CooldownSecondsChangedEvent{*NewCooldownSecondsChangedEvent(stk, big.NewInt(172800))}, changes)

	wide := append([]byte{}, rate...)
	wide[3] = 1
	_, err = ExtractExchangeRateChanged([]core.Log{{Address: stk, Topics: logs[1].Topics, Data: wide}})
	require.ErrorContains(t, err, "safetymodule: extractExchangeRateChanged: logs[0]: ")
	_, err = ExtractSlashed([]core.Log{{Address: stk, Topics: logs[0].Topics}})
	require.ErrorContains(t, err, "safetymodule: extractSlashed: logs[0]: ")
	_, err = ExtractCooldownSecondsChanged([]core.Log{{Address: stk, Topics: logs[2].Topics}})
	require.ErrorContains(t, err, "safetymodule: extractCooldownSecondsChanged: logs[0]: ")
}
