package erc6909

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6909Writer = (*ERC6909Writer)(nil)

// IERC6909Writer is the write surface of IERC6909.
type IERC6909Writer interface {
	Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error)
	SetOperator(ctx context.Context, opts *bind.TransactOptions, req *SetOperatorRequest) (core.Transaction, error)
	Transfer(ctx context.Context, opts *bind.TransactOptions, req *TransferRequest) (core.Transaction, error)
	TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error)
}

// ERC6909Writer implements IERC6909Writer over a Client.
type ERC6909Writer struct {
	c rpc.Client
}

// NewERC6909Writer returns an ERC6909Writer calling contracts via c.
func NewERC6909Writer(c rpc.Client) *ERC6909Writer {
	return &ERC6909Writer{
		c: c,
	}
}

// Approve sends approve(spender, id, amount) on req.Contract, signed by opts.Signer.
func (w *ERC6909Writer) Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6909: approve: %w", err)
	}

	calldata, err := EncodeApprove(req.Spender, req.ID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc6909: approve: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6909: approve: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetOperator sends setOperator(spender, approved) on req.Contract, signed by opts.Signer.
func (w *ERC6909Writer) SetOperator(ctx context.Context, opts *bind.TransactOptions, req *SetOperatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6909: setOperator: %w", err)
	}

	calldata, err := EncodeSetOperator(req.Spender, req.Approved)
	if err != nil {
		return nil, fmt.Errorf("erc6909: setOperator: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6909: setOperator: %w", MapRevertError(err))
	}

	return signed, nil
}

// Transfer sends transfer(receiver, id, amount) on req.Contract, signed by opts.Signer.
func (w *ERC6909Writer) Transfer(ctx context.Context, opts *bind.TransactOptions, req *TransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6909: transfer: %w", err)
	}

	calldata, err := EncodeTransfer(req.Receiver, req.ID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc6909: transfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6909: transfer: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFrom sends transferFrom(sender, receiver, id, amount) on req.Contract, signed by opts.Signer as the spender.
func (w *ERC6909Writer) TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc6909: transferFrom: %w", err)
	}

	calldata, err := EncodeTransferFrom(req.Sender, req.Receiver, req.ID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc6909: transferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc6909: transferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}
