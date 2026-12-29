package morpho

import (
	"context"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestBundlesSimulateAndSendAsTheSigner(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	bundle := types.MustNewAddressFromHex("0x4D28D900e381eCE4B351302f1Abe588496793A2b")
	vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
	other := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	params := NewMarketParams(other, other, other, other, big.NewInt(860_000_000_000_000_000))
	dest := NewMarketParams(other, other, other, other, big.NewInt(915_000_000_000_000_000))
	amount := big.NewInt(10_000)
	none := new(big.Int)
	deadline := big.NewInt(1_900_000_000)
	fee := NewReferralFee(ReferralFeePctFromBps(10), sender)
	price := ops.Pow10(15)
	maxLtv := big.NewInt(800_000_000_000_000_000)

	deposit, err := EncodeVaultBundlesDeposit(vault, amount, price, nil, fee, deadline)
	require.NoError(t, err)
	withdraw, err := EncodeVaultBundlesWithdraw(vault, none, amount, nil, fee, deadline)
	require.NoError(t, err)
	migrate, err := EncodeVaultBundlesMigrate(vault, other, amount, none, price, nil, nil, deadline)
	require.NoError(t, err)
	force, err := EncodeVaultExitForceWithdraw(vault, other, amount, none, nil, fee, deadline)
	require.NoError(t, err)
	inKind, err := EncodeVaultExitInKindRedemption(vault, other, []MarketParams{*params}, amount, nil, deadline)
	require.NoError(t, err)
	supply, err := EncodeBlueBundlesSupply(params, amount, nil, fee, deadline)
	require.NoError(t, err)
	blueWithdraw, err := EncodeBlueBundlesWithdraw(params, none, amount, nil, nil, fee, deadline)
	require.NoError(t, err)
	borrow, err := EncodeBlueBundlesSupplyCollateralAndBorrow(params, amount, amount, maxLtv, nil, nil, nil, fee, deadline)
	require.NoError(t, err)
	repay, err := EncodeBlueBundlesRepayAndWithdrawCollateral(params, none, ops.MaxUint(256), amount, amount, maxLtv, nil, nil, fee, deadline)
	require.NoError(t, err)
	blueMigrate, err := EncodeBlueBundlesMigrateBorrowPosition(params, dest, maxLtv, nil, nil, fee, deadline)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		value    *big.Int
		call     func(b *Bundles, opts *bind.CallOptions) error
		send     func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error)
	}{
		{"vaultBundlesDeposit", deposit, amount, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallVaultBundlesDeposit(t.Context(), opts, NewVaultBundlesDepositRequest(bundle, vault, amount, price, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.VaultBundlesDeposit(t.Context(), opts, NewVaultBundlesDepositRequest(bundle, vault, amount, price, nil, fee, deadline))
		}},
		{"vaultBundlesWithdraw", withdraw, nil, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallVaultBundlesWithdraw(t.Context(), opts, NewVaultBundlesWithdrawRequest(bundle, vault, none, amount, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.VaultBundlesWithdraw(t.Context(), opts, NewVaultBundlesWithdrawRequest(bundle, vault, none, amount, nil, fee, deadline))
		}},
		{"vaultBundlesMigrate", migrate, nil, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallVaultBundlesMigrate(t.Context(), opts, NewVaultBundlesMigrateRequest(bundle, vault, other, amount, none, price, nil, nil, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.VaultBundlesMigrate(t.Context(), opts, NewVaultBundlesMigrateRequest(bundle, vault, other, amount, none, price, nil, nil, deadline))
		}},
		{"vaultExitForceWithdraw", force, nil, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallVaultExitForceWithdraw(t.Context(), opts, NewVaultExitForceWithdrawRequest(bundle, vault, other, amount, none, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.VaultExitForceWithdraw(t.Context(), opts, NewVaultExitForceWithdrawRequest(bundle, vault, other, amount, none, nil, fee, deadline))
		}},
		{"vaultExitInKindRedemption", inKind, nil, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallVaultExitInKindRedemption(t.Context(), opts, NewVaultExitInKindRedemptionRequest(bundle, vault, other, []MarketParams{*params}, amount, nil, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.VaultExitInKindRedemption(t.Context(), opts, NewVaultExitInKindRedemptionRequest(bundle, vault, other, []MarketParams{*params}, amount, nil, deadline))
		}},
		{"blueBundlesSupply", supply, amount, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallBlueBundlesSupply(t.Context(), opts, NewBlueBundlesSupplyRequest(bundle, params, amount, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.BlueBundlesSupply(t.Context(), opts, NewBlueBundlesSupplyRequest(bundle, params, amount, nil, fee, deadline))
		}},
		{"blueBundlesWithdraw", blueWithdraw, nil, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallBlueBundlesWithdraw(t.Context(), opts, NewBlueBundlesWithdrawRequest(bundle, params, none, amount, nil, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.BlueBundlesWithdraw(t.Context(), opts, NewBlueBundlesWithdrawRequest(bundle, params, none, amount, nil, nil, fee, deadline))
		}},
		{"blueBundlesSupplyCollateralAndBorrow", borrow, amount, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallBlueBundlesSupplyCollateralAndBorrow(t.Context(), opts, NewBlueBundlesBorrowRequest(bundle, params, amount, amount, maxLtv, nil, nil, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.BlueBundlesSupplyCollateralAndBorrow(t.Context(), opts, NewBlueBundlesBorrowRequest(bundle, params, amount, amount, maxLtv, nil, nil, nil, fee, deadline))
		}},
		{"blueBundlesRepayAndWithdrawCollateral", repay, amount, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallBlueBundlesRepayAndWithdrawCollateral(t.Context(), opts, NewBlueBundlesRepayRequest(bundle, params, none, ops.MaxUint(256), amount, amount, maxLtv, nil, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.BlueBundlesRepayAndWithdrawCollateral(t.Context(), opts, NewBlueBundlesRepayRequest(bundle, params, none, ops.MaxUint(256), amount, amount, maxLtv, nil, nil, fee, deadline))
		}},
		{"blueBundlesMigrateBorrowPosition", blueMigrate, nil, func(b *Bundles, opts *bind.CallOptions) error {
			return b.CallBlueBundlesMigrateBorrowPosition(t.Context(), opts, NewBlueBundlesMigrateRequest(bundle, params, dest, maxLtv, nil, nil, fee, deadline))
		}, func(b *Bundles, opts *bind.TransactOptions) (core.Transaction, error) {
			return b.BlueBundlesMigrateBorrowPosition(t.Context(), opts, NewBlueBundlesMigrateRequest(bundle, params, dest, maxLtv, nil, nil, fee, deadline))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, bundle.String(), call.To)
				require.Equal(t, sender.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				*e.Result.(*string) = "0x"
				return nil
			}).Once()
			opts := bind.NewCallOptions().WithFrom(sender)
			if tc.value != nil {
				opts = opts.WithValue(tc.value)
			}
			require.NoError(t, tc.call(NewBundles(c), opts))

			var raw []byte
			c = mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHSendRawTransaction, e.Method)
				raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
				require.NoError(t, err)
				*e.Result.(*string) = core.Keccak256(raw).String()
				return nil
			}).Once()
			tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).
				WithChainID(big.NewInt(8453)).
				WithNonce(3).
				WithGasLimit(600_000).
				WithGasFeeCap(big.NewInt(30_000_000_000)).
				WithGasTipCap(big.NewInt(1_000_000_000))
			sendOpts := bind.NewTransactOptions(key, tmpl)
			if tc.value != nil {
				sendOpts = sendOpts.WithValue(tc.value)
			}
			signed, err := tc.send(NewBundles(c), sendOpts)
			require.NoError(t, err)
			hash, err := signed.Hash()
			require.NoError(t, err)
			require.True(t, hash.Equal(core.Keccak256(raw)))
			decoded, err := core.DecodeTransaction(raw)
			require.NoError(t, err)
			dyn, ok := decoded.(*core.DynamicFeeTx)
			require.True(t, ok)
			require.True(t, dyn.To.Equal(bundle))
			require.Zero(t, dyn.Value.Cmp(ops.BigOrZero(tc.value)))
			require.Equal(t, tc.calldata, dyn.Data)
		})
	}
}

func TestPublicAllocatorReadsAndReallocates(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11))
	require.NoError(t, err)
	sender := core.PubkeyToAddress(key.PublicKey())
	allocator := types.MustNewAddressFromHex("0xAED282B8aD9257BB1272e93aE63A32A53621e412")
	vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
	adapter := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	params := NewMarketParams(adapter, adapter, adapter, adapter, big.NewInt(1))
	id := types.MustNewHashFromHex("0x8793cf302b8ffd655ab97bd1c695dbd967807e8367a65cb2f4edaf1380ba1bda")
	opts := bind.NewCallOptions().WithFrom(sender).WithBlock("0x1b4")
	idle := NewIdleAllocation(vault, adapter, params, big.NewInt(2000), 500_000_000_000_000)

	capCall, err := EncodePublicAllocatorAbsoluteCap(vault, id)
	require.NoError(t, err)
	pullCall, err := EncodePublicAllocatorCanPullFromMarket(vault, id)
	require.NoError(t, err)
	activeCall, err := EncodePublicAllocatorIsActiveAdapter(vault, adapter)
	require.NoError(t, err)
	dataCall, err := EncodePublicAllocatorVaultData(vault)
	require.NoError(t, err)
	allocateCall, err := EncodePublicAllocatorReallocate(idle)
	require.NoError(t, err)
	capWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(5_000_000))
	require.NoError(t, err)
	trueWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	dataWords, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Uint64), true, uint64(500_000_000_000_000))
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(a *PublicAllocator) (any, error)
		want     string
	}{
		{"absoluteCap", capCall, capWord, func(a *PublicAllocator) (any, error) {
			return a.GetAbsoluteCap(t.Context(), opts, NewPublicAllocatorMarketRequest(allocator, vault, id))
		}, "5000000"},
		{"canPullFromMarket", pullCall, trueWord, func(a *PublicAllocator) (any, error) {
			return a.CanPullFromMarket(t.Context(), opts, NewPublicAllocatorMarketRequest(allocator, vault, id))
		}, "true"},
		{"isActiveAdapter", activeCall, trueWord, func(a *PublicAllocator) (any, error) {
			return a.IsActiveAdapter(t.Context(), opts, NewPublicAllocatorAdapterRequest(allocator, vault, adapter))
		}, "true"},
		{"vaultData", dataCall, dataWords, func(a *PublicAllocator) (any, error) {
			d, err := a.GetVaultData(t.Context(), opts, NewPublicAllocatorVaultRequest(allocator, vault))
			if err != nil {
				return nil, err
			}
			return *d, nil
		}, "{true 500000000000000}"},
		{"callReallocate", allocateCall, nil, func(a *PublicAllocator) (any, error) {
			return "done", a.CallReallocate(t.Context(), opts, NewPublicAllocationRequest(allocator, idle))
		}, "done"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, allocator.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()
			got, err := tc.call(NewPublicAllocator(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}

	var raw []byte
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err = encoding.Hex.Decode(e.Params.([]any)[0].(string))
		require.NoError(t, err)
		*e.Result.(*string) = core.Keccak256(raw).String()
		return nil
	}).Once()
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(big.NewInt(8453)).WithNonce(1).WithGasLimit(500_000).WithGasFeeCap(big.NewInt(2)).WithGasTipCap(big.NewInt(1))
	_, err = NewPublicAllocator(c).Reallocate(t.Context(), bind.NewTransactOptions(key, tmpl), NewPublicAllocationRequest(allocator, idle))
	require.NoError(t, err)
	decoded, err := core.DecodeTransaction(raw)
	require.NoError(t, err)
	dyn, ok := decoded.(*core.DynamicFeeTx)
	require.True(t, ok)
	require.True(t, dyn.To.Equal(allocator))
	require.Equal(t, allocateCall, dyn.Data)
}

