package etherfi

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWeETHWriter = (*WeETHWriter)(nil)

// IWeETHWriter is the write surface of IWeETH.
type IWeETHWriter interface {
	Wrap(ctx context.Context, opts *bind.TransactOptions, req *WrapRequest) (core.Transaction, error)
	WrapWithPermit(ctx context.Context, opts *bind.TransactOptions, req *WrapWithPermitRequest) (core.Transaction, error)
	Unwrap(ctx context.Context, opts *bind.TransactOptions, req *UnwrapRequest) (core.Transaction, error)
}

// WeETHWriter implements IWeETHWriter over a Client.
type WeETHWriter struct {
	c rpc.Client
}

// NewWeETHWriter returns a WeETHWriter calling contracts via c.
func NewWeETHWriter(c rpc.Client) *WeETHWriter {
	return &WeETHWriter{
		c: c,
	}
}

// Wrap moves req.EETHAmount eETH from opts.Signer, which must have approved weETH, and mints its shares as weETH.
func (w *WeETHWriter) Wrap(ctx context.Context, opts *bind.TransactOptions, req *WrapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: wrap: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: wrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWrap(req.EETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: wrap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: wrap: %w", MapRevertError(err))
	}

	return signed, nil
}

// WrapWithPermit submits req.Permit for weETH, ignoring its failure, then wraps like Wrap.
func (w *WeETHWriter) WrapWithPermit(ctx context.Context, opts *bind.TransactOptions, req *WrapWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: wrapWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: wrapWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWrapWithPermit(req.EETHAmount, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("etherfi: wrapWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: wrapWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Unwrap burns req.WeETHAmount weETH of opts.Signer and returns the eETH those shares are worth now.
func (w *WeETHWriter) Unwrap(ctx context.Context, opts *bind.TransactOptions, req *UnwrapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: unwrap: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: unwrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnwrap(req.WeETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: unwrap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: unwrap: %w", MapRevertError(err))
	}

	return signed, nil
}
