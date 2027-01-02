package umbrella

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzAmountRequestsRoundTrip$' -fuzztime=10s ./protocols/aave/umbrella
func FuzzAmountRequestsRoundTrip(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, false)
	f.Add(make([]byte, 32), false)
	f.Add(make([]byte, 33), true)
	f.Add(append([]byte{0x01}, make([]byte, 32)...), false)
	f.Add([]byte{}, false)

	f.Fuzz(func(t *testing.T, amountRaw []byte, negative bool) {
		if len(amountRaw) > 40 {
			amountRaw = amountRaw[:40]
		}
		stk := types.MustNewAddressFromHex("0xfD055B11563b80648091d0F69704dD647714e134")
		weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
		amount := new(big.Int).SetBytes(amountRaw)
		if negative {
			amount.Neg(amount)
		}
		inUint256 := amount.Sign() >= 0 && amount.BitLen() <= 256
		r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
		s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
		sig, err := types.NewSignatureFromRSV(r, s, 0)
		require.NoError(t, err)

		depositErr := NewBatchDepositRequest(stk, stk, weth, amount).Validate()
		redeemErr := NewBatchRedeemRequest(stk, stk, weth, amount).Validate()
		permitErr := NewDepositWithPermitRequest(stk, amount, weth, amount, sig).Validate()
		cooldownErr := NewCooldownWithPermitRequest(stk, weth, amount, sig).Validate()
		if !inUint256 {
			require.ErrorIs(t, depositErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, redeemErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, permitErr, bind.ErrInvalidRequest)
			require.ErrorIs(t, cooldownErr, bind.ErrInvalidRequest)
			return
		}
		require.NoError(t, depositErr)
		require.NoError(t, redeemErr)
		require.NoError(t, permitErr)
		require.NoError(t, cooldownErr)

		deposit, err := EncodeBatchDeposit(stk, weth, amount)
		require.NoError(t, err)
		vals, err := batchDepositFn.DecodeCall(deposit)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].([]any)[2].(*big.Int)))
		redeem, err := EncodeBatchRedeem(stk, weth, amount)
		require.NoError(t, err)
		vals, err = batchRedeemFn.DecodeCall(redeem)
		require.NoError(t, err)
		require.True(t, vals[0].([]any)[1].(*types.Address).Equal(weth))
		require.Zero(t, amount.Cmp(vals[0].([]any)[2].(*big.Int)))
		withPermit, err := EncodeDepositWithPermit(amount, weth, amount, sig)
		require.NoError(t, err)
		vals, err = depositWithPermitFn.DecodeCall(withPermit)
		require.NoError(t, err)
		require.Zero(t, amount.Cmp(vals[0].(*big.Int)))
		require.Zero(t, amount.Cmp(vals[2].(*big.Int)))
	})
}

