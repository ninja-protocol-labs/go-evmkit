package permit2

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAllowanceTransferWriter = (*AllowanceTransferWriter)(nil)

// IAllowanceTransferWriter is the write surface of IAllowanceTransfer.
type IAllowanceTransferWriter interface {
	Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error)
	PermitSingle(ctx context.Context, opts *bind.TransactOptions, req *PermitSingleRequest) (core.Transaction, error)
	PermitBatch(ctx context.Context, opts *bind.TransactOptions, req *PermitBatchRequest) (core.Transaction, error)
	TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error)
	TransferFromBatch(ctx context.Context, opts *bind.TransactOptions, req *TransferFromBatchRequest) (core.Transaction, error)
	Lockdown(ctx context.Context, opts *bind.TransactOptions, req *LockdownRequest) (core.Transaction, error)
	InvalidateNonces(ctx context.Context, opts *bind.TransactOptions, req *InvalidateNoncesRequest) (core.Transaction, error)
}

// AllowanceTransferWriter implements IAllowanceTransferWriter over a Client.
type AllowanceTransferWriter struct {
	c rpc.Client
}

// NewAllowanceTransferWriter returns an AllowanceTransferWriter calling contracts via c.
func NewAllowanceTransferWriter(c rpc.Client) *AllowanceTransferWriter {
	return &AllowanceTransferWriter{
		c: c,
	}
}

// Approve sends approve(token, spender, amount, expiration) on req.Contract, signed by opts.Signer as the owner.
func (w *AllowanceTransferWriter) Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: approve: %w", err)
	}

	calldata, err := EncodeApprove(req.Token, req.Spender, req.Amount, req.Expiration)
	if err != nil {
		return nil, fmt.Errorf("permit2: approve: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: approve: %w", MapRevertError(err))
	}

	return signed, nil
}

// PermitSingle sends permit(owner, permitSingle, signature) on req.Contract, signed by opts.Signer, and any account may submit the owner's signature.
func (w *AllowanceTransferWriter) PermitSingle(ctx context.Context, opts *bind.TransactOptions, req *PermitSingleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: permitSingle: %w", err)
	}

	calldata, err := EncodePermitSingle(req.Owner, req.PermitSingle, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("permit2: permitSingle: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: permitSingle: %w", MapRevertError(err))
	}

	return signed, nil
}

// PermitBatch sends permit(owner, permitBatch, signature) on req.Contract, signed by opts.Signer, and any account may submit the owner's signature.
func (w *AllowanceTransferWriter) PermitBatch(ctx context.Context, opts *bind.TransactOptions, req *PermitBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: permitBatch: %w", err)
	}

	calldata, err := EncodePermitBatch(req.Owner, req.PermitBatch, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("permit2: permitBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: permitBatch: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFrom sends transferFrom(from, to, amount, token) on req.Contract, signed by opts.Signer as the approved spender.
func (w *AllowanceTransferWriter) TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: transferFrom: %w", err)
	}

	calldata, err := EncodeTransferFrom(req.From, req.To, req.Amount, req.Token)
	if err != nil {
		return nil, fmt.Errorf("permit2: transferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: transferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFromBatch sends transferFrom(transferDetails) on req.Contract, signed by opts.Signer as the approved spender.
func (w *AllowanceTransferWriter) TransferFromBatch(ctx context.Context, opts *bind.TransactOptions, req *TransferFromBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: transferFromBatch: %w", err)
	}

	calldata, err := EncodeTransferFromBatch(req.TransferDetails)
	if err != nil {
		return nil, fmt.Errorf("permit2: transferFromBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: transferFromBatch: %w", MapRevertError(err))
	}

	return signed, nil
}

// Lockdown sends lockdown(approvals) on req.Contract, signed by opts.Signer as the owner, zeroing each listed allowance.
func (w *AllowanceTransferWriter) Lockdown(ctx context.Context, opts *bind.TransactOptions, req *LockdownRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: lockdown: %w", err)
	}

	calldata, err := EncodeLockdown(req.Approvals)
	if err != nil {
		return nil, fmt.Errorf("permit2: lockdown: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: lockdown: %w", MapRevertError(err))
	}

	return signed, nil
}

// InvalidateNonces sends invalidateNonces(token, spender, newNonce) on req.Contract, signed by opts.Signer as the owner.
func (w *AllowanceTransferWriter) InvalidateNonces(ctx context.Context, opts *bind.TransactOptions, req *InvalidateNoncesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("permit2: invalidateNonces: %w", err)
	}

	calldata, err := EncodeInvalidateNonces(req.Token, req.Spender, req.NewNonce)
	if err != nil {
		return nil, fmt.Errorf("permit2: invalidateNonces: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("permit2: invalidateNonces: %w", MapRevertError(err))
	}

	return signed, nil
}
