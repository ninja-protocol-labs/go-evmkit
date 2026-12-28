package lido

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWstETHWriter = (*WstETHWriter)(nil)

// IWstETHWriter is the write surface of IWstETH.
type IWstETHWriter interface {
	Wrap(ctx context.Context, opts *bind.TransactOptions, req *WrapRequest) (core.Transaction, error)
	Unwrap(ctx context.Context, opts *bind.TransactOptions, req *UnwrapRequest) (core.Transaction, error)
}

// WstETHWriter implements IWstETHWriter over a Client.
type WstETHWriter struct {
	c rpc.Client
}

// NewWstETHWriter returns a WstETHWriter calling contracts via c.
func NewWstETHWriter(c rpc.Client) *WstETHWriter {
	return &WstETHWriter{
		c: c,
	}
}

// Wrap pulls req.Amount stETH from opts.Signer, which needs a stETH allowance to req.Contract, and mints wstETH to it.
func (w *WstETHWriter) Wrap(ctx context.Context, opts *bind.TransactOptions, req *WrapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: wrap: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: wrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWrap(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("lido: wrap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: wrap: %w", MapRevertError(err))
	}

	return signed, nil
}

// Unwrap burns req.Amount of opts.Signer's wstETH and sends it the stETH it is worth.
func (w *WstETHWriter) Unwrap(ctx context.Context, opts *bind.TransactOptions, req *UnwrapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: unwrap: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: unwrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnwrap(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("lido: unwrap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: unwrap: %w", MapRevertError(err))
	}

	return signed, nil
}