// go test -run '^$' -fuzz '^FuzzStakerCooldownStatus$' -fuzztime=10s ./protocols/aave/umbrella
func FuzzStakerCooldownStatus(f *testing.F) {
	f.Add(uint64(1e18), uint64(1_800_000_000), uint64(3600), uint64(1_800_000_000))
	f.Add(uint64(0), uint64(0), uint64(0), uint64(0))
	f.Add(uint64(1), uint64(^uint64(0)), uint64(^uint64(0)), uint64(^uint64(0)))

	f.Fuzz(func(t *testing.T, amount, end, window, now uint64) {
		got := NewStakerCooldown(new(big.Int).SetUint64(amount), new(big.Int).SetUint64(end), new(big.Int).SetUint64(window)).Status(new(big.Int).SetUint64(now))

		if amount == 0 {
			require.Equal(t, CooldownNone, got)
			return
		}
		if now < end {
			require.Equal(t, CooldownPending, got)
			return
		}
		if now-end > window {
			require.Equal(t, CooldownExpired, got)
			return
		}
		require.Equal(t, CooldownRedeemable, got)
	})
}

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./protocols/aave/umbrella
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(make([]byte, 96))
	f.Add(append(append(make([]byte, 31), 0x20), make([]byte, 32)...))
	f.Add(append(append(append(make([]byte, 31), 0x40), append(make([]byte, 31), 0x60)...), make([]byte, 64)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, decode := range []func([]byte) (*big.Int, error){
			DecodeGetCooldown, DecodeGetUnstakeWindow, DecodeMinAssetsRemaining, DecodeGetMaxSlashableAssets, DecodeCooldownNonces, DecodeDepositWithPermit,
			DecodeMaxRewardsLength, DecodeCalculateCurrentEmission, DecodeCalculateCurrentEmissionScaled, DecodeCalculateRewardIndex, DecodeCalculateCurrentUserReward,
			DecodeRewardsNonces, DecodeGetDeficitOffset, DecodeGetPendingDeficit,
		} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				require.LessOrEqual(t, v.BitLen(), 256)
			}
		}
		for _, decode := range []func([]byte) (*big.Int, error){DecodeLatestAnswer, DecodeLatestUnderlyingAnswer} {
			if v, err := decode(data); err != nil {
				require.Nil(t, v)
			} else {
				bound := new(big.Int).Lsh(big.NewInt(1), 255)
				require.True(t, v.Cmp(new(big.Int).Neg(bound)) >= 0 && v.Cmp(bound) < 0, v)
			}
		}
		if v, err := DecodeGetStakerCooldown(data); err != nil {
			require.Nil(t, v)
		} else {
			require.LessOrEqual(t, v.Amount.BitLen(), 192)
			require.LessOrEqual(t, v.EndOfCooldown.BitLen(), 32)
			require.LessOrEqual(t, v.WithdrawalWindow.BitLen(), 32)
		}
		if v, err := DecodeGetAllAssets(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetAssetAndRewardsData(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetUserDataByAsset(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeCalculateCurrentUserRewards(data); err != nil {
			require.Nil(t, v)
		} else {
			for i := range v {
				require.NotNil(t, v[i].Reward)
				require.NotNil(t, v[i].Amount)
			}
		}
		if v, err := DecodeClaimSelectedRewards(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeClaimAllRewardsForAssets(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeClaimSelectedRewardsForAssets(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeMulticall(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetReserveSlashingConfigs(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeIsReserveSlashable(data); err != nil {
			require.Nil(t, v)
		}
		if v, err := DecodeGetEmissionData(data); err != nil {
			require.Nil(t, v)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDecodeErrorDoesNotPanic$' -fuzztime=10s ./protocols/aave/umbrella
func FuzzDecodeErrorDoesNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x1c, 0x4c, 0x2a, 0xf2})
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0})
	f.Add(append([]byte{0x08, 0xc3, 0x79, 0xa0}, make([]byte, 64)...))
	f.Add([]byte{0xde, 0xad, 0xbe, 0xef, 0x00})

	f.Fuzz(func(t *testing.T, data []byte) {
		err := DecodeError(data)
		require.Error(t, err)
		if errors.Is(err, ErrUnknown) {
			return
		}
		sentinel, ok := revertErrors[[4]byte(data[:4])]
		require.True(t, ok)
		require.ErrorIs(t, err, sentinel)
	})
}

// go test -run '^$' -fuzz '^FuzzExtractEventsDoNotPanic$' -fuzztime=10s ./protocols/aave/umbrella
func FuzzExtractEventsDoNotPanic(f *testing.F) {
	f.Add(uint8(0), make([]byte, 32), make([]byte, 96))
	f.Add(uint8(3), make([]byte, 96), make([]byte, 64))
	f.Add(uint8(4), make([]byte, 96), make([]byte, 32))
	f.Add(uint8(7), make([]byte, 32), []byte{})

	f.Fuzz(func(t *testing.T, which uint8, topicsRaw, data []byte) {
		topic0 := []string{
			"0xddc8760931d97309f92a4266c6046f83387e6407bcd727e7dd2130bfc430c419",
			"0xa38c17a90fc13db5a035877139d3649d9c7f05910b0a71aedd38e8fc97e8ec0b",
			"0x4ed05e9673c26d2ed44f7ef6a7f2942df0ee3b5e1e17db4b99f9dcd261a339cd",
			"0x3c7cf01a909d99baa17e8a20a6b1313defa27faddbf794dd957e2e3945429131",
			"0x4e952ce5ab26190947a162c369473efd9c64cf5b966b1bda4d1dc06b0aaef6ad",
			"0x1da43ec52e32b2d37b10bc2ec2411baa93ca806d79c15fc1b5551beb602f46df",
			"0xb9b4376208ba50d03eb0e1384be3c0148d978849d88a6e6981311141430fee38",
			"0xa51d0c2ac6e3d6ddd29a3a38436525dd8e7a10da347d2d4a9f2148d9e3bfbe1c",
		}[which%8]
		topics := []types.Hash{*types.MustNewHashFromHex(topic0)}
		for len(topicsRaw) >= 32 && len(topics) < 4 {
			topics = append(topics, *types.NewHashFromBytes(topicsRaw[:32]))
			topicsRaw = topicsRaw[32:]
		}
		logs := []core.Log{{Topics: topics, Data: data}}

		cooldowns, err := ExtractStakerCooldownUpdated(logs)
		if err != nil {
			require.Nil(t, cooldowns)
		}
		require.LessOrEqual(t, len(cooldowns), 1)
		operators, err := ExtractCooldownOperatorSet(logs)
		if err != nil {
			require.Nil(t, operators)
		}
		require.LessOrEqual(t, len(operators), 1)
		slashed, err := ExtractSlashed(logs)
		if err != nil {
			require.Nil(t, slashed)
		}
		require.LessOrEqual(t, len(slashed), 1)
		claimed, err := ExtractRewardClaimed(logs)
		if err != nil {
			require.Nil(t, claimed)
		}
		require.LessOrEqual(t, len(claimed), 1)
		claimers, err := ExtractClaimerSet(logs)
		if err != nil {
			require.Nil(t, claimers)
		}
		require.LessOrEqual(t, len(claimers), 1)
		users, err := ExtractUserDataUpdated(logs)
		if err != nil {
			require.Nil(t, users)
		}
		require.LessOrEqual(t, len(users), 1)
		indexes, err := ExtractRewardIndexUpdated(logs)
		if err != nil {
			require.Nil(t, indexes)
		}
		require.LessOrEqual(t, len(indexes), 1)
		paths, err := ExtractAssetPathInitialized(logs)
		if err != nil {
			require.Nil(t, paths)
		}
		require.LessOrEqual(t, len(paths), 1)
	})
}
