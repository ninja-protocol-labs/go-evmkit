package morpho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBlueWriter = (*BlueWriter)(nil)

// IBlueWriter sends the Morpho Blue position calls without callbacks, authorizations and accrueInterest; liquidate, flashLoan and the owner calls are left out.
type IBlueWriter interface {
	Supply(ctx context.Context, opts *bind.TransactOptions, req *BlueSupplyRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *BlueWithdrawRequest) (core.Transaction, error)
	Borrow(ctx context.Context, opts *bind.TransactOptions, req *BlueWithdrawRequest) (core.Transaction, error)
	Repay(ctx context.Context, opts *bind.TransactOptions, req *BlueSupplyRequest) (core.Transaction, error)
	SupplyCollateral(ctx context.Context, opts *bind.TransactOptions, req *BlueSupplyCollateralRequest) (core.Transaction, error)
	WithdrawCollateral(ctx context.Context, opts *bind.TransactOptions, req *BlueWithdrawCollateralRequest) (core.Transaction, error)
	SetAuthorization(ctx context.Context, opts *bind.TransactOptions, req *BlueSetAuthorizationRequest) (core.Transaction, error)
	SetAuthorizationWithSig(ctx context.Context, opts *bind.TransactOptions, req *BlueSetAuthorizationWithSigRequest) (core.Transaction, error)
	AccrueInterest(ctx context.Context, opts *bind.TransactOptions, req *BlueMarketRequest) (core.Transaction, error)
}

// BlueWriter signs and sends Morpho Blue transactions over a Client.
type BlueWriter struct {
	c rpc.Client
}

func NewBlueWriter(c rpc.Client) *BlueWriter {
	return &BlueWriter{
		c: c,
	}
}

// Supply sends supply on req.Contract, pulling the loan tokens from the signer, which must have approved req.Contract; no callback runs.
func (w *BlueWriter) Supply(ctx context.Context, opts *bind.TransactOptions, req *BlueSupplyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: supply: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: supply: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueSupply(req.Params, req.Assets, req.Shares, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: supply: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: supply: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw on req.Contract; the signer must be req.OnBehalf or authorized by it.
func (w *BlueWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *BlueWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: withdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueWithdraw(req.Params, req.Assets, req.Shares, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// Borrow sends borrow on req.Contract; the signer must be req.OnBehalf or authorized by it, and the position must stay healthy.
func (w *BlueWriter) Borrow(ctx context.Context, opts *bind.TransactOptions, req *BlueWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: borrow: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: borrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueBorrow(req.Params, req.Assets, req.Shares, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: borrow: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: borrow: %w", MapRevertError(err))
	}

	return signed, nil
}

// Repay sends repay on req.Contract, pulling the loan tokens from the signer; repay all debt with Shares set to the position's borrow shares, since accrued interest moves the assets.
func (w *BlueWriter) Repay(ctx context.Context, opts *bind.TransactOptions, req *BlueSupplyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: repay: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: repay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueRepay(req.Params, req.Assets, req.Shares, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: repay: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: repay: %w", MapRevertError(err))
	}

	return signed, nil
}

// SupplyCollateral sends supplyCollateral on req.Contract, pulling the collateral from the signer; no callback runs.
func (w *BlueWriter) SupplyCollateral(ctx context.Context, opts *bind.TransactOptions, req *BlueSupplyCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: supplyCollateral: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: supplyCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueSupplyCollateral(req.Params, req.Assets, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: supplyCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: supplyCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawCollateral sends withdrawCollateral on req.Contract; the signer must be req.OnBehalf or authorized by it, and the position must stay healthy.
func (w *BlueWriter) WithdrawCollateral(ctx context.Context, opts *bind.TransactOptions, req *BlueWithdrawCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: withdrawCollateral: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: withdrawCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueWithdrawCollateral(req.Params, req.Assets, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: withdrawCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: withdrawCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetAuthorization sends setAuthorization on req.Contract, letting req.Authorized manage the signer's positions or revoking it.
func (w *BlueWriter) SetAuthorization(ctx context.Context, opts *bind.TransactOptions, req *BlueSetAuthorizationRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: setAuthorization: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: setAuthorization: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueSetAuthorization(req.Authorized, req.NewIsAuthorized)
	if err != nil {
		return nil, fmt.Errorf("morpho: setAuthorization: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: setAuthorization: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetAuthorizationWithSig sends setAuthorizationWithSig on req.Contract, which anyone may relay for the signing authorizer.
func (w *BlueWriter) SetAuthorizationWithSig(ctx context.Context, opts *bind.TransactOptions, req *BlueSetAuthorizationWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: setAuthorizationWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: setAuthorizationWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueSetAuthorizationWithSig(req.Authorization, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("morpho: setAuthorizationWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: setAuthorizationWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// AccrueInterest sends accrueInterest on req.Contract, which anyone may call.
func (w *BlueWriter) AccrueInterest(ctx context.Context, opts *bind.TransactOptions, req *BlueMarketRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: accrueInterest: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: accrueInterest: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBlueAccrueInterest(req.Params)
	if err != nil {
		return nil, fmt.Errorf("morpho: accrueInterest: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: accrueInterest: %w", MapRevertError(err))
	}

	return signed, nil
}
