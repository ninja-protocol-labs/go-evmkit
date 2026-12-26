package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISignatureGatewayWriter = (*SignatureGatewayWriter)(nil)

// ISignatureGatewayWriter relays ISignatureGateway's signed intents, plus useNonce and the shared setSelfAsUserPositionManagerWithSig.
type ISignatureGatewayWriter interface {
	SupplyWithSig(ctx context.Context, opts *bind.TransactOptions, req *SupplyWithSigRequest) (core.Transaction, error)
	WithdrawWithSig(ctx context.Context, opts *bind.TransactOptions, req *WithdrawWithSigRequest) (core.Transaction, error)
	BorrowWithSig(ctx context.Context, opts *bind.TransactOptions, req *BorrowWithSigRequest) (core.Transaction, error)
	RepayWithSig(ctx context.Context, opts *bind.TransactOptions, req *RepayWithSigRequest) (core.Transaction, error)
	SetUsingAsCollateralWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetUsingAsCollateralWithSigRequest) (core.Transaction, error)
	UpdateUserRiskPremiumWithSig(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserRiskPremiumWithSigRequest) (core.Transaction, error)
	UpdateUserDynamicConfigWithSig(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserDynamicConfigWithSigRequest) (core.Transaction, error)
	UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error)
	SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error)
}

// SignatureGatewayWriter signs and sends SignatureGateway transactions over a Client.
type SignatureGatewayWriter struct {
	c rpc.Client
}

func NewSignatureGatewayWriter(c rpc.Client) *SignatureGatewayWriter {
	return &SignatureGatewayWriter{
		c: c,
	}
}

// SupplyWithSig sends supplyWithSig on req.Contract, pulling the supply from req.Params.OnBehalfOf, which must have approved req.Contract for the underlying.
func (w *SignatureGatewayWriter) SupplyWithSig(ctx context.Context, opts *bind.TransactOptions, req *SupplyWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: supplyWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: supplyWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSupplyWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: supplyWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: supplyWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawWithSig sends withdrawWithSig on req.Contract, paying the withdrawn assets to req.Params.OnBehalfOf.
func (w *SignatureGatewayWriter) WithdrawWithSig(ctx context.Context, opts *bind.TransactOptions, req *WithdrawWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: withdrawWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: withdrawWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// BorrowWithSig sends borrowWithSig on req.Contract, paying the borrowed assets to req.Params.OnBehalfOf.
func (w *SignatureGatewayWriter) BorrowWithSig(ctx context.Context, opts *bind.TransactOptions, req *BorrowWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: borrowWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: borrowWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// RepayWithSig sends repayWithSig on req.Contract, pulling min(req.Params.Amount, debt) from req.Params.OnBehalfOf, which must have approved req.Contract.
func (w *SignatureGatewayWriter) RepayWithSig(ctx context.Context, opts *bind.TransactOptions, req *RepayWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: repayWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: repayWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRepayWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: repayWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: repayWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUsingAsCollateralWithSig sends setUsingAsCollateralWithSig on req.Contract.
func (w *SignatureGatewayWriter) SetUsingAsCollateralWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetUsingAsCollateralWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUsingAsCollateralWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setUsingAsCollateralWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpdateUserRiskPremiumWithSig sends updateUserRiskPremiumWithSig on req.Contract.
func (w *SignatureGatewayWriter) UpdateUserRiskPremiumWithSig(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserRiskPremiumWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUpdateUserRiskPremiumWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: updateUserRiskPremiumWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpdateUserDynamicConfigWithSig sends updateUserDynamicConfigWithSig on req.Contract.
func (w *SignatureGatewayWriter) UpdateUserDynamicConfigWithSig(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserDynamicConfigWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUpdateUserDynamicConfigWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: updateUserDynamicConfigWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// UseNonce sends useNonce on req.Contract, burning opts.Signer's next nonce under req.Key so intents signed with it fail.
func (w *SignatureGatewayWriter) UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error) {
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

// SetSelfAsUserPositionManagerWithSig sends setSelfAsUserPositionManagerWithSig on req.Contract, which swallows a failing Spoke call, so read IsPositionManager afterwards.
func (w *SignatureGatewayWriter) SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error) {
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
