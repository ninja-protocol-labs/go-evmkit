package safetymodule

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestStakedTokenUintReadsSendCallAndDecode(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(1234))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		call     func(c rpc.Client) (*big.Int, error)
	}{
		{"unstakeWindow", "0x359c4a96", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).UnstakeWindow(t.Context(), nil, NewStakedTokenRequest(stk))
		}},
		{"distributionEnd", "0x919cd40f", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).DistributionEnd(t.Context(), nil, NewStakedTokenRequest(stk))
		}},
		{"lowerBound", "0x6198e135", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).LowerBound(t.Context(), nil, NewStakedTokenRequest(stk))
		}},
		{"getCooldownSeconds", "0x616e0bf9", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).GetCooldownSeconds(t.Context(), nil, NewStakedTokenRequest(stk))
		}},
		{"getExchangeRate", "0xe6aa216c", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).GetExchangeRate(t.Context(), nil, NewStakedTokenRequest(stk))
		}},
		{"getMaxSlashablePercentage", "0xf34d96da", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).GetMaxSlashablePercentage(t.Context(), nil, NewStakedTokenRequest(stk))
		}},
		{"previewStake", "0x727a5d5700000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).PreviewStake(t.Context(), nil, NewPreviewStakeRequest(stk, big.NewInt(1000)))
		}},
		{"previewRedeem", "0x4cdad50600000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).PreviewRedeem(t.Context(), nil, NewPreviewRedeemRequest(stk, big.NewInt(1000)))
		}},
		{"getTotalRewardsBalance", "0x8dbefee2000000000000000000000000000000000000000000000000000000000000dead", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).GetTotalRewardsBalance(t.Context(), nil, NewAccountRequest(stk, user))
		}},
		{"stakerRewardsToClaim", "0x7e90d7ef000000000000000000000000000000000000000000000000000000000000dead", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).StakerRewardsToClaim(t.Context(), nil, NewAccountRequest(stk, user))
		}},
		{"getUserAssetData", "0x3373ee4c000000000000000000000000000000000000000000000000000000000000dead0000000000000000000000004da27a545c0c5b758a6ba100e3a049001de870f5", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).GetUserAssetData(t.Context(), nil, NewUserAssetDataRequest(stk, user, stk))
		}},
		{"nonces", "0xb9844d8d000000000000000000000000000000000000000000000000000000000000dead", func(c rpc.Client) (*big.Int, error) {
			return NewStakedAaveV3(c).Nonces(t.Context(), nil, NewAccountRequest(stk, user))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, stk.String(), call.To)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "latest", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
				return nil
			}).Once()

			got, err := tc.call(c)
			require.NoError(t, err)
			require.Equal(t, "1234", got.String())
		})
	}
}

