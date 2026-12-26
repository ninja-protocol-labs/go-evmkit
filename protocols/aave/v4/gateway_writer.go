package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INativeTokenGatewayWriter = (*NativeTokenGatewayWriter)(nil)

// INativeTokenGatewayWriter sends INativeTokenGateway's native actions, which need the gateway approved as the user's position manager on the Spoke.
type INativeTokenGatewayWriter interface {
	SupplyNative(ctx context.Context, opts *bind.TransactOptions, req *SupplyNativeRequest) (core.Transaction, error)
	SupplyAsCollateralNative(ctx context.Context, opts *bind.TransactOptions, req *SupplyAsCollateralNativeRequest) (core.Transaction, error)
	WithdrawNative(ctx context.Context, opts *bind.TransactOptions, req *WithdrawNativeRequest) (core.Transaction, error)
	BorrowNative(ctx context.Context, opts *bind.TransactOptions, req *BorrowNativeRequest) (core.Transaction, error)
	RepayNative(ctx context.Context, opts *bind.TransactOptions, req *RepayNativeRequest) (core.Transaction, error)
	SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error)
}

// NativeTokenGatewayWriter signs and sends NativeTokenGateway transactions over a Client.
type NativeTokenGatewayWriter struct {
	c rpc.Client
}

func NewNativeTokenGatewayWriter(c rpc.Client) *NativeTokenGatewayWriter {
	return &NativeTokenGatewayWriter{
		c: c,
	}
}

// SupplyNative wraps req.Amount of native sent as value and supplies it to req.Spoke reserve req.ReserveID for opts.Signer, and opts.Value must be nil.
func (w *NativeTokenGatewayWriter) SupplyNative(ctx context.Context, opts *bind.TransactOptions, req *SupplyNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supplyNative: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("aavev4: supplyNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Amount
		txOpts = &o
	}

	calldata, err := EncodeSupplyNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: supplyNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// SupplyAsCollateralNative supplies req.Amount of native like SupplyNative and turns the reserve on as opts.Signer's collateral, and opts.Value must be nil.
func (w *NativeTokenGatewayWriter) SupplyAsCollateralNative(ctx context.Context, opts *bind.TransactOptions, req *SupplyAsCollateralNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supplyAsCollateralNative: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("aavev4: supplyAsCollateralNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Amount
		txOpts = &o
	}

	calldata, err := EncodeSupplyAsCollateralNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyAsCollateralNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: supplyAsCollateralNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawNative withdraws up to req.Amount of opts.Signer's wrapped-native supply on req.Spoke and pays it out as native.
func (w *NativeTokenGatewayWriter) WithdrawNative(ctx context.Context, opts *bind.TransactOptions, req *WithdrawNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawNative: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: withdrawNative: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: withdrawNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// BorrowNative borrows req.Amount of the wrapped native on req.Spoke for opts.Signer and pays it out as native.
func (w *NativeTokenGatewayWriter) BorrowNative(ctx context.Context, opts *bind.TransactOptions, req *BorrowNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowNative: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: borrowNative: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: borrowNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// RepayNative repays opts.Signer's wrapped-native debt on req.Spoke with req.Amount of native sent as value, refunding what exceeds the debt, and opts.Value must be nil.
func (w *NativeTokenGatewayWriter) RepayNative(ctx context.Context, opts *bind.TransactOptions, req *RepayNativeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: repayNative: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("aavev4: repayNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Amount
		txOpts = &o
	}

	calldata, err := EncodeRepayNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayNative: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: repayNative: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetSelfAsUserPositionManagerWithSig sends setSelfAsUserPositionManagerWithSig on req.Contract, which swallows a failing Spoke call, so read IsPositionManager afterwards.
func (w *NativeTokenGatewayWriter) SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetSelfAsUserPositionManagerWithSig(req.Spoke, req.OnBehalfOf, req.Approve, req.Nonce, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setSelfAsUserPositionManagerWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}
