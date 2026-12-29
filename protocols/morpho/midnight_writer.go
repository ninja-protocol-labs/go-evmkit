package morpho

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMidnightWriter = (*MidnightWriter)(nil)

// IMidnightWriter sends the Midnight calls of existing lenders and borrowers; take, liquidate, flashLoan, setConsumed and the role setters are left out.
type IMidnightWriter interface {
	Repay(ctx context.Context, opts *bind.TransactOptions, req *MidnightRepayRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *MidnightWithdrawRequest) (core.Transaction, error)
	SupplyCollateral(ctx context.Context, opts *bind.TransactOptions, req *MidnightSupplyCollateralRequest) (core.Transaction, error)
	WithdrawCollateral(ctx context.Context, opts *bind.TransactOptions, req *MidnightWithdrawCollateralRequest) (core.Transaction, error)
	SetIsAuthorized(ctx context.Context, opts *bind.TransactOptions, req *MidnightSetIsAuthorizedRequest) (core.Transaction, error)
	UpdatePosition(ctx context.Context, opts *bind.TransactOptions, req *MidnightMarketUserRequest) (core.Transaction, error)
	TouchMarket(ctx context.Context, opts *bind.TransactOptions, req *MidnightMarketRequest) (core.Transaction, error)
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *MidnightMulticallRequest) (core.Transaction, error)
}

// MidnightWriter signs and sends Midnight transactions over a Client.
type MidnightWriter struct {
	c rpc.Client
}

func NewMidnightWriter(c rpc.Client) *MidnightWriter {
	return &MidnightWriter{
		c: c,
	}
}

// Repay sends repay without a callback, pulling req.Units of loan tokens from the sender to cut req.OnBehalf's debt.
func (w *MidnightWriter) Repay(ctx context.Context, opts *bind.TransactOptions, req *MidnightRepayRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: repay: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: repay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightRepay(req.Market, req.Units, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: repay: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: repay: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw, paying req.Units of req.OnBehalf's credit to req.Receiver.
func (w *MidnightWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *MidnightWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: withdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightWithdraw(req.Market, req.Units, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// SupplyCollateral sends supplyCollateral, pulling req.Assets of the collateral at req.Index from the sender.
func (w *MidnightWriter) SupplyCollateral(ctx context.Context, opts *bind.TransactOptions, req *MidnightSupplyCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: supplyCollateral: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: supplyCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightSupplyCollateral(req.Market, req.Index, req.Assets, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: supplyCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: supplyCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawCollateral sends withdrawCollateral, which reverts with ErrUnhealthyBorrower if the position ends unhealthy.
func (w *MidnightWriter) WithdrawCollateral(ctx context.Context, opts *bind.TransactOptions, req *MidnightWithdrawCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: withdrawCollateral: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: withdrawCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightWithdrawCollateral(req.Market, req.Index, req.Assets, req.OnBehalf, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: withdrawCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: withdrawCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetIsAuthorized sends setIsAuthorized, granting or revoking req.Authorized on req.OnBehalf's positions.
func (w *MidnightWriter) SetIsAuthorized(ctx context.Context, opts *bind.TransactOptions, req *MidnightSetIsAuthorizedRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: setIsAuthorized: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: setIsAuthorized: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightSetIsAuthorized(req.Authorized, req.NewIsAuthorized, req.OnBehalf)
	if err != nil {
		return nil, fmt.Errorf("morpho: setIsAuthorized: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: setIsAuthorized: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpdatePosition sends updatePosition, storing req.User's slashed credit and accrued fee.
func (w *MidnightWriter) UpdatePosition(ctx context.Context, opts *bind.TransactOptions, req *MidnightMarketUserRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: updatePosition: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: updatePosition: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightUpdatePosition(req.Market, req.User)
	if err != nil {
		return nil, fmt.Errorf("morpho: updatePosition: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: updatePosition: %w", MapRevertError(err))
	}

	return signed, nil
}

// TouchMarket sends touchMarket, creating req.Market on first use.
func (w *MidnightWriter) TouchMarket(ctx context.Context, opts *bind.TransactOptions, req *MidnightMarketRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: touchMarket: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: touchMarket: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightTouchMarket(req.Market)
	if err != nil {
		return nil, fmt.Errorf("morpho: touchMarket: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: touchMarket: %w", MapRevertError(err))
	}

	return signed, nil
}

// Multicall sends multicall, running req.Calls in order as the sender and reverting all on the first failure.
func (w *MidnightWriter) Multicall(ctx context.Context, opts *bind.TransactOptions, req *MidnightMulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: multicall: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("morpho: multicall: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMidnightMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("morpho: multicall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("morpho: multicall: %w", MapRevertError(err))
	}

	return signed, nil
}