func TestStakedTokenAddressBoolAndTupleReads(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	aave := types.MustNewAddressFromHex("0x7Fc66500c84A76Ad7e9c93437bFc5Ac33E2DDaE9")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	aaveWord, err := abi.Pack(abi.NewTypes(abi.Address), aave)
	require.NoError(t, err)
	index, _ := new(big.Int).SetString("26188194493197561654", 10)
	assetData, err := abi.Pack(abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint256), big.NewInt(1736111111111111), big.NewInt(1798874363), index)
	require.NoError(t, err)
	cooldownData, err := abi.Pack(abi.NewTypes(abi.Uint40, abi.Uint216), big.NewInt(1798870000), big.NewInt(5e17))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	results := map[string]string{
		"0x312f6b83": encoding.Hex.EncodePrefixed(aaveWord),
		"0x99248ea7": encoding.Hex.EncodePrefixed(aaveWord),
		"0x946776cd": encoding.Hex.EncodePrefixed(aaveWord),
		"0xf036bc68": "0x0000000000000000000000000000000000000000000000000000000000000001",
		"0xf11b81880000000000000000000000004da27a545c0c5b758a6ba100e3a049001de870f5": encoding.Hex.EncodePrefixed(assetData),
		"0x091030c3000000000000000000000000000000000000000000000000000000000000dead": encoding.Hex.EncodePrefixed(cooldownData),
		"0x3644e515": "0xabcd000000000000000000000000000000000000000000000000000000000000",
	}
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, stk.String(), call.To)
		result, ok := results[call.Data]
		require.True(t, ok, call.Data)
		*e.Result.(*string) = result
		return nil
	}).Times(7)
	s := NewStakedAaveV3(c)
	req := NewStakedTokenRequest(stk)

	staked, err := s.StakedToken(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, staked.Equal(aave))
	reward, err := s.RewardToken(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, reward.Equal(aave))
	vault, err := s.RewardsVault(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, vault.Equal(aave))
	slashing, err := s.InPostSlashingPeriod(t.Context(), nil, req)
	require.NoError(t, err)
	require.True(t, slashing)
	asset, err := s.Assets(t.Context(), nil, NewAssetRequest(stk, stk))
	require.NoError(t, err)
	require.Equal(t, *NewAssetData(big.NewInt(1736111111111111), big.NewInt(1798874363), index), *asset)
	cooldown, err := s.StakersCooldowns(t.Context(), nil, NewAccountRequest(stk, user))
	require.NoError(t, err)
	require.Equal(t, *NewCooldownSnapshot(big.NewInt(1798870000), big.NewInt(5e17)), *cooldown)
	separator, err := s.DomainSeparator(t.Context(), nil, req)
	require.NoError(t, err)
	require.Equal(t, "0xabcd000000000000000000000000000000000000000000000000000000000000", separator.String())
}

func TestStakedTokenReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	s := NewStakedAaveV3(mocks.NewClient(t))
	ctx := t.Context()
	opts := bind.NewCallOptions().WithFrom(stk)

	for name, call := range map[string]func() (any, error){
		"stakedToken":            func() (any, error) { return s.StakedToken(ctx, nil, &StakedTokenRequest{}) },
		"getExchangeRate":        func() (any, error) { return s.GetExchangeRate(ctx, nil, &StakedTokenRequest{}) },
		"inPostSlashingPeriod":   func() (any, error) { return s.InPostSlashingPeriod(ctx, nil, &StakedTokenRequest{}) },
		"domainSeparator":        func() (any, error) { return s.DomainSeparator(ctx, nil, &StakedTokenRequest{}) },
		"previewStake":           func() (any, error) { return s.PreviewStake(ctx, nil, &PreviewStakeRequest{}) },
		"previewRedeem":          func() (any, error) { return s.PreviewRedeem(ctx, nil, &PreviewRedeemRequest{}) },
		"getTotalRewardsBalance": func() (any, error) { return s.GetTotalRewardsBalance(ctx, nil, &AccountRequest{}) },
		"stakersCooldowns":       func() (any, error) { return s.StakersCooldowns(ctx, nil, &AccountRequest{}) },
		"assets":                 func() (any, error) { return s.Assets(ctx, nil, &AssetRequest{}) },
		"getUserAssetData":       func() (any, error) { return s.GetUserAssetData(ctx, nil, &UserAssetDataRequest{}) },
		"nonces":                 func() (any, error) { return s.Nonces(ctx, nil, &AccountRequest{}) },
		"callStake":              func() (any, error) { return nil, s.CallStake(ctx, opts, &StakeRequest{}) },
		"callStakeWithPermit":    func() (any, error) { return nil, s.CallStakeWithPermit(ctx, opts, &StakeWithPermitRequest{}) },
		"callCooldown":           func() (any, error) { return nil, s.CallCooldown(ctx, opts, &CooldownRequest{}) },
		"callRedeem":             func() (any, error) { return nil, s.CallRedeem(ctx, opts, &RedeemRequest{}) },
		"callClaimRewards":       func() (any, error) { return nil, s.CallClaimRewards(ctx, opts, &ClaimRewardsRequest{}) },
		"callClaimRewardsAndRedeem": func() (any, error) {
			return nil, s.CallClaimRewardsAndRedeem(ctx, opts, &ClaimRewardsAndRedeemRequest{})
		},
		"callClaimRewardsAndStake": func() (any, error) { return s.CallClaimRewardsAndStake(ctx, opts, &ClaimRewardsRequest{}) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "safetymodule: "+name+": invalid request: contract is nil", name)
	}
}

