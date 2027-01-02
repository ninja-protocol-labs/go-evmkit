package safetymodule

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzAmountRequestsRoundTrip$' -fuzztime=10s ./protocols/aave/safetymodule
func FuzzAmountRequestsRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, false)
	f.Add(make([]byte, 13), false)
	f.Add(append([]byte{0x01}, make([]byte, 13)...), false)
	f.Add(make([]byte, 33), true)
	f.Add([]byte{}, false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
		user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}
		inUint256 := amount.Sign() >= 0 && amount.BitLen() <= 256
		inUint104 := amount.Sign() >= 0 && amount.BitLen() <= 104

		stakeErr := NewStakeRequest(stk, user, amount).Validate()
		claimErr := NewClaimRewardsRequest(stk, user, amount).Validate()
		redeemErr := NewRedeemRequest(stk, user, amount).Validate()
		bothErr := NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1), amount).Validate()
		if inUint256 {
			require.NoError(t, stakeErr)
			require.NoError(t, claimErr)
		} else {
			require.ErrorIs(t, stakeErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, claimErr, bind.ErrInvalidRequest)
		}
		if inUint104 {
			require.NoError(t, redeemErr)
			require.NoError(t, bothErr)
		} else {
			require.ErrorIs(t, redeemErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, bothErr, bind.ErrInvalidRequest)
		}
		if !inUint256 {
			return
		}

		for _, tc := range []struct {
			encode func(*types.Address, *big.Int) ([]byte, error)
			decode func([]byte) ([]any, error)
		}{
			{EncodeStake, stakeFn.DecodeCall},
			{EncodeRedeem, redeemFn.DecodeCall},
			{EncodeClaimRewards, claimRewardsFn.DecodeCall},
			{EncodeClaimRewardsAndStake, claimRewardsAndStakeFn.DecodeCall},
		} {
			data, err := tc.encode(user, amount)
			require.NoError(t, err)
			vals, err := tc.decode(data)
			require.NoError(t, err)
			require.True(t, vals[0].(*types.Address).Equal(user))
			require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		}

		data, err := EncodeClaimRewardsAndRedeem(user, amount, amount)
		require.NoError(t, err)
		vals, err := claimRewardsAndRedeemFn.DecodeCall(data)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[1].(*big.Int)))
		require.Zero(t, amount.Cmp(vals[2].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzCooldownSnapshotStatus$' -fuzztime=10s ./protocols/aave/safetymodule
func FuzzCooldownSnapshotStatus(f *testing.F) {
	f.Add(uint64(1_800_000_000), uint64(1e18), uint64(1_800_172_800), uint64(172800), uint64(172800))
	f.Add(uint64(0), uint64(0), uint64(0), uint64(0), uint64(0))
	f.Add(uint64(1), uint64(1), uint64(^uint64(0)), uint64(^uint64(0)), uint64(^uint64(0)))

	f.Fuzz(func(t *testing.T, start, amount, now, cooldown, window uint64) {
		snap := NewCooldownSnapshot(new(big.Int).SetUint64(start), new(big.Int).SetUint64(amount))
		nowB := new(big.Int).SetUint64(now)
		got := snap.Status(nowB, new(big.Int).SetUint64(cooldown), new(big.Int).SetUint64(window))

		if start == 0 || amount == 0 {
			require.Equal(t, CooldownNone, got)
			return
		}
		end := new(big.Int).Add(new(big.Int).SetUint64(start), new(big.Int).SetUint64(cooldown))
		if nowB.Cmp(end) < 0 {
			require.Equal(t, CooldownPending, got)
			return
		}
		if new(big.Int).Sub(nowB, end).Cmp(new(big.Int).SetUint64(window)) > 0 {
			require.Equal(t, CooldownExpired, got)
			return
		}
		require.Equal(t, CooldownRedeemable, got)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/aave/safetymodule
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 64))
	f.Add(make([]byte, 96))
	f.Add(append(make([]byte, 31), 0x01))
	f.Add(append([]byte{0x01}, make([]byte, 95)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){
			DecodeUnstakeWindow,
			DecodeDistributionEnd,
			DecodeLowerBound,
			DecodeGetCooldownSeconds,
			DecodeGetMaxSlashablePercentage,
			DecodePreviewStake,
			DecodePreviewRedeem,
			DecodeGetTotalRewardsBalance,
			DecodeStakerRewardsToClaim,
			DecodeGetUserAssetData,
			DecodeNonces,
			DecodeClaimRewardsAndStake,
		} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				require.LessOrEqual(t, v.BitLen(), 256)
			}
		}
		if v, err := DecodeGetExchangeRate(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.BitLen(), 216)
		}
		for _, decode := range []func([]byte) (*types.Address, error){DecodeStakedToken, DecodeRewardToken, DecodeRewardsVault} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			}
		}
		if v, err := DecodeInPostSlashingPeriod(data); err != nil {
			require.False(t, v)
		}
		if v, err := DecodeStakersCooldowns(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.Timestamp.BitLen(), 40)
			require.LessOrEqual(t, v.Amount.BitLen(), 216)
		}
		if v, err := DecodeAssets(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.EmissionPerSecond.BitLen(), 128)
			require.LessOrEqual(t, v.LastUpdateTimestamp.BitLen(), 128)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/aave/safetymodule
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef, 0x00})

	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		found := false
		for _, sentinel := range revertReasons {
			found = found || errors.Is(err, sentinel)
		}
		require.True(t, found)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/aave/safetymodule
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), make([]byte, 64), make([]byte, 64))
	f.Add(uint8(2), make([]byte, 32), make([]byte, 32))
	f.Add(uint8(3), []byte{}, make([]byte, 64))
	f.Add(uint8(6), []byte{}, make([]byte, 32))

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0x6c86f3fd5118b3aa8bb4f389a617046de0a3d3d477de1a1673d227f802f616dc",
			"0x3f693fff038bb8a046aa76d9516190ac7444f7d69cf952c4cbdc086fdef2d6fc",
			"0x8a05f911d8ab7fc50fec37ef4ba7f9bfcb1a3c191c81dcd824ad0946c4e20d65",
			"0x2468f9268c60ad90e2d49edb0032c8a001e733ae888b3ab8e982edf535be1a76",
			"0x9310ccfcb8de723f578a9e4282ea9f521f05ae40dc08f3068dfad528a65ee3c7",
			"0x4ed05e9673c26d2ed44f7ef6a7f2942df0ee3b5e1e17db4b99f9dcd261a339cd",
			"0xa9c433f9734baa3cf48b209454bb0ace054e191f677ba50e74b696c0d35ef262",
			"0xbbf67247b5c97564e30ffc0a355e71c006836de7b9149e09e3d5d6054cb03355",
		}[which%8]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		staked, err := ExtractStaked(logs)
		if err != nil {
			require.Nil(t, staked)
		}
		require.LessOrEqual(t, len(staked), 1)
		redeemed, err := ExtractRedeem(logs)
		if err != nil {
			require.Nil(t, redeemed)
		}
		require.LessOrEqual(t, len(redeemed), 1)
		cooldowns, err := ExtractCooldown(logs)
		if err != nil {
			require.Nil(t, cooldowns)
		}
		require.LessOrEqual(t, len(cooldowns), 1)
		accrued, err := ExtractRewardsAccrued(logs)
		if err != nil {
			require.Nil(t, accrued)
		}
		require.LessOrEqual(t, len(accrued), 1)
		claimed, err := ExtractRewardsClaimed(logs)
		if err != nil {
			require.Nil(t, claimed)
		}
		require.LessOrEqual(t, len(claimed), 1)
		slashed, err := ExtractSlashed(logs)
		if err != nil {
			require.Nil(t, slashed)
		}
		require.LessOrEqual(t, len(slashed), 1)
		rates, err := ExtractExchangeRateChanged(logs)
		if err != nil {
			require.Nil(t, rates)
		}
		require.LessOrEqual(t, len(rates), 1)
		seconds, err := ExtractCooldownSecondsChanged(logs)
		if err != nil {
			require.Nil(t, seconds)
		}
		require.LessOrEqual(t, len(seconds), 1)
	})
}
