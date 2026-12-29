package morpho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBundlesWriter = (*BundlesWriter)(nil)

// IBundlesWriter sends the VaultBundlesV1, VaultExitBundlesV1 and BlueBundlesV1 entrypoints, which act for the signer and take a referral fee where the contract has one.
type IBundlesWriter interface {
	VaultBundlesDeposit(ctx context.Context, opts *bind.TransactOptions, req *VaultBundlesDepositRequest) (core.Transaction, error)
	VaultBundlesWithdraw(ctx context.Context, opts *bind.TransactOptions, req *VaultBundlesWithdrawRequest) (core.Transaction, error)
	VaultBundlesMigrate(ctx context.Context, opts *bind.TransactOptions, req *VaultBundlesMigrateRequest) (core.Transaction, error)
	VaultExitForceWithdraw(ctx context.Context, opts *bind.TransactOptions, req *VaultExitForceWithdrawRequest) (core.Transaction, error)
	VaultExitInKindRedemption(ctx context.Context, opts *bind.TransactOptions, req *VaultExitInKindRedemptionRequest) (core.Transaction, error)
	BlueBundlesSupply(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesSupplyRequest) (core.Transaction, error)
	BlueBundlesWithdraw(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesWithdrawRequest) (core.Transaction, error)
	BlueBundlesSupplyCollateralAndBorrow(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesBorrowRequest) (core.Transaction, error)
	BlueBundlesRepayAndWithdrawCollateral(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesRepayRequest) (core.Transaction, error)
	BlueBundlesMigrateBorrowPosition(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesMigrateRequest) (core.Transaction, error)
}

// BundlesWriter signs and sends Morpho bundle transactions over a Client.
type BundlesWriter struct {
	c rpc.Client
}

func NewBundlesWriter(c rpc.Client) *BundlesWriter {
	return &BundlesWriter{
		c: c,
	}
}

