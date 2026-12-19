package erc2771

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC2771Writer = (*ERC2771Writer)(nil)

// IERC2771Writer is the write surface of IERC2771.
type IERC2771Writer interface {
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
	ExecuteBatch(ctx context.Context, opts *bind.TransactOptions, req *ExecuteBatchRequest) (core.Transaction, error)
}

// ERC2771Writer implements IERC2771Writer over a Client.
type ERC2771Writer struct {
	c rpc.Client
}

// NewERC2771Writer returns an ERC2771Writer calling contracts via c.
func NewERC2771Writer(c rpc.Client) *ERC2771Writer {
	return &ERC2771Writer{
		c: c,
	}
}

// Execute relays req.Request through the forwarder, paid for by opts.Signer, with msg.value set to the request's value, so opts.Value must be nil.
func (w *ERC2771Writer) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: execute: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("erc2771: execute: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecute(req.Request)
	if err != nil {
		return nil, fmt.Errorf("erc2771: execute: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Request.Request.Value
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc2771: execute: %w", MapRevertError(err))
	}

	return signed, nil
}

// ExecuteBatch relays req.Requests in one transaction with msg.value set to req.TotalValue(), so opts.Value must be nil.
func (w *ERC2771Writer) ExecuteBatch(ctx context.Context, opts *bind.TransactOptions, req *ExecuteBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc2771: executeBatch: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("erc2771: executeBatch: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecuteBatch(req.Requests, req.RefundReceiver)
	if err != nil {
		return nil, fmt.Errorf("erc2771: executeBatch: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.TotalValue()
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc2771: executeBatch: %w", MapRevertError(err))
	}

	return signed, nil
}