func TestStakedTokenCallsSimulateWithFrom(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	sv, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, sv, 0)
	require.NoError(t, err)
	restaked, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(777))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		result   string
		call     func(c rpc.Client, opts *bind.CallOptions) error
	}{
		{"callStake", "0xadc9772e000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", "0x", func(c rpc.Client, opts *bind.CallOptions) error {
			return NewStakedAaveV3(c).CallStake(t.Context(), opts, NewStakeRequest(stk, user, big.NewInt(1000)))
		}},
		{"callStakeWithPermit", "0xecd9ba8200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", "0x", func(c rpc.Client, opts *bind.CallOptions) error {
			return NewStakedAaveV3(c).CallStakeWithPermit(t.Context(), opts, NewStakeWithPermitRequest(stk, big.NewInt(1000), big.NewInt(1800000000), sig))
		}},
		{"callCooldown", "0x787a08a6", "0x", func(c rpc.Client, opts *bind.CallOptions) error {
			return NewStakedAaveV3(c).CallCooldown(t.Context(), opts, NewCooldownRequest(stk))
		}},
		{"callRedeem", "0x1e9a6950000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", "0x", func(c rpc.Client, opts *bind.CallOptions) error {
			return NewStakedAaveV3(c).CallRedeem(t.Context(), opts, NewRedeemRequest(stk, user, big.NewInt(1000)))
		}},
		{"callClaimRewards", "0x9a99b4f0000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", "0x", func(c rpc.Client, opts *bind.CallOptions) error {
			return NewStakedAaveV3(c).CallClaimRewards(t.Context(), opts, NewClaimRewardsRequest(stk, user, big.NewInt(1000)))
		}},
		{"callClaimRewardsAndRedeem", "0xeab52318000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000007d0", "0x", func(c rpc.Client, opts *bind.CallOptions) error {
			return NewStakedAaveV3(c).CallClaimRewardsAndRedeem(t.Context(), opts, NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1000), big.NewInt(2000)))
		}},
		{"callClaimRewardsAndStake", "0x955e18af000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", encoding.Hex.EncodePrefixed(restaked), func(c rpc.Client, opts *bind.CallOptions) error {
			got, err := NewStakedAaveV3(c).CallClaimRewardsAndStake(t.Context(), opts, NewClaimRewardsRequest(stk, user, big.NewInt(1000)))
			if err == nil {
				require.Equal(t, "777", got.String())
			}
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				call := e.Params.([]any)[0].(*rpc.CallArgs)
				require.Equal(t, stk.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Empty(t, call.Value)
				*e.Result.(*string) = tc.result
				return nil
			}).Once()
			require.NoError(t, tc.call(c, bind.NewCallOptions().WithFrom(user)))

			for _, o := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.ZeroAddress())} {
				err := tc.call(mocks.NewClient(t), o)
				require.ErrorIs(t, err, bind.ErrInvalidRequest)
				require.ErrorContains(t, err, "safetymodule: "+tc.name+": invalid request: opts.From is unset, and ")
			}

			err := tc.call(mocks.NewClient(t), bind.NewCallOptions().WithFrom(user).WithValue(big.NewInt(1)))
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "safetymodule: "+tc.name+": invalid request: value 1 sent to a nonpayable function")
		})
	}
}

