package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISpokeWriter = (*SpokeWriter)(nil)

// ISpokeWriter is the user-facing write surface of ISpoke, where acting for another onBehalfOf needs its approval of the caller as a position manager.
type ISpokeWriter interface {
	Supply(ctx context.Context, opts *bind.TransactOptions, req *SupplyRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
	Borrow(ctx context.Context, opts *bind.TransactOptions, req *BorrowRequest) (core.Transaction, error)
	Repay(ctx context.Context, opts *bind.TransactOptions, req *RepayRequest) (core.Transaction, error)
	SetUsingAsCollateral(ctx context.Context, opts *bind.TransactOptions, req *SetUsingAsCollateralRequest) (core.Transaction, error)
	SetUserPositionManager(ctx context.Context, opts *bind.TransactOptions, req *SetUserPositionManagerRequest) (core.Transaction, error)
	SetUserPositionManagersWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetUserPositionManagersWithSigRequest) (core.Transaction, error)
	UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error)
}

// SpokeWriter implements ISpokeWriter over a Client.
type SpokeWriter struct {
	c rpc.Client
}

// NewSpokeWriter returns a SpokeWriter calling contracts via c.
func NewSpokeWriter(c rpc.Client) *SpokeWriter {
	return &SpokeWriter{
		c: c,
	}
}

// Supply sends supply on req.Contract, pulling req.Amount of the reserve underlying from opts.Signer, which must have approved req.Contract, into req.OnBehalfOf's supply.
func (w *SpokeWriter) Supply(ctx context.Context, opts *bind.TransactOptions, req *SupplyRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supply: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: supply: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupply(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supply: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: supply: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw sends withdraw on req.Contract, paying opts.Signer up to req.Amount from req.OnBehalfOf's supply.
func (w *SpokeWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// Borrow sends borrow on req.Contract, charging req.OnBehalfOf and paying opts.Signer.
func (w *SpokeWriter) Borrow(ctx context.Context, opts *bind.TransactOptions, req *BorrowRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrow: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: borrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrow(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrow: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: borrow: %w", MapRevertError(err))
	}

	return signed, nil
}

// Repay sends repay on req.Contract, pulling up to req.Amount from opts.Signer, which must have approved req.Contract, against req.OnBehalfOf's debt.
func (w *SpokeWriter) Repay(ctx context.Context, opts *bind.TransactOptions, req *RepayRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: repay: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: repay: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepay(req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repay: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: repay: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUsingAsCollateral sends setUsingAsCollateral on req.Contract, which supply alone never turns on.
func (w *SpokeWriter) SetUsingAsCollateral(ctx context.Context, opts *bind.TransactOptions, req *SetUsingAsCollateralRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateral: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateral: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUsingAsCollateral(req.ReserveID, req.UsingAsCollateral, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateral: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setUsingAsCollateral: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserPositionManager sends setUserPositionManager on req.Contract, letting req.PositionManager act for opts.Signer while approved.
func (w *SpokeWriter) SetUserPositionManager(ctx context.Context, opts *bind.TransactOptions, req *SetUserPositionManagerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManager: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setUserPositionManager: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserPositionManager(req.PositionManager, req.Approve)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManager: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setUserPositionManager: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUserPositionManagersWithSig sends setUserPositionManagersWithSig on req.Contract from any relayer, applying the updates req.Params.OnBehalfOf signed.
func (w *SpokeWriter) SetUserPositionManagersWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetUserPositionManagersWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUserPositionManagersWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUserPositionManagersWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setUserPositionManagersWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// UseNonce sends useNonce on req.Contract, burning opts.Signer's next nonce under req.Key so intents signed with it fail.
func (w *SpokeWriter) UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: useNonce: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: useNonce: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUseNonce(req.Key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: useNonce: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: useNonce: %w", MapRevertError(err))
	}

	return signed, nil
}
