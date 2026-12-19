package erc20

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC20Writer = (*ERC20Writer)(nil)

// IERC20Writer is the IERC20 write surface: transfer, approve and transferFrom.
type IERC20Writer interface {
	Transfer(ctx context.Context, opts *bind.TransactOptions, req *TransferRequest) (core.Transaction, error)
	Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error)
	TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error)
}

// ERC20Writer signs and sends ERC-20 writes over a Client.
type ERC20Writer struct {
	c rpc.Client
}

// NewERC20Writer returns an ERC20Writer sending transactions via c.
func NewERC20Writer(c rpc.Client) *ERC20Writer {
	return &ERC20Writer{
		c: c,
	}
}

// Transfer sends transfer(to, value) on req.Contract, signed by opts.Signer.
func (w *ERC20Writer) Transfer(ctx context.Context, opts *bind.TransactOptions, req *TransferRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: transfer: %w", err)
	}

	calldata, err := EncodeTransfer(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc20: transfer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc20: transfer: %w", MapRevertError(err))
	}

	return signed, nil
}

// Approve sends approve(spender, value) on req.Contract, signed by opts.Signer.
func (w *ERC20Writer) Approve(ctx context.Context, opts *bind.TransactOptions, req *ApproveRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: approve: %w", err)
	}

	calldata, err := EncodeApprove(req.Spender, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc20: approve: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc20: approve: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferFrom sends transferFrom(from, to, value) on req.Contract, signed by opts.Signer as the spender.
func (w *ERC20Writer) TransferFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc20: transferFrom: %w", err)
	}

	calldata, err := EncodeTransferFrom(req.From, req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("erc20: transferFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc20: transferFrom: %w", MapRevertError(err))
	}

	return signed, nil
}
