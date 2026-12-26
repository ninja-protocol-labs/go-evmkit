package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITakerPositionManagerWriter = (*TakerPositionManagerWriter)(nil)

// ITakerPositionManagerWriter sends ITakerPositionManager's allowance and onBehalfOf actions, where the actions need the Taker approved as onBehalfOf's position manager.
type ITakerPositionManagerWriter interface {
	ApproveWithdraw(ctx context.Context, opts *bind.TransactOptions, req *ApproveWithdrawRequest) (core.Transaction, error)
	ApproveBorrow(ctx context.Context, opts *bind.TransactOptions, req *ApproveBorrowRequest) (core.Transaction, error)
	RenounceWithdrawAllowance(ctx context.Context, opts *bind.TransactOptions, req *RenounceWithdrawAllowanceRequest) (core.Transaction, error)
	RenounceBorrowAllowance(ctx context.Context, opts *bind.TransactOptions, req *RenounceBorrowAllowanceRequest) (core.Transaction, error)
	WithdrawOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *WithdrawOnBehalfOfRequest) (core.Transaction, error)
	BorrowOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *BorrowOnBehalfOfRequest) (core.Transaction, error)
	ApproveWithdrawWithSig(ctx context.Context, opts *bind.TransactOptions, req *ApproveWithdrawWithSigRequest) (core.Transaction, error)
	ApproveBorrowWithSig(ctx context.Context, opts *bind.TransactOptions, req *ApproveBorrowWithSigRequest) (core.Transaction, error)
	UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error)
	SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error)
}

// TakerPositionManagerWriter signs and sends TakerPositionManager transactions over a Client.
type TakerPositionManagerWriter struct {
	c rpc.Client
}

func NewTakerPositionManagerWriter(c rpc.Client) *TakerPositionManagerWriter {
	return &TakerPositionManagerWriter{
		c: c,
	}
}

// ApproveWithdraw sets req.Spender's withdraw allowance over opts.Signer's position on req.Spoke to req.Amount, where 0 revokes it and MaxAmount never decreases.
func (w *TakerPositionManagerWriter) ApproveWithdraw(ctx context.Context, opts *bind.TransactOptions, req *ApproveWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: approveWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: approveWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApproveWithdraw(req.Spoke, req.ReserveID, req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: approveWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: approveWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApproveBorrow sets req.Spender's borrow allowance over opts.Signer's position on req.Spoke to req.Amount, where 0 revokes it and MaxAmount never decreases.
func (w *TakerPositionManagerWriter) ApproveBorrow(ctx context.Context, opts *bind.TransactOptions, req *ApproveBorrowRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: approveBorrow: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: approveBorrow: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApproveBorrow(req.Spoke, req.ReserveID, req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: approveBorrow: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: approveBorrow: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceWithdrawAllowance drops opts.Signer's withdraw allowance from req.Owner on req.Spoke to 0 and emits nothing if it already is.
func (w *TakerPositionManagerWriter) RenounceWithdrawAllowance(ctx context.Context, opts *bind.TransactOptions, req *RenounceWithdrawAllowanceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceWithdrawAllowance: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceWithdrawAllowance: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceWithdrawAllowance(req.Spoke, req.ReserveID, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceWithdrawAllowance: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceWithdrawAllowance: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceBorrowAllowance drops opts.Signer's borrow allowance from req.Owner on req.Spoke to 0 and emits nothing if it already is.
func (w *TakerPositionManagerWriter) RenounceBorrowAllowance(ctx context.Context, opts *bind.TransactOptions, req *RenounceBorrowAllowanceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceBorrowAllowance: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceBorrowAllowance: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceBorrowAllowance(req.Spoke, req.ReserveID, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceBorrowAllowance: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceBorrowAllowance: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawOnBehalfOf withdraws req.Amount from req.OnBehalfOf's position on req.Spoke to opts.Signer, spending the withdraw allowance req.OnBehalfOf granted it.
func (w *TakerPositionManagerWriter) WithdrawOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *WithdrawOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: withdrawOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: withdrawOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: withdrawOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: withdrawOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// BorrowOnBehalfOf borrows req.Amount from req.OnBehalfOf's position on req.Spoke to opts.Signer, spending the borrow allowance req.OnBehalfOf granted it.
func (w *TakerPositionManagerWriter) BorrowOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *BorrowOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: borrowOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: borrowOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowOnBehalfOf(req.Spoke, req.ReserveID, req.Amount, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: borrowOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: borrowOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApproveWithdrawWithSig sends approveWithdrawWithSig on req.Contract, setting the withdraw allowance req.Params.Owner signed for.
func (w *TakerPositionManagerWriter) ApproveWithdrawWithSig(ctx context.Context, opts *bind.TransactOptions, req *ApproveWithdrawWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: approveWithdrawWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: approveWithdrawWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApproveWithdrawWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: approveWithdrawWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: approveWithdrawWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// ApproveBorrowWithSig sends approveBorrowWithSig on req.Contract, setting the borrow allowance req.Params.Owner signed for.
func (w *TakerPositionManagerWriter) ApproveBorrowWithSig(ctx context.Context, opts *bind.TransactOptions, req *ApproveBorrowWithSigRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: approveBorrowWithSig: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: approveBorrowWithSig: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeApproveBorrowWithSig(req.Params, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: approveBorrowWithSig: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: approveBorrowWithSig: %w", MapRevertError(err))
	}

	return signed, nil
}

// UseNonce sends useNonce on req.Contract, burning opts.Signer's next nonce under req.Key so intents signed with it fail.
func (w *TakerPositionManagerWriter) UseNonce(ctx context.Context, opts *bind.TransactOptions, req *UseNonceRequest) (core.Transaction, error) {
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
func (w *TakerPositionManagerWriter) SetSelfAsUserPositionManagerWithSig(ctx context.Context, opts *bind.TransactOptions, req *SetSelfAsUserPositionManagerWithSigRequest) (core.Transaction, error) {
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