func TestBundlesRejectBadInputAndMapReverts(t *testing.T) {
	bundle := types.MustNewAddressFromHex("0x4D28D900e381eCE4B351302f1Abe588496793A2b")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	params := NewMarketParams(user, user, user, user, big.NewInt(1))
	one := big.NewInt(1)
	two := big.NewInt(2)
	deadline := big.NewInt(1_900_000_000)
	ctx := t.Context()
	var b IBundles = NewBundles(mocks.NewClient(t))
	var a IPublicAllocator = NewPublicAllocator(mocks.NewClient(t))

	for _, opts := range []*bind.CallOptions{nil, bind.NewCallOptions(), bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil))} {
		err := b.CallBlueBundlesSupply(ctx, opts, NewBlueBundlesSupplyRequest(bundle, params, one, nil, nil, deadline))
		require.EqualError(t, err, "morpho: callBlueBundlesSupply: invalid request: opts.From is unset, and the bundle acts for msg.sender")
		err = a.CallReallocate(ctx, opts, NewPublicAllocationRequest(bundle, NewIdleAllocation(user, user, params, one, 0)))
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
	}

	from := bind.NewCallOptions().WithFrom(user)
	permit := &TokenPermit{Kind: PermitKindERC2612}
	require.EqualError(t, b.CallBlueBundlesSupply(ctx, bind.NewCallOptions().WithFrom(user).WithValue(two), NewBlueBundlesSupplyRequest(bundle, params, one, nil, nil, deadline)), "morpho: callBlueBundlesSupply: invalid request: value 2 differs from the amount 1 it wraps")
	require.EqualError(t, b.CallBlueBundlesSupply(ctx, bind.NewCallOptions().WithFrom(user).WithValue(one), NewBlueBundlesSupplyRequest(bundle, params, one, permit, nil, deadline)), "morpho: callBlueBundlesSupply: invalid request: value 1 sent with a permit, which the bundle rejects")
	require.EqualError(t, b.CallVaultBundlesWithdraw(ctx, bind.NewCallOptions().WithFrom(user).WithValue(one), NewVaultBundlesWithdrawRequest(bundle, user, one, new(big.Int), nil, nil, deadline)), "morpho: callVaultBundlesWithdraw: invalid request: value 1 sent to a nonpayable function")

	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb0b))
	require.NoError(t, err)
	valued := bind.NewTransactOptions(key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(one)
	_, err = b.BlueBundlesMigrateBorrowPosition(ctx, valued, NewBlueBundlesMigrateRequest(bundle, params, params, one, nil, nil, nil, deadline))
	require.EqualError(t, err, "morpho: blueBundlesMigrateBorrowPosition: invalid request: value 1 sent to a nonpayable function")
	_, err = b.BlueBundlesRepayAndWithdrawCollateral(ctx, valued, NewBlueBundlesRepayRequest(bundle, params, new(big.Int), ops.MaxUint(256), two, new(big.Int), ops.MaxUint(256), nil, nil, nil, deadline))
	require.EqualError(t, err, "morpho: blueBundlesRepayAndWithdrawCollateral: invalid request: value 1 differs from the amount 2 it wraps")
	_, err = a.Reallocate(ctx, valued, NewPublicAllocationRequest(bundle, NewIdleAllocation(user, user, params, one, 0)))
	require.EqualError(t, err, "morpho: reallocate: invalid request: value 1 sent to a nonpayable function")
	_, err = a.GetVaultData(ctx, nil, NewPublicAllocatorVaultRequest(bundle, nil))
	require.EqualError(t, err, "morpho: vaultData: invalid request: contract or vault is nil")

	ltv, err := abi.NewError("LtvExceeded", nil).Encode()
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(ltv) + `"`)})).Once()
	err = NewBundles(c).CallBlueBundlesSupplyCollateralAndBorrow(ctx, from, NewBlueBundlesBorrowRequest(bundle, params, one, one, one, nil, nil, nil, nil, deadline))
	require.ErrorIs(t, err, ErrLtvExceeded)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	unauthorized, err := abi.NewError("Error", abi.NewTypes(abi.String)).Encode("unauthorized")
	require.NoError(t, err)
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: []byte(`"` + encoding.Hex.EncodePrefixed(unauthorized) + `"`)})).Once()
	err = NewBundles(c).CallBlueBundlesWithdraw(ctx, from, NewBlueBundlesWithdrawRequest(bundle, params, one, new(big.Int), nil, nil, nil, deadline))
	require.ErrorIs(t, err, ErrUnauthorized)
}
