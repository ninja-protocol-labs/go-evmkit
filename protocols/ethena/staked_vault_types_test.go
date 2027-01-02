package ethena

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestStakedVaultRequestValidate(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")

	require.Equal(t, &StakedVaultRequest{Contract: susde}, NewStakedVaultRequest(susde))

	for _, tc := range []struct {
		req  *StakedVaultRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&StakedVaultRequest{}, "invalid request: contract is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewStakedVaultRequest(susde).Validate())
}

func TestCooldownsRequestValidate(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	require.Equal(t, &CooldownsRequest{Contract: susde, User: user}, NewCooldownsRequest(susde, user))

	for _, tc := range []struct {
		req  *CooldownsRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&CooldownsRequest{}, "invalid request: contract is nil"},
		{NewCooldownsRequest(susde, nil), "invalid request: user is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewCooldownsRequest(susde, types.ZeroAddress()).Validate())
}

func TestCooldownAssetsRequestValidate(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &CooldownAssetsRequest{Contract: susde, Assets: big.NewInt(4)}, NewCooldownAssetsRequest(susde, big.NewInt(4)))

	for _, tc := range []struct {
		req  *CooldownAssetsRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&CooldownAssetsRequest{}, "invalid request: contract is nil"},
		{NewCooldownAssetsRequest(types.ZeroAddress(), big.NewInt(4)), "invalid request: contract is the zero address"},
		{NewCooldownAssetsRequest(susde, nil), "invalid request: assets is nil"},
		{NewCooldownAssetsRequest(susde, big.NewInt(-1)), "invalid request: assets is out of uint256 range"},
		{NewCooldownAssetsRequest(susde, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: assets is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewCooldownAssetsRequest(susde, big.NewInt(0)).Validate())
	require.NoError(t, NewCooldownAssetsRequest(susde, maxUint256).Validate())
}

func TestCooldownSharesRequestValidate(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	require.Equal(t, &CooldownSharesRequest{Contract: susde, Shares: big.NewInt(4)}, NewCooldownSharesRequest(susde, big.NewInt(4)))

	for _, tc := range []struct {
		req  *CooldownSharesRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&CooldownSharesRequest{}, "invalid request: contract is nil"},
		{NewCooldownSharesRequest(types.ZeroAddress(), big.NewInt(4)), "invalid request: contract is the zero address"},
		{NewCooldownSharesRequest(susde, nil), "invalid request: shares is nil"},
		{NewCooldownSharesRequest(susde, big.NewInt(-1)), "invalid request: shares is out of uint256 range"},
		{NewCooldownSharesRequest(susde, new(big.Int).Lsh(big.NewInt(1), 256)), "invalid request: shares is out of uint256 range"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewCooldownSharesRequest(susde, big.NewInt(0)).Validate())
	require.NoError(t, NewCooldownSharesRequest(susde, maxUint256).Validate())
}

func TestUnstakeRequestValidate(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")
	receiver := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	require.Equal(t, &UnstakeRequest{Contract: susde, Receiver: receiver}, NewUnstakeRequest(susde, receiver))

	for _, tc := range []struct {
		req  *UnstakeRequest
		want string
	}{
		{nil, "invalid request: request is nil"},
		{&UnstakeRequest{}, "invalid request: contract is nil"},
		{NewUnstakeRequest(types.ZeroAddress(), receiver), "invalid request: contract is the zero address"},
		{NewUnstakeRequest(susde, nil), "invalid request: receiver is nil"},
	} {
		err := tc.req.Validate()
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		require.EqualError(t, err, tc.want)
	}

	require.NoError(t, NewUnstakeRequest(susde, types.ZeroAddress()).Validate())
}

func TestNewStakedVaultResults(t *testing.T) {
	susde := types.MustNewAddressFromHex("0x9D39A5DE30e57443BfF2A8307A4256c8797A3497")

	require.Equal(t, &UserCooldown{CooldownEnd: big.NewInt(1), UnderlyingAmount: big.NewInt(2)}, NewUserCooldown(big.NewInt(1), big.NewInt(2)))
	require.Equal(t, &RewardsReceivedEvent{Contract: susde, Amount: big.NewInt(3)}, NewRewardsReceivedEvent(susde, big.NewInt(3)))
	require.Equal(t, &CooldownDurationUpdatedEvent{Contract: susde, PreviousDuration: big.NewInt(86400), NewDuration: big.NewInt(0)}, NewCooldownDurationUpdatedEvent(susde, big.NewInt(86400), big.NewInt(0)))
}
