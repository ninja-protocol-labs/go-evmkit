package safetymodule

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestReadRequestsValidate(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)

	require.Equal(t, &StakedTokenRequest{Contract: stk}, NewStakedTokenRequest(stk))
	require.Equal(t, &PreviewStakeRequest{Contract: stk, Assets: big.NewInt(1)}, NewPreviewStakeRequest(stk, big.NewInt(1)))
	require.Equal(t, &PreviewRedeemRequest{Contract: stk, Shares: big.NewInt(1)}, NewPreviewRedeemRequest(stk, big.NewInt(1)))
	require.Equal(t, &AccountRequest{Contract: stk, Account: user}, NewAccountRequest(stk, user))
	require.Equal(t, &AssetRequest{Contract: stk, Asset: stk}, NewAssetRequest(stk, stk))
	require.Equal(t, &UserAssetDataRequest{Contract: stk, User: user, Asset: stk}, NewUserAssetDataRequest(stk, user, stk))

	for _, tc := range []struct {
		req  interface{ Validate() error }
		want string
	}{
		{(*StakedTokenRequest)(nil), "invalid request: request is nil"},
		{&StakedTokenRequest{}, "invalid request: contract is nil"},
		{(*PreviewStakeRequest)(nil), "invalid request: request is nil"},
		{&PreviewStakeRequest{}, "invalid request: contract is nil"},
		{&PreviewStakeRequest{Contract: stk}, "invalid request: assets is nil"},
		{NewPreviewStakeRequest(stk, tooBig), "invalid request: assets is out of uint256 range"},
		{NewPreviewStakeRequest(stk, big.NewInt(-1)), "invalid request: assets is out of uint256 range"},
		{(*PreviewRedeemRequest)(nil), "invalid request: request is nil"},
		{&PreviewRedeemRequest{Contract: stk}, "invalid request: shares is nil"},
		{NewPreviewRedeemRequest(stk, tooBig), "invalid request: shares is out of uint256 range"},
		{(*AccountRequest)(nil), "invalid request: request is nil"},
		{&AccountRequest{}, "invalid request: contract is nil"},
		{&AccountRequest{Contract: stk}, "invalid request: account is nil"},
		{(*AssetRequest)(nil), "invalid request: request is nil"},
		{&AssetRequest{Contract: stk}, "invalid request: asset is nil"},
		{(*UserAssetDataRequest)(nil), "invalid request: request is nil"},
		{&UserAssetDataRequest{Contract: stk}, "invalid request: user is nil"},
		{&UserAssetDataRequest{Contract: stk, User: user}, "invalid request: asset is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.want)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewStakedTokenRequest(types.ZeroAddress()).Validate())
	require.NoError(t, NewPreviewStakeRequest(stk, new(big.Int).Sub(tooBig, big.NewInt(1))).Validate())
	require.NoError(t, NewAccountRequest(stk, types.ZeroAddress()).Validate())
	require.NoError(t, NewUserAssetDataRequest(stk, user, stk).Validate())
}

func TestWriteRequestsValidate(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	zero := types.ZeroAddress()
	tooBig := new(big.Int).Lsh(big.NewInt(1), 256)
	maxRedeem := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 104), big.NewInt(1))
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	s, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, s, 0)
	require.NoError(t, err)

	require.Equal(t, &StakeRequest{Contract: stk, To: user, Amount: big.NewInt(1)}, NewStakeRequest(stk, user, big.NewInt(1)))
	require.Equal(t, &StakeWithPermitRequest{Contract: stk, Amount: big.NewInt(1), Deadline: big.NewInt(2), Signature: sig}, NewStakeWithPermitRequest(stk, big.NewInt(1), big.NewInt(2), sig))
	require.Equal(t, &CooldownRequest{Contract: stk}, NewCooldownRequest(stk))
	require.Equal(t, &RedeemRequest{Contract: stk, To: user, Amount: big.NewInt(1)}, NewRedeemRequest(stk, user, big.NewInt(1)))
	require.Equal(t, &ClaimRewardsRequest{Contract: stk, To: user, Amount: big.NewInt(1)}, NewClaimRewardsRequest(stk, user, big.NewInt(1)))
	require.Equal(t, &ClaimRewardsAndRedeemRequest{Contract: stk, To: user, ClaimAmount: big.NewInt(1), RedeemAmount: big.NewInt(2)}, NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1), big.NewInt(2)))

	for _, tc := range []struct {
		req  interface{ Validate() error }
		want string
	}{
		{(*StakeRequest)(nil), "invalid request: request is nil"},
		{&StakeRequest{}, "invalid request: contract is nil"},
		{NewStakeRequest(zero, user, big.NewInt(1)), "invalid request: contract is the zero address"},
		{&StakeRequest{Contract: stk}, "invalid request: to is nil"},
		{NewStakeRequest(stk, zero, big.NewInt(1)), "invalid request: to is the zero address"},
		{&StakeRequest{Contract: stk, To: user}, "invalid request: amount is nil"},
		{NewStakeRequest(stk, user, tooBig), "invalid request: amount is out of uint256 range"},
		{(*StakeWithPermitRequest)(nil), "invalid request: request is nil"},
		{NewStakeWithPermitRequest(zero, big.NewInt(1), big.NewInt(1), sig), "invalid request: contract is the zero address"},
		{&StakeWithPermitRequest{Contract: stk}, "invalid request: amount is nil"},
		{NewStakeWithPermitRequest(stk, big.NewInt(-1), big.NewInt(1), sig), "invalid request: amount is out of uint256 range"},
		{&StakeWithPermitRequest{Contract: stk, Amount: big.NewInt(1)}, "invalid request: deadline is nil"},
		{NewStakeWithPermitRequest(stk, big.NewInt(1), tooBig, sig), "invalid request: deadline is out of uint256 range"},
		{NewStakeWithPermitRequest(stk, big.NewInt(1), big.NewInt(1), nil), "invalid request: signature is nil or empty"},
		{NewStakeWithPermitRequest(stk, big.NewInt(1), big.NewInt(1), &types.Signature{}), "invalid request: signature is nil or empty"},
		{(*CooldownRequest)(nil), "invalid request: request is nil"},
		{&CooldownRequest{}, "invalid request: contract is nil"},
		{NewCooldownRequest(zero), "invalid request: contract is the zero address"},
		{(*RedeemRequest)(nil), "invalid request: request is nil"},
		{NewRedeemRequest(zero, user, big.NewInt(1)), "invalid request: contract is the zero address"},
		{NewRedeemRequest(stk, zero, big.NewInt(1)), "invalid request: to is the zero address"},
		{&RedeemRequest{Contract: stk, To: user}, "invalid request: amount is nil"},
		{NewRedeemRequest(stk, user, new(big.Int).Add(maxRedeem, big.NewInt(1))), "invalid request: amount is out of uint104 range"},
		{(*ClaimRewardsRequest)(nil), "invalid request: request is nil"},
		{NewClaimRewardsRequest(stk, nil, big.NewInt(1)), "invalid request: to is nil"},
		{NewClaimRewardsRequest(stk, user, tooBig), "invalid request: amount is out of uint256 range"},
		{(*ClaimRewardsAndRedeemRequest)(nil), "invalid request: request is nil"},
		{NewClaimRewardsAndRedeemRequest(stk, zero, big.NewInt(1), big.NewInt(1)), "invalid request: to is the zero address"},
		{&ClaimRewardsAndRedeemRequest{Contract: stk, To: user}, "invalid request: claimAmount is nil"},
		{NewClaimRewardsAndRedeemRequest(stk, user, tooBig, big.NewInt(1)), "invalid request: claimAmount is out of uint256 range"},
		{NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1), nil), "invalid request: redeemAmount is nil"},
		{NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1), new(big.Int).Add(maxRedeem, big.NewInt(1))), "invalid request: redeemAmount is out of uint104 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.want)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewRedeemRequest(stk, user, maxRedeem).Validate())
	require.NoError(t, NewClaimRewardsRequest(stk, user, new(big.Int).Sub(tooBig, big.NewInt(1))).Validate())
	require.NoError(t, NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(0), maxRedeem).Validate())
	require.NoError(t, NewStakeWithPermitRequest(stk, big.NewInt(1), big.NewInt(1), sig).Validate())
}