func TestStakedTokenReadsRejectMalformedResult(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(7)
			s := NewStakedAaveV3(c)

			for name, call := range map[string]func() (any, error){
				"stakedToken": func() (any, error) { return s.StakedToken(t.Context(), nil, NewStakedTokenRequest(stk)) },
				"inPostSlashingPeriod": func() (any, error) {
					return s.InPostSlashingPeriod(t.Context(), nil, NewStakedTokenRequest(stk))
				},
				"getExchangeRate": func() (any, error) { return s.GetExchangeRate(t.Context(), nil, NewStakedTokenRequest(stk)) },
				"stakersCooldowns": func() (any, error) {
					return s.StakersCooldowns(t.Context(), nil, NewAccountRequest(stk, user))
				},
				"assets":          func() (any, error) { return s.Assets(t.Context(), nil, NewAssetRequest(stk, stk)) },
				"domainSeparator": func() (any, error) { return s.DomainSeparator(t.Context(), nil, NewStakedTokenRequest(stk)) },
				"callClaimRewardsAndStake": func() (any, error) {
					return s.CallClaimRewardsAndStake(t.Context(), bind.NewCallOptions().WithFrom(user), NewClaimRewardsRequest(stk, user, big.NewInt(1)))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "safetymodule: "+name+": ", name)
			}
		})
	}
}

func TestStakedTokenReadsMapRevertAndKeepTransportErrors(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	opts := bind.NewCallOptions().WithFrom(user)

	for _, tc := range []struct {
		reason string
		want   error
		call   func(c rpc.Client) error
	}{
		{"INVALID_ZERO_AMOUNT", ErrInvalidZeroAmount, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallStake(t.Context(), opts, NewStakeRequest(stk, user, big.NewInt(0)))
		}},
		{"SLASHING_ONGOING", ErrSlashingOngoing, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallStake(t.Context(), opts, NewStakeRequest(stk, user, big.NewInt(1)))
		}},
		{"ERC20: insufficient allowance", erc20.ErrInsufficientAllowance, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallStake(t.Context(), opts, NewStakeRequest(stk, user, big.NewInt(1)))
		}},
		{"INVALID_BALANCE_ON_COOLDOWN", ErrInvalidBalanceOnCooldown, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallCooldown(t.Context(), opts, NewCooldownRequest(stk))
		}},
		{"INSUFFICIENT_COOLDOWN", ErrInsufficientCooldown, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallRedeem(t.Context(), opts, NewRedeemRequest(stk, user, big.NewInt(1)))
		}},
		{"UNSTAKE_WINDOW_FINISHED", ErrUnstakeWindowFinished, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallClaimRewardsAndRedeem(t.Context(), opts, NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1), big.NewInt(1)))
		}},
		{"INVALID_ZERO_MAX_REDEEMABLE", ErrInvalidZeroMaxRedeemable, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallRedeem(t.Context(), opts, NewRedeemRequest(stk, user, big.NewInt(1)))
		}},
		{"ERC20: transfer amount exceeds balance", erc20.ErrInsufficientBalance, func(c rpc.Client) error {
			return NewStakedAaveV3(c).CallClaimRewards(t.Context(), opts, NewClaimRewardsRequest(stk, user, big.NewInt(1)))
		}},
		{"REWARD_TOKEN_IS_NOT_STAKED_TOKEN", ErrRewardTokenIsNotStakedToken, func(c rpc.Client) error {
			_, err := NewStakedAaveV3(c).CallClaimRewardsAndStake(t.Context(), opts, NewClaimRewardsRequest(stk, user, big.NewInt(1)))
			return err
		}},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
		err = tc.call(c)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.ErrorIs(t, err, revert, tc.reason)
	}

	dial := errors.New("dial tcp: connection refused")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	rate, err := NewStakedAaveV3(c).GetExchangeRate(t.Context(), nil, NewStakedTokenRequest(stk))
	require.Nil(t, rate)
	require.ErrorIs(t, err, dial)
	require.NotErrorIs(t, err, ErrUnknown)
}

