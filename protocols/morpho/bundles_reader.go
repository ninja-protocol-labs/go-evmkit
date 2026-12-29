package morpho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBundlesReader = (*BundlesReader)(nil)

// IBundlesReader simulates the VaultBundlesV1, VaultExitBundlesV1 and BlueBundlesV1 entrypoints, which return nothing, so a nil error means the call would succeed.
type IBundlesReader interface {
	CallVaultBundlesDeposit(ctx context.Context, opts *bind.CallOptions, req *VaultBundlesDepositRequest) error
	CallVaultBundlesWithdraw(ctx context.Context, opts *bind.CallOptions, req *VaultBundlesWithdrawRequest) error
	CallVaultBundlesMigrate(ctx context.Context, opts *bind.CallOptions, req *VaultBundlesMigrateRequest) error
	CallVaultExitForceWithdraw(ctx context.Context, opts *bind.CallOptions, req *VaultExitForceWithdrawRequest) error
	CallVaultExitInKindRedemption(ctx context.Context, opts *bind.CallOptions, req *VaultExitInKindRedemptionRequest) error
	CallBlueBundlesSupply(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesSupplyRequest) error
	CallBlueBundlesWithdraw(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesWithdrawRequest) error
	CallBlueBundlesSupplyCollateralAndBorrow(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesBorrowRequest) error
	CallBlueBundlesRepayAndWithdrawCollateral(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesRepayRequest) error
	CallBlueBundlesMigrateBorrowPosition(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesMigrateRequest) error
}

// BundlesReader simulates Morpho bundle calls over a Client.
type BundlesReader struct {
	c rpc.Client
}

func NewBundlesReader(c rpc.Client) *BundlesReader {
	return &BundlesReader{
		c: c,
	}
}

// CallVaultBundlesDeposit simulates vaultBundlesV1Deposit as opts.From, which pays req.Assets, or opts.Value of native token when the vault asset is the wrapped native token.
func (r *BundlesReader) CallVaultBundlesDeposit(ctx context.Context, opts *bind.CallOptions, req *VaultBundlesDepositRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callVaultBundlesDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callVaultBundlesDeposit: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return fmt.Errorf("morpho: callVaultBundlesDeposit: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.Assets) != 0 {
			return fmt.Errorf("morpho: callVaultBundlesDeposit: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.Assets)
		}
	}

	calldata, err := EncodeVaultBundlesDeposit(req.Vault, req.Assets, req.MaxSharePriceE27, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callVaultBundlesDeposit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callVaultBundlesDeposit: %w", MapRevertError(err))
	}

	return nil
}

// CallVaultBundlesWithdraw simulates vaultBundlesV1Withdraw as opts.From, whose shares the bundle spends.
func (r *BundlesReader) CallVaultBundlesWithdraw(ctx context.Context, opts *bind.CallOptions, req *VaultBundlesWithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callVaultBundlesWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callVaultBundlesWithdraw: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callVaultBundlesWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultBundlesWithdraw(req.Vault, req.Assets, req.Shares, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callVaultBundlesWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callVaultBundlesWithdraw: %w", MapRevertError(err))
	}

	return nil
}

// CallVaultBundlesMigrate simulates vaultBundlesV1Migrate as opts.From, whose source vault shares the bundle spends.
func (r *BundlesReader) CallVaultBundlesMigrate(ctx context.Context, opts *bind.CallOptions, req *VaultBundlesMigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callVaultBundlesMigrate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callVaultBundlesMigrate: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callVaultBundlesMigrate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultBundlesMigrate(req.SourceVault, req.DestVault, req.Assets, req.Shares, req.DestMaxSharePriceE27, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callVaultBundlesMigrate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callVaultBundlesMigrate: %w", MapRevertError(err))
	}

	return nil
}

// CallVaultExitForceWithdraw simulates vaultExitBundlesV1ForceWithdrawVaultV2 as opts.From, whose shares the bundle spends and who pays the force deallocation penalty.
func (r *BundlesReader) CallVaultExitForceWithdraw(ctx context.Context, opts *bind.CallOptions, req *VaultExitForceWithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callVaultExitForceWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callVaultExitForceWithdraw: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callVaultExitForceWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultExitForceWithdraw(req.Vault, req.Adapter, req.ExitAssets, req.MinSharePriceE27, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callVaultExitForceWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callVaultExitForceWithdraw: %w", MapRevertError(err))
	}

	return nil
}

// CallVaultExitInKindRedemption simulates vaultExitBundlesV1InKindRedemptionVaultV2 as opts.From, whose shares the bundle spends.
func (r *BundlesReader) CallVaultExitInKindRedemption(ctx context.Context, opts *bind.CallOptions, req *VaultExitInKindRedemptionRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callVaultExitInKindRedemption: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callVaultExitInKindRedemption: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callVaultExitInKindRedemption: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultExitInKindRedemption(req.Vault, req.Adapter, req.ParamsList, req.ExitAssets, req.Permit, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callVaultExitInKindRedemption: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callVaultExitInKindRedemption: %w", MapRevertError(err))
	}

	return nil
}