// VaultBundlesDeposit sends vaultBundlesV1Deposit, pulling req.Assets from the signer, which must have approved the bundle unless req.Permit covers it, or wrapping opts.Value.
func (w *BundlesWriter) VaultBundlesDeposit(ctx context.Context, opts *bind.TransactOptions, req *VaultBundlesDepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: vaultBundlesDeposit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return nil, fmt.Errorf("morpho: vaultBundlesDeposit: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.Assets) != 0 {
			return nil, fmt.Errorf("morpho: vaultBundlesDeposit: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.Assets)
		}
	}

	calldata, err := EncodeVaultBundlesDeposit(req.Vault, req.Assets, req.MaxSharePriceE27, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultBundlesDeposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: vaultBundlesDeposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// VaultBundlesWithdraw sends vaultBundlesV1Withdraw, spending the signer's vault shares, which must be approved to the bundle unless req.Permit covers them.
func (w *BundlesWriter) VaultBundlesWithdraw(ctx context.Context, opts *bind.TransactOptions, req *VaultBundlesWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: vaultBundlesWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: vaultBundlesWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultBundlesWithdraw(req.Vault, req.Assets, req.Shares, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultBundlesWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: vaultBundlesWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// VaultBundlesMigrate sends vaultBundlesV1Migrate, spending the signer's source vault shares, which must be approved to the bundle unless req.Permit covers them.
func (w *BundlesWriter) VaultBundlesMigrate(ctx context.Context, opts *bind.TransactOptions, req *VaultBundlesMigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: vaultBundlesMigrate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: vaultBundlesMigrate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultBundlesMigrate(req.SourceVault, req.DestVault, req.Assets, req.Shares, req.DestMaxSharePriceE27, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultBundlesMigrate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: vaultBundlesMigrate: %w", MapRevertError(err))
	}

	return signed, nil
}

// VaultExitForceWithdraw sends vaultExitBundlesV1ForceWithdrawVaultV2, spending the signer's vault shares, which must be approved to the bundle unless req.Permit covers them.
func (w *BundlesWriter) VaultExitForceWithdraw(ctx context.Context, opts *bind.TransactOptions, req *VaultExitForceWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: vaultExitForceWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: vaultExitForceWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultExitForceWithdraw(req.Vault, req.Adapter, req.ExitAssets, req.MinSharePriceE27, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultExitForceWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: vaultExitForceWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// VaultExitInKindRedemption sends vaultExitBundlesV1InKindRedemptionVaultV2, spending the signer's vault shares, which must be approved to the bundle unless req.Permit covers them.
func (w *BundlesWriter) VaultExitInKindRedemption(ctx context.Context, opts *bind.TransactOptions, req *VaultExitInKindRedemptionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: vaultExitInKindRedemption: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: vaultExitInKindRedemption: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeVaultExitInKindRedemption(req.Vault, req.Adapter, req.ParamsList, req.ExitAssets, req.Permit, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: vaultExitInKindRedemption: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: vaultExitInKindRedemption: %w", MapRevertError(err))
	}

	return signed, nil
}

// BlueBundlesSupply sends blueBundlesV1Supply, pulling req.Assets from the signer, which must have approved the bundle unless req.Permit covers it, or wrapping opts.Value.
func (w *BundlesWriter) BlueBundlesSupply(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesSupplyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesSupply: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return nil, fmt.Errorf("morpho: blueBundlesSupply: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.Assets) != 0 {
			return nil, fmt.Errorf("morpho: blueBundlesSupply: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.Assets)
		}
	}

	calldata, err := EncodeBlueBundlesSupply(req.Params, req.Assets, req.Permit, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesSupply: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: blueBundlesSupply: %w", MapRevertError(err))
	}

	return signed, nil
}

// BlueBundlesWithdraw sends blueBundlesV1Withdraw for the signer, which must have authorized the bundle on Morpho Blue unless req.Authorization does.
func (w *BundlesWriter) BlueBundlesWithdraw(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: blueBundlesWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueBundlesWithdraw(req.Params, req.Assets, req.Shares, req.Authorization, req.Reallocations, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: blueBundlesWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// BlueBundlesSupplyCollateralAndBorrow sends blueBundlesV1SupplyCollateralAndBorrow, pulling the collateral from the signer or wrapping opts.Value; borrowing needs the bundle authorized on Morpho Blue unless req.Authorization does it.
func (w *BundlesWriter) BlueBundlesSupplyCollateralAndBorrow(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesBorrowRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesSupplyCollateralAndBorrow: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return nil, fmt.Errorf("morpho: blueBundlesSupplyCollateralAndBorrow: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.CollateralAssets) != 0 {
			return nil, fmt.Errorf("morpho: blueBundlesSupplyCollateralAndBorrow: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.CollateralAssets)
		}
	}

	calldata, err := EncodeBlueBundlesSupplyCollateralAndBorrow(req.Params, req.CollateralAssets, req.BorrowAssets, req.MaxLtv, req.Permit, req.Authorization, req.Reallocations, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesSupplyCollateralAndBorrow: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: blueBundlesSupplyCollateralAndBorrow: %w", MapRevertError(err))
	}

	return signed, nil
}

// BlueBundlesRepayAndWithdrawCollateral sends blueBundlesV1RepayAndWithdrawCollateral, pulling req.MaxRepayAssets from the signer or wrapping opts.Value and refunding the rest; withdrawing collateral needs the bundle authorized on Morpho Blue.
func (w *BundlesWriter) BlueBundlesRepayAndWithdrawCollateral(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesRepayRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesRepayAndWithdrawCollateral: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		if req.Permit != nil && req.Permit.Kind != PermitKindNone {
			return nil, fmt.Errorf("morpho: blueBundlesRepayAndWithdrawCollateral: %w: value %s sent with a permit, which the bundle rejects", bind.ErrInvalidRequest, opts.Value)
		}
		if opts.Value.Cmp(req.MaxRepayAssets) != 0 {
			return nil, fmt.Errorf("morpho: blueBundlesRepayAndWithdrawCollateral: %w: value %s differs from the amount %s it wraps", bind.ErrInvalidRequest, opts.Value, req.MaxRepayAssets)
		}
	}

	calldata, err := EncodeBlueBundlesRepayAndWithdrawCollateral(req.Params, req.RepayAssets, req.RepayShares, req.MaxRepayAssets, req.CollateralAssets, req.MaxLtv, req.Permit, req.Authorization, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesRepayAndWithdrawCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: blueBundlesRepayAndWithdrawCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// BlueBundlesMigrateBorrowPosition sends blueBundlesV1MigrateBorrowPosition for the signer, which must have authorized the bundle on Morpho Blue unless req.Authorization does.
func (w *BundlesWriter) BlueBundlesMigrateBorrowPosition(ctx context.Context, opts *bind.TransactOptions, req *BlueBundlesMigrateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesMigrateBorrowPosition: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: blueBundlesMigrateBorrowPosition: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueBundlesMigrateBorrowPosition(req.SourceParams, req.DestParams, req.MaxLtv, req.Authorization, req.Reallocations, req.Fee, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("morpho: blueBundlesMigrateBorrowPosition: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: blueBundlesMigrateBorrowPosition: %w", MapRevertError(err))
	}

	return signed, nil
}