func TestCooldownSnapshotStatus(t *testing.T) {
	cooldown := big.NewInt(172800)
	window := big.NewInt(172800)
	start := big.NewInt(1_800_000_000)
	snap := NewCooldownSnapshot(start, big.NewInt(1e18))

	for _, tc := range []struct {
		now  int64
		want CooldownStatus
	}{
		{1_800_000_000, CooldownPending},
		{1_800_172_799, CooldownPending},
		{1_800_172_800, CooldownRedeemable},
		{1_800_345_600, CooldownRedeemable},
		{1_800_345_601, CooldownExpired},
	} {
		require.Equal(t, tc.want, snap.Status(big.NewInt(tc.now), cooldown, window), tc.now)
	}

	require.Equal(t, CooldownNone, (*CooldownSnapshot)(nil).Status(start, cooldown, window))
	require.Equal(t, CooldownNone, NewCooldownSnapshot(big.NewInt(0), big.NewInt(1)).Status(start, cooldown, window))
	require.Equal(t, CooldownNone, NewCooldownSnapshot(start, big.NewInt(0)).Status(start, cooldown, window))
	require.Equal(t, CooldownNone, NewCooldownSnapshot(nil, nil).Status(start, cooldown, window))
	require.Equal(t, CooldownRedeemable, snap.Status(start, nil, nil))
	require.Equal(t, CooldownExpired, snap.Status(big.NewInt(1_800_000_001), nil, nil))
	require.Equal(t, CooldownPending, snap.Status(nil, cooldown, window))

	require.Equal(t, "none", CooldownNone.String())
	require.Equal(t, "pending", CooldownPending.String())
	require.Equal(t, "redeemable", CooldownRedeemable.String())
	require.Equal(t, "expired", CooldownExpired.String())
	require.Equal(t, "CooldownStatus(9)", CooldownStatus(9).String())
}