func TestStakedTokenWritesSignAndSend(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	r, _ := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	sv, _ := new(big.Int).SetString("2222222222222222222222222222222222222222222222222222222222222222", 16)
	sig, err := types.NewSignatureFromRSV(r, sv, 0)
	require.NoError(t, err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(4).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		name string
		data string
		send func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"stake", "0xadc9772e000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).Stake(t.Context(), opts, NewStakeRequest(stk, user, big.NewInt(1000)))
		}},
		{"stakeWithPermit", "0xecd9ba8200000000000000000000000000000000000000000000000000000000000003e8000000000000000000000000000000000000000000000000000000006b49d200000000000000000000000000000000000000000000000000000000000000001b11111111111111111111111111111111111111111111111111111111111111112222222222222222222222222222222222222222222222222222222222222222", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).StakeWithPermit(t.Context(), opts, NewStakeWithPermitRequest(stk, big.NewInt(1000), big.NewInt(1800000000), sig))
		}},
		{"cooldown", "0x787a08a6", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).Cooldown(t.Context(), opts, NewCooldownRequest(stk))
		}},
		{"redeem", "0x1e9a6950000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).Redeem(t.Context(), opts, NewRedeemRequest(stk, user, big.NewInt(1000)))
		}},
		{"claimRewards", "0x9a99b4f0000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).ClaimRewards(t.Context(), opts, NewClaimRewardsRequest(stk, user, big.NewInt(1000)))
		}},
		{"claimRewardsAndRedeem", "0xeab52318000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e800000000000000000000000000000000000000000000000000000000000007d0", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).ClaimRewardsAndRedeem(t.Context(), opts, NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1000), big.NewInt(2000)))
		}},
		{"claimRewardsAndStake", "0x955e18af000000000000000000000000000000000000000000000000000000000000dead00000000000000000000000000000000000000000000000000000000000003e8", func(c rpc.Client, opts *bind.TransactOptions) (core.Transaction, error) {
			return NewStakedAaveV3(c).ClaimRewardsAndStake(t.Context(), opts, NewClaimRewardsRequest(stk, user, big.NewInt(1000)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw []byte
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()

			signed, err := tc.send(c, bind.NewTransactOptions(key, tmpl))
			require.NoError(t, err)
			require.Equal(t, uint64(4), signed.AddressNonce())

			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(stk))
			require.Equal(t, "0", dyn.Value.String())
			require.Equal(t, tc.data, encoding.Hex.EncodePrefixed(dyn.Data))
			got, err := decoded.Sender()
			require.NoError(t, err)
			require.True(t, got.Equal(sender))
		})
	}
}

func TestStakedTokenWritesRejectWithoutRPC(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	withValue := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(big.NewInt(1))
	s := NewStakedAaveV3(mocks.NewClient(t))
	ctx := t.Context()

	for name, send := range map[string]func(opts *bind.TransactOptions) (core.Transaction, error){
		"stake": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Stake(ctx, opts, NewStakeRequest(stk, user, big.NewInt(1)))
		},
		"cooldown": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Cooldown(ctx, opts, NewCooldownRequest(stk))
		},
		"redeem": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return s.Redeem(ctx, opts, NewRedeemRequest(stk, user, big.NewInt(1)))
		},
		"claimRewards": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return s.ClaimRewards(ctx, opts, NewClaimRewardsRequest(stk, user, big.NewInt(1)))
		},
		"claimRewardsAndRedeem": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return s.ClaimRewardsAndRedeem(ctx, opts, NewClaimRewardsAndRedeemRequest(stk, user, big.NewInt(1), big.NewInt(1)))
		},
		"claimRewardsAndStake": func(opts *bind.TransactOptions) (core.Transaction, error) {
			return s.ClaimRewardsAndStake(ctx, opts, NewClaimRewardsRequest(stk, user, big.NewInt(1)))
		},
	} {
		signed, err := send(withValue)
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.EqualError(t, err, "safetymodule: "+name+": invalid request: value 1 sent to a nonpayable function", name)

		signed, err = send(nil)
		require.Nil(t, signed, name)
		require.ErrorIs(t, err, bind.ErrInvalidOptions, name)
	}

	signed, err := s.Stake(ctx, nil, NewStakeRequest(types.ZeroAddress(), user, big.NewInt(1)))
	require.Nil(t, signed)
	require.EqualError(t, err, "safetymodule: stake: invalid request: contract is the zero address")
	signed, err = s.Redeem(ctx, nil, NewRedeemRequest(stk, user, new(big.Int).Lsh(big.NewInt(1), 104)))
	require.Nil(t, signed)
	require.EqualError(t, err, "safetymodule: redeem: invalid request: amount is out of uint104 range")
	signed, err = s.StakeWithPermit(ctx, nil, NewStakeWithPermitRequest(stk, big.NewInt(1), big.NewInt(1), nil))
	require.Nil(t, signed)
	require.EqualError(t, err, "safetymodule: stakeWithPermit: invalid request: signature is nil or empty")
}

