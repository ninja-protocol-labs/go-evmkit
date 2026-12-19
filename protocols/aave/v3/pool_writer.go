package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolWriter = (*PoolWriter)(nil)

// IPoolWriter is the write surface of IPool.
type IPoolWriter interface {
	Supply(ctx context.Context, opts *bind.TransactOptions, req *SupplyRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
	Borrow(ctx context.Context, opts *bind.TransactOptions, req *BorrowRequest) (core.Transaction, error)
	Repay(ctx context.Context, opts *bind.TransactOptions, req *RepayRequest) (core.Transaction, error)
	SupplyWithPermit(ctx context.Context, opts *bind.TransactOptions, req *SupplyWithPermitRequest) (core.Transaction, error)
	RepayWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RepayWithPermitRequest) (core.Transaction, error)
	RepayWithATokens(ctx context.Context, opts *bind.TransactOptions, req *RepayWithATokensRequest) (core.Transaction, error)
	SetUserUseReserveAsCollateral(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralRequest) (core.Transaction, error)
	SetUserEMode(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeRequest) (core.Transaction, error)
	SetUserEModeOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeOnBehalfOfRequest) (core.Transaction, error)
	SetUserUseReserveAsCollateralOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralOnBehalfOfRequest) (core.Transaction, error)
	ApprovePositionManager(ctx context.Context, opts *bind.TransactOptions, req *ApprovePositionManagerRequest) (core.Transaction, error)
	RenouncePositionManagerRole(ctx context.Context, opts *bind.TransactOptions, req *RenouncePositionManagerRoleRequest) (core.Transaction, error)
}

// PoolWriter implements IPoolWriter over a Client.
type PoolWriter struct {
	c rpc.Client
}

// NewPoolWriter returns a PoolWriter calling contracts via c.
func NewPoolWriter(c rpc.Client) *PoolWriter {
	return &PoolWriter{
		c: c,
	}
}

