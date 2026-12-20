package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IATokenWriter = (*ATokenWriter)(nil)

// IATokenWriter is the write surface of IAToken.
type IATokenWriter interface {
	Transfer(ctx context.Context, opts *bind.TransactOptions, req *erc20.TransferRequest) (core.Transaction, error)
	Approve(ctx context.Context, opts *bind.TransactOptions, req *erc20.ApproveRequest) (core.Transaction, error)
	TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc20.TransferFromRequest) (core.Transaction, error)
	Permit(ctx context.Context, opts *bind.TransactOptions, req *erc2612.PermitRequest) (core.Transaction, error)
}

// ATokenWriter implements IATokenWriter over a Client.
type ATokenWriter struct {
	c rpc.Client
}

// NewATokenWriter returns an ATokenWriter calling contracts via c.
func NewATokenWriter(c rpc.Client) *ATokenWriter {
	return &ATokenWriter{
		c: c,
	}
}

// Transfer sends transfer(to, value) on the aToken, signed by opts.Signer.
func (w *ATokenWriter) Transfer(ctx context.Context, opts *bind.TransactOptions, req *erc20.TransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: transfer: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: transfer: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.To.IsZero() {
		return nil, fmt.Errorf("aavev3: transfer: %w: to is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: transfer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransfer(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: transfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: transfer: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// Approve sends approve(spender, value) on the aToken, signed by opts.Signer.
func (w *ATokenWriter) Approve(ctx context.Context, opts *bind.TransactOptions, req *erc20.ApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: approve: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: approve: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.Spender.IsZero() {
		return nil, fmt.Errorf("aavev3: approve: %w: spender is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: approve: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeApprove(req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: approve: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: approve: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// TransferFrom sends transferFrom(from, to, value) on the aToken, signed by opts.Signer as the spender.
func (w *ATokenWriter) TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *erc20.TransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: transferFrom: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.From.IsZero() {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: from is the zero address", bind.ErrInvalidRequest)
	}
	if req.To.IsZero() {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: to is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: transferFrom: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc20.EncodeTransferFrom(req.From, req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev3: transferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: transferFrom: %w", mapATokenRevertError(err))
	}

	return signed, nil
}

// Permit sends permit(owner, spender, value, deadline, v, r, s) with req.Signature from the owner, while opts.Signer sends and pays for the transaction.
func (w *ATokenWriter) Permit(ctx context.Context, opts *bind.TransactOptions, req *erc2612.PermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: permit: %w", err)
	}
	if req.Contract.IsZero() {
		return nil, fmt.Errorf("aavev3: permit: %w: contract is the zero address", bind.ErrInvalidRequest)
	}
	if req.Owner.IsZero() {
		return nil, fmt.Errorf("aavev3: permit: %w: owner is the zero address", bind.ErrInvalidRequest)
	}
	if req.Spender.IsZero() {
		return nil, fmt.Errorf("aavev3: permit: %w: spender is the zero address", bind.ErrInvalidRequest)
	}
	if opts != nil && opts.Value != nil && opts.Value.Sign() != 0 {
		return nil, fmt.Errorf("aavev3: permit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := erc2612.EncodePermit(req.Owner, req.Spender, req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("aavev3: permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev3: permit: %w", mapATokenRevertError(err))
	}

	return signed, nil
}