func TestStakedTokenWritesMapEstimateRevert(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	user := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(5).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	for _, tc := range []struct {
		reason string
		want   error
		send   func(c rpc.Client) (core.Transaction, error)
	}{
		{"INSUFFICIENT_COOLDOWN", ErrInsufficientCooldown, func(c rpc.Client) (core.Transaction, error) {
			return NewStakedAaveV3(c).Redeem(t.Context(), bind.NewTransactOptions(key, tmpl), NewRedeemRequest(stk, user, big.NewInt(1)))
		}},
		{"ERC20: insufficient allowance", erc20.ErrInsufficientAllowance, func(c rpc.Client) (core.Transaction, error) {
			return NewStakedAaveV3(c).Stake(t.Context(), bind.NewTransactOptions(key, tmpl), NewStakeRequest(stk, user, big.NewInt(1)))
		}},
	} {
		packed, err := abi.Pack(abi.NewTypes(abi.String), tc.reason)
		require.NoError(t, err)
		revert := &rpc.ResponseError{Code: 3, Message: "execution reverted: " + tc.reason, Data: jsontext.Value(`"` + encoding.Hex.EncodePrefixed(append([]byte{0x08, 0xc3, 0x79, 0xa0}, packed...)) + `"`)}
		c := mocks.NewClient(t)
		c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, elems rpc.Elements) error {
			require.Equal(t, rpc.MethodETHEstimateGas, elems.GetMethod(0))
			return fmt.Errorf("rpc: %s: %w", rpc.MethodETHEstimateGas, revert)
		}).Once()

		signed, err := tc.send(c)
		require.Nil(t, signed, tc.reason)
		require.ErrorIs(t, err, tc.want, tc.reason)
		require.ErrorIs(t, err, revert, tc.reason)
	}
}

func TestStakedTokenWritesReturnSignedTxOnBroadcastFailure(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0x5afe))
	require.NoError(t, err)
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
		WithChainID(big.NewInt(1)).
		WithNonce(9).
		WithGasLimit(250_000).
		WithGasFeeCap(big.NewInt(2_000_000_000)).
		WithGasTipCap(big.NewInt(100_000_000))

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32000, Message: "insufficient funds for gas * price + value"}).Twice()

	signed, err := NewStakedAaveV3(c).Cooldown(t.Context(), bind.NewTransactOptions(key, tmpl), NewCooldownRequest(stk))
	require.ErrorContains(t, err, "safetymodule: cooldown: ")
	require.ErrorContains(t, err, "insufficient funds")
	require.NotErrorIs(t, err, ErrUnknown)
	require.NotNil(t, signed)
	require.Equal(t, uint64(9), signed.AddressNonce())
}

func TestStakedAaveV3PromotesERC20AndPermit(t *testing.T) {
	stk := types.MustNewAddressFromHex("0x4da27a545c0c5B758a6BA100e3a049001de870f5")
	owner := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	word, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		require.Equal(t, stk.String(), call.To)
		require.Equal(t, "0x70a08231000000000000000000000000000000000000000000000000000000000000dead", call.Data)
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
		return nil
	}).Once()

	s := NewStakedAaveV3(c)
	balance, err := s.BalanceOf(t.Context(), nil, erc20.NewBalanceOfRequest(stk, owner))
	require.NoError(t, err)
	require.Equal(t, "42", balance.String())
	require.NotNil(t, s.ERC2612Writer)
}