// Supply sends supply on req.Contract, pulling req.Amount of req.Asset from opts.Signer, which must have approved the Pool.
func (w *PoolWriter) Supply(ctx context.Context, opts *bind.TransactOptions, req *SupplyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: supply: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: supply: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupply(req.Asset, req.Amount, req.OnBehalfOf, req.ReferralCode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: supply: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: supply: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw on req.Contract, burning opts.Signer's aTokens and paying req.To.
func (w *PoolWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: withdraw: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.Asset, req.Amount, req.To)
	if err != nil {
		return nil, fmt.Errorf("aavev3: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// Borrow sends borrow on req.Contract, charging the debt to req.OnBehalfOf and paying opts.Signer.
func (w *PoolWriter) Borrow(ctx context.Context, opts *bind.TransactOptions, req *BorrowRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: borrow: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: borrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrow(req.Asset, req.Amount, req.InterestRateMode, req.ReferralCode, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: borrow: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: borrow: %w", MapRevertError(err))
	}

	return signed, nil
}

// Repay sends repay on req.Contract, pulling req.Asset from opts.Signer, which must have approved the Pool, and MaxAmount only repays the signer's own debt.
func (w *PoolWriter) Repay(ctx context.Context, opts *bind.TransactOptions, req *RepayRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repay: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: repay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if req.Amount.Cmp(MaxAmount()) == 0 {
		from, err := opts.From()
		if err != nil {
			return nil, fmt.Errorf("aavev3: repay: %w", err)
		}
		if !from.Equal(req.OnBehalfOf) {
			return nil, fmt.Errorf("aavev3: repay: %w: signer %s repays %s", ErrNoExplicitAmountToRepayOnBehalf, from, req.OnBehalfOf)
		}
	}

	calldata, err := EncodeRepay(req.Asset, req.Amount, req.InterestRateMode, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repay: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repay: %w", MapRevertError(err))
	}

	return signed, nil
}

// SupplyWithPermit sends supplyWithPermit on req.Contract.
// From Pool revision 4 (v3.1) a failing permit is ignored and an existing allowance is used, while earlier revisions revert.
func (w *PoolWriter) SupplyWithPermit(ctx context.Context, opts *bind.TransactOptions, req *SupplyWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: supplyWithPermit: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: supplyWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupplyWithPermit(req.Asset, req.Amount, req.OnBehalfOf, req.ReferralCode, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: supplyWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: supplyWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RepayWithPermit sends repayWithPermit on req.Contract, and a MaxAmount permit leaves the Pool an unlimited allowance.
// From Pool revision 4 (v3.1) a failing permit is ignored and an existing allowance is used, while earlier revisions revert.
func (w *PoolWriter) RepayWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RepayWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repayWithPermit: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: repayWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if req.Amount.Cmp(MaxAmount()) == 0 {
		from, err := opts.From()
		if err != nil {
			return nil, fmt.Errorf("aavev3: repayWithPermit: %w", err)
		}
		if !from.Equal(req.OnBehalfOf) {
			return nil, fmt.Errorf("aavev3: repayWithPermit: %w: signer %s repays %s", ErrNoExplicitAmountToRepayOnBehalf, from, req.OnBehalfOf)
		}
	}

	calldata, err := EncodeRepayWithPermit(req.Asset, req.Amount, req.InterestRateMode, req.OnBehalfOf, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repayWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repayWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RepayWithATokens sends repayWithATokens on req.Contract, burning opts.Signer's aTokens against its own debt, where MaxAmount spends the whole aToken balance capped at the debt.
func (w *PoolWriter) RepayWithATokens(ctx context.Context, opts *bind.TransactOptions, req *RepayWithATokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: repayWithATokens: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: repayWithATokens: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayWithATokens(req.Asset, req.Amount, req.InterestRateMode)
	if err != nil {
		return nil, fmt.Errorf("aavev3: repayWithATokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: repayWithATokens: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserUseReserveAsCollateral sends setUserUseReserveAsCollateral on req.Contract for opts.Signer's supply of req.Asset.
func (w *PoolWriter) SetUserUseReserveAsCollateral(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserUseReserveAsCollateral(req.Asset, req.UseAsCollateral)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserUseReserveAsCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserEMode moves opts.Signer into category req.CategoryID, or out of eMode with 0.
func (w *PoolWriter) SetUserEMode(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserEMode: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserEMode: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserEMode(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserEMode: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserEMode: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserEModeOnBehalfOf sets req.OnBehalfOf's category as its approved position manager, and pools before v3.6 lack it.
func (w *PoolWriter) SetUserEModeOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserEModeOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserEModeOnBehalfOf(req.CategoryID, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserEModeOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserUseReserveAsCollateralOnBehalfOf toggles req.Asset as req.OnBehalfOf's collateral as its approved position manager, and pools before v3.6 lack it.
func (w *PoolWriter) SetUserUseReserveAsCollateralOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUserUseReserveAsCollateralOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserUseReserveAsCollateralOnBehalfOf(req.Asset, req.UseAsCollateral, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: setUserUseReserveAsCollateralOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApprovePositionManager lets req.PositionManager act for opts.Signer, or revokes it, and pools before v3.6 lack it.
func (w *PoolWriter) ApprovePositionManager(ctx context.Context, opts *bind.TransactOptions, req *ApprovePositionManagerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: approvePositionManager: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: approvePositionManager: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApprovePositionManager(req.PositionManager, req.Approve)
	if err != nil {
		return nil, fmt.Errorf("aavev3: approvePositionManager: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: approvePositionManager: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenouncePositionManagerRole drops opts.Signer's position manager role over req.User, and pools before v3.6 lack it.
func (w *PoolWriter) RenouncePositionManagerRole(ctx context.Context, opts *bind.TransactOptions, req *RenouncePositionManagerRoleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: renouncePositionManagerRole: %w", err)
	}

	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: renouncePositionManagerRole: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenouncePositionManagerRole(req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: renouncePositionManagerRole: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: renouncePositionManagerRole: %w", MapRevertError(err))
	}

	return signed, nil
}