// CallBlueBundlesSupply simulates blueBundlesV1Supply as opts.From, which pays req.Assets, or opts.Value of native token when the loan token is the wrapped native token.
func (r *BundlesReader) CallBlueBundlesSupply(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesSupplyRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesSupply: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callBlueBundlesSupply: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return fmt.Errorf("morpho: callBlueBundlesSupply: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.Assets) != 0 {
			return fmt.Errorf("morpho: callBlueBundlesSupply: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.Assets)
		}
	}

	calldata, err := EncodeBlueBundlesSupply(req.Params, req.Assets, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callBlueBundlesSupply: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesSupply: %w", MapRevertError(err))
	}

	return nil
}

// CallBlueBundlesWithdraw simulates blueBundlesV1Withdraw as opts.From, which must have authorized the bundle on Morpho Blue unless req.Authorization does.
func (r *BundlesReader) CallBlueBundlesWithdraw(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesWithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callBlueBundlesWithdraw: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callBlueBundlesWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueBundlesWithdraw(req.Params, req.Assets, req.Shares, req.Authorization, req.Reallocations, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callBlueBundlesWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesWithdraw: %w", MapRevertError(err))
	}

	return nil
}

// CallBlueBundlesSupplyCollateralAndBorrow simulates blueBundlesV1SupplyCollateralAndBorrow as opts.From, which pays the collateral, or opts.Value when it is the wrapped native token, and must authorize the bundle to borrow.
func (r *BundlesReader) CallBlueBundlesSupplyCollateralAndBorrow(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesBorrowRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesSupplyCollateralAndBorrow: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callBlueBundlesSupplyCollateralAndBorrow: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return fmt.Errorf("morpho: callBlueBundlesSupplyCollateralAndBorrow: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.CollateralAssets) != 0 {
			return fmt.Errorf("morpho: callBlueBundlesSupplyCollateralAndBorrow: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.CollateralAssets)
		}
	}

	calldata, err := EncodeBlueBundlesSupplyCollateralAndBorrow(req.Params, req.CollateralAssets, req.BorrowAssets, req.MaxLtv, req.Permit, req.Authorization, req.Reallocations, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callBlueBundlesSupplyCollateralAndBorrow: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesSupplyCollateralAndBorrow: %w", MapRevertError(err))
	}

	return nil
}

// CallBlueBundlesRepayAndWithdrawCollateral simulates blueBundlesV1RepayAndWithdrawCollateral as opts.From, which pays req.MaxRepayAssets, or opts.Value when the loan token is the wrapped native token, and gets the rest back.
func (r *BundlesReader) CallBlueBundlesRepayAndWithdrawCollateral(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesRepayRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesRepayAndWithdrawCollateral: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callBlueBundlesRepayAndWithdrawCollateral: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return fmt.Errorf("morpho: callBlueBundlesRepayAndWithdrawCollateral: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.MaxRepayAssets) != 0 {
			return fmt.Errorf("morpho: callBlueBundlesRepayAndWithdrawCollateral: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.MaxRepayAssets)
		}
	}

	calldata, err := EncodeBlueBundlesRepayAndWithdrawCollateral(req.Params, req.RepayAssets, req.RepayShares, req.MaxRepayAssets, req.CollateralAssets, req.MaxLtv, req.Permit, req.Authorization, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callBlueBundlesRepayAndWithdrawCollateral: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesRepayAndWithdrawCollateral: %w", MapRevertError(err))
	}

	return nil
}

// CallBlueBundlesMigrateBorrowPosition simulates blueBundlesV1MigrateBorrowPosition as opts.From, which must have authorized the bundle on Morpho Blue unless req.Authorization does.
func (r *BundlesReader) CallBlueBundlesMigrateBorrowPosition(ctx context.Context, opts *bind.CallOptions, req *BlueBundlesMigrateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesMigrateBorrowPosition: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("morpho: callBlueBundlesMigrateBorrowPosition: %w: opts.From is unset, and the bundle acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("morpho: callBlueBundlesMigrateBorrowPosition: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueBundlesMigrateBorrowPosition(req.SourceParams, req.DestParams, req.MaxLtv, req.Authorization, req.Reallocations, req.Fee, req.Deadline)
	if err != nil {
		return fmt.Errorf("morpho: callBlueBundlesMigrateBorrowPosition: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("morpho: callBlueBundlesMigrateBorrowPosition: %w", MapRevertError(err))
	}

	return nil
}
