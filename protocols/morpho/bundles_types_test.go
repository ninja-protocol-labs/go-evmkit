package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestBundleRequestsValidate(t *testing.T) {
	bundle := types.MustNewAddressFromHex("0x4D28D900e381eCE4B351302f1Abe588496793A2b")
	vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
	usdc := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	params := NewMarketParams(usdc, weth, weth, weth, big.NewInt(860_000_000_000_000_000))
	other := NewMarketParams(weth, usdc, weth, weth, big.NewInt(860_000_000_000_000_000))
	one := big.NewInt(1)
	zero := new(big.Int)
	deadline := big.NewInt(1_900_000_000)
	fee := NewReferralFee(ReferralFeePctFromBps(10), vault)
	idle := NewIdleAllocation(vault, vault, params, one, 0)
	foreign := NewIdleAllocation(vault, vault, other, one, 0)
	mixed := NewReallocation(vault, vault, other, vault, params, one, 0)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		msg  string
	}{
		{"deposit ok", NewVaultBundlesDepositRequest(bundle, vault, one, one, nil, fee, deadline), ""},
		{"deposit nil", (*VaultBundlesDepositRequest)(nil), "invalid request: request is nil"},
		{"deposit zero assets", NewVaultBundlesDepositRequest(bundle, vault, zero, one, nil, nil, deadline), "invalid request: assets 0 is nil, zero or not a uint256"},
		{"deposit zero max price", NewVaultBundlesDepositRequest(bundle, vault, one, zero, nil, nil, deadline), "invalid request: maxSharePriceE27 0 is nil, zero or not a uint256"},
		{"deposit bad permit kind", NewVaultBundlesDepositRequest(bundle, vault, one, one, &TokenPermit{Kind: 3}, nil, deadline), "invalid request: permit kind 3 is not None, ERC2612 or Permit2"},
		{"deposit nil deadline", NewVaultBundlesDepositRequest(bundle, vault, one, one, nil, nil, nil), "invalid request: deadline <nil> is nil or not a uint256"},
		{"deposit nil contract", NewVaultBundlesDepositRequest(nil, vault, one, one, nil, nil, deadline), "invalid request: contract is nil or the zero address"},
		{"deposit fee at 100%", NewVaultBundlesDepositRequest(bundle, vault, one, one, nil, NewReferralFee(ops.Pow10(18), vault), deadline), "invalid request: referral fee pct 1000000000000000000 is nil or not below 1e18"},
		{"deposit fee without recipient", NewVaultBundlesDepositRequest(bundle, vault, one, one, nil, NewReferralFee(one, types.ZeroAddress()), deadline), "invalid request: referral fee recipient is nil or the zero address"},
		{"deposit zero fee without recipient", NewVaultBundlesDepositRequest(bundle, vault, one, one, nil, NewReferralFee(zero, nil), deadline), ""},
		{"withdraw both", NewVaultBundlesWithdrawRequest(bundle, vault, one, one, nil, nil, deadline), "invalid request: exactly one of assets 1 and shares 1 must be zero"},
		{"withdraw bad permit", NewVaultBundlesWithdrawRequest(bundle, vault, one, zero, NewSharesPermit(nil, one, one, nil), nil, deadline), "invalid request: shares permit amount <nil>, nonce 1 or deadline 1 is nil or not a uint256"},
		{"migrate no dest", NewVaultBundlesMigrateRequest(bundle, vault, nil, one, zero, one, nil, nil, deadline), "invalid request: source or destination vault is nil or the zero address"},
		{"migrate zero price", NewVaultBundlesMigrateRequest(bundle, vault, vault, one, zero, zero, nil, nil, deadline), "invalid request: destMaxSharePriceE27 0 is nil, zero or not a uint256"},
		{"force withdraw ok", NewVaultExitForceWithdrawRequest(bundle, vault, vault, one, zero, nil, fee, deadline), ""},
		{"force withdraw no adapter", NewVaultExitForceWithdrawRequest(bundle, vault, nil, one, zero, nil, nil, deadline), "invalid request: vault or adapter is nil or the zero address"},
		{"in kind bad params", NewVaultExitInKindRedemptionRequest(bundle, vault, vault, []MarketParams{{}}, one, nil, deadline), "paramsList[0]: invalid request: market params has a nil address"},
		{"in kind zero", NewVaultExitInKindRedemptionRequest(bundle, vault, vault, nil, zero, nil, deadline), "invalid request: exitAssets 0 is nil, zero or not a uint256"},
		{"blue supply ok", NewBlueBundlesSupplyRequest(bundle, params, one, nil, fee, deadline), ""},
		{"blue supply nil params", NewBlueBundlesSupplyRequest(bundle, nil, one, nil, nil, deadline), "invalid request: market params is nil"},
		{"blue withdraw ok", NewBlueBundlesWithdrawRequest(bundle, params, zero, one, NewSignedAuthorization(zero, deadline, nil), []PublicAllocation{*idle, *NewReallocation(vault, vault, params, vault, params, one, 5)}, fee, deadline), ""},
		{"blue withdraw foreign allocation", NewBlueBundlesWithdrawRequest(bundle, params, one, zero, nil, []PublicAllocation{*foreign}, nil, deadline), "invalid request: reallocations[0] moves " + weth.String() + ", not the loan token " + usdc.String()},
		{"blue withdraw mixed allocation", NewBlueBundlesWithdrawRequest(bundle, params, one, zero, nil, []PublicAllocation{*mixed}, nil, deadline), "reallocations[0]: invalid request: allocation moves " + weth.String() + " into a " + usdc.String() + " market"},
		{"blue withdraw bad authorization", NewBlueBundlesWithdrawRequest(bundle, params, one, zero, NewSignedAuthorization(nil, deadline, nil), nil, nil, deadline), "invalid request: authorization nonce <nil> or deadline 1900000000 is nil or not a uint256"},
		{"borrow ok", NewBlueBundlesBorrowRequest(bundle, params, one, one, one, nil, nil, []PublicAllocation{*idle}, fee, deadline), ""},
		{"borrow nothing", NewBlueBundlesBorrowRequest(bundle, params, zero, zero, one, nil, nil, nil, nil, deadline), "invalid request: collateral and borrow are both zero"},
		{"borrow reallocations without borrow", NewBlueBundlesBorrowRequest(bundle, params, one, zero, one, nil, nil, []PublicAllocation{*idle}, nil, deadline), "invalid request: reallocations without a borrow"},
		{"borrow nil max ltv", NewBlueBundlesBorrowRequest(bundle, params, one, one, nil, nil, nil, nil, nil, deadline), "invalid request: maxLtv <nil> is nil or not a uint256"},
		{"borrow wide allocation", NewBlueBundlesBorrowRequest(bundle, params, one, one, one, nil, nil, []PublicAllocation{*NewIdleAllocation(vault, vault, params, new(big.Int).Lsh(one, 128), 0)}, nil, deadline), "reallocations[0]: invalid request: allocation assets 340282366920938463463374607431768211456 is nil or not a uint128"},
		{"repay ok", NewBlueBundlesRepayRequest(bundle, params, zero, ops.MaxUint(256), one, one, ops.MaxUint(256), nil, nil, fee, deadline), ""},
		{"repay both", NewBlueBundlesRepayRequest(bundle, params, one, one, one, zero, one, nil, nil, nil, deadline), "invalid request: both repay assets 1 and repay shares 1 are set"},
		{"repay nothing", NewBlueBundlesRepayRequest(bundle, params, zero, zero, one, zero, one, nil, nil, nil, deadline), "invalid request: repay and collateral are all zero"},
		{"repay over max", NewBlueBundlesRepayRequest(bundle, params, big.NewInt(2), zero, one, zero, one, nil, nil, nil, deadline), "invalid request: repay assets 2 plus fee 0 exceed max repay assets 1"},
		{"repay max misses the fee", NewBlueBundlesRepayRequest(bundle, params, big.NewInt(9_900), zero, big.NewInt(9_999), zero, one, nil, nil, NewReferralFee(ReferralFeePctFromBps(100), vault), deadline), "invalid request: repay assets 9900 plus fee 100 exceed max repay assets 9999"},
		{"repay max covers the fee", NewBlueBundlesRepayRequest(bundle, params, big.NewInt(9_900), zero, big.NewInt(10_000), zero, one, nil, nil, NewReferralFee(ReferralFeePctFromBps(100), vault), deadline), ""},
		{"migrate ok", NewBlueBundlesMigrateRequest(bundle, params, params, one, nil, nil, nil, deadline), ""},
		{"migrate other tokens", NewBlueBundlesMigrateRequest(bundle, params, other, one, nil, nil, nil, deadline), "invalid request: source and destination markets have different loan or collateral tokens"},
		{"borrow under penalty", NewBlueBundlesBorrowRequest(bundle, params, one, one, one, nil, nil, []PublicAllocation{*NewIdleAllocation(vault, vault, params, big.NewInt(200), 10_000_000_000_000_000)}, nil, deadline), "invalid request: reallocation penalty 2 exceeds the borrowed assets 1"},
		{"borrow equal to penalty", NewBlueBundlesBorrowRequest(bundle, params, one, big.NewInt(2), one, nil, nil, []PublicAllocation{*NewIdleAllocation(vault, vault, params, big.NewInt(200), 10_000_000_000_000_000)}, nil, deadline), ""},
		{"borrow under penalties rounded each", NewBlueBundlesBorrowRequest(bundle, params, one, one, one, nil, nil, []PublicAllocation{*NewIdleAllocation(vault, vault, params, one, 10_000_000_000_000_000), *NewIdleAllocation(vault, vault, params, one, 10_000_000_000_000_000)}, nil, deadline), "invalid request: reallocation penalty 2 exceeds the borrowed assets 1"},
		{"withdraw under penalty", NewBlueBundlesWithdrawRequest(bundle, params, one, zero, nil, []PublicAllocation{*NewIdleAllocation(vault, vault, params, big.NewInt(200), 10_000_000_000_000_000)}, nil, deadline), "invalid request: reallocation penalty 2 exceeds the withdrawn assets 1"},
		{"withdraw shares with penalty", NewBlueBundlesWithdrawRequest(bundle, params, zero, one, nil, []PublicAllocation{*NewIdleAllocation(vault, vault, params, big.NewInt(200), 10_000_000_000_000_000)}, nil, deadline), ""},
		{"allocation ok", NewPublicAllocationRequest(bundle, idle), ""},
		{"allocation penalty at 1e18", NewPublicAllocationRequest(bundle, NewIdleAllocation(vault, vault, params, one, 1_000_000_000_000_000_000)), ""},
		{"allocation penalty over 1e18", NewPublicAllocationRequest(bundle, NewIdleAllocation(vault, vault, params, one, 1_000_000_000_000_000_001)), "invalid request: allocation penalty 1000000000000000001 exceeds 1e18"},
		{"reallocation penalty over 1e18", NewPublicAllocationRequest(bundle, NewReallocation(vault, vault, params, vault, params, one, 1_000_000_000_000_000_001)), "invalid request: allocation penalty 1000000000000000001 exceeds 1e18"},
		{"allocation nil", NewPublicAllocationRequest(bundle, nil), "invalid request: allocation is nil"},
		{"allocation no source", NewPublicAllocationRequest(bundle, NewReallocation(vault, nil, params, vault, params, one, 0)), "invalid request: allocation source adapter is nil or the zero address"},
		{"allocation no vault", NewPublicAllocationRequest(bundle, NewIdleAllocation(nil, vault, params, one, 0)), "invalid request: allocation vault or adapter is nil or the zero address"},
		{"market request ok", NewPublicAllocatorMarketRequest(bundle, vault, types.NewHashFromBytes(make([]byte, 32))), ""},
		{"market request nil id", NewPublicAllocatorMarketRequest(bundle, vault, nil), "invalid request: contract, vault or id is nil"},
		{"adapter request nil", NewPublicAllocatorAdapterRequest(bundle, vault, nil), "invalid request: contract, vault or adapter is nil"},
	} {
		err := tc.req.Validate()
		if tc.msg == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, tc.msg, tc.name)
	}
}

func TestTokenPermitsRejectEmptySignatures(t *testing.T) {
	_, err := NewERC2612TokenPermit(big.NewInt(1), nil)
	require.EqualError(t, err, "morpho: newERC2612TokenPermit: invalid request: signature is nil or empty")
	_, err = NewPermit2TokenPermit(big.NewInt(1), big.NewInt(1), &types.Signature{})
	require.EqualError(t, err, "morpho: newPermit2TokenPermit: invalid request: signature is nil or empty")
	r, ok := new(big.Int).SetString("1111111111111111111111111111111111111111111111111111111111111111", 16)
	require.True(t, ok)
	sig, err := types.NewSignatureFromRSV(r, r, 1)
	require.NoError(t, err)
	_, err = NewERC2612TokenPermit(nil, sig)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewPermit2TokenPermit(big.NewInt(-1), big.NewInt(1), sig)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}
