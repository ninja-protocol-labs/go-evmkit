package multicall3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMulticall3Writer = (*Multicall3Writer)(nil)

// IMulticall3Writer is the write surface of IMulticall3.
type IMulticall3Writer interface {
	Aggregate(ctx context.Context, opts *bind.TransactOptions, req *AggregateRequest) (core.Transaction, error)
	TryAggregate(ctx context.Context, opts *bind.TransactOptions, req *TryAggregateRequest) (core.Transaction, error)
	BlockAndAggregate(ctx context.Context, opts *bind.TransactOptions, req *BlockAndAggregateRequest) (core.Transaction, error)
	TryBlockAndAggregate(ctx context.Context, opts *bind.TransactOptions, req *TryBlockAndAggregateRequest) (core.Transaction, error)
	Aggregate3(ctx context.Context, opts *bind.TransactOptions, req *Aggregate3Request) (core.Transaction, error)
	Aggregate3Value(ctx context.Context, opts *bind.TransactOptions, req *Aggregate3ValueRequest) (core.Transaction, error)
}

// Multicall3Writer implements IMulticall3Writer over a Client.
type Multicall3Writer struct {
	c rpc.Client
}

// NewMulticall3Writer returns a Multicall3Writer calling contracts via c.
func NewMulticall3Writer(c rpc.Client) *Multicall3Writer {
	return &Multicall3Writer{
		c: c,
	}
}

// Aggregate sends aggregate(calls) on req.Contract, signed by opts.Signer, and any failing call reverts the whole transaction.
func (w *Multicall3Writer) Aggregate(ctx context.Context, opts *bind.TransactOptions, req *AggregateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: aggregate: %w", err)
	}

	calldata, err := EncodeAggregate(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: aggregate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("multicall3: aggregate: %w", MapRevertError(err))
	}

	return signed, nil
}

// TryAggregate sends tryAggregate(requireSuccess, calls) on req.Contract, signed by opts.Signer.
func (w *Multicall3Writer) TryAggregate(ctx context.Context, opts *bind.TransactOptions, req *TryAggregateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: tryAggregate: %w", err)
	}

	calldata, err := EncodeTryAggregate(req.RequireSuccess, req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: tryAggregate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("multicall3: tryAggregate: %w", MapRevertError(err))
	}

	return signed, nil
}

// BlockAndAggregate sends blockAndAggregate(calls) on req.Contract, signed by opts.Signer.
func (w *Multicall3Writer) BlockAndAggregate(ctx context.Context, opts *bind.TransactOptions, req *BlockAndAggregateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: blockAndAggregate: %w", err)
	}

	calldata, err := EncodeBlockAndAggregate(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: blockAndAggregate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("multicall3: blockAndAggregate: %w", MapRevertError(err))
	}

	return signed, nil
}

// TryBlockAndAggregate sends tryBlockAndAggregate(requireSuccess, calls) on req.Contract, signed by opts.Signer.
func (w *Multicall3Writer) TryBlockAndAggregate(ctx context.Context, opts *bind.TransactOptions, req *TryBlockAndAggregateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: tryBlockAndAggregate: %w", err)
	}

	calldata, err := EncodeTryBlockAndAggregate(req.RequireSuccess, req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: tryBlockAndAggregate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("multicall3: tryBlockAndAggregate: %w", MapRevertError(err))
	}

	return signed, nil
}

// Aggregate3 sends aggregate3(calls) on req.Contract, signed by opts.Signer.
func (w *Multicall3Writer) Aggregate3(ctx context.Context, opts *bind.TransactOptions, req *Aggregate3Request) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: aggregate3: %w", err)
	}

	calldata, err := EncodeAggregate3(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: aggregate3: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("multicall3: aggregate3: %w", MapRevertError(err))
	}

	return signed, nil
}

// Aggregate3Value sends aggregate3Value(calls) on req.Contract with msg.value set to req.TotalValue(), signed by opts.Signer, so opts.Value must be nil.
func (w *Multicall3Writer) Aggregate3Value(ctx context.Context, opts *bind.TransactOptions, req *Aggregate3ValueRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("multicall3: aggregate3Value: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("multicall3: aggregate3Value: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeAggregate3Value(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("multicall3: aggregate3Value: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.TotalValue()
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("multicall3: aggregate3Value: %w", MapRevertError(err))
	}

	return signed, nil
}
