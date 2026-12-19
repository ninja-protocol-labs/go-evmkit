package universalrouter

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUniversalRouterWriter = (*UniversalRouterWriter)(nil)

// IUniversalRouterWriter is the write surface of IUniversalRouter.
type IUniversalRouterWriter interface {
	Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error)
	ExecuteSigned(ctx context.Context, opts *bind.TransactOptions, req *ExecuteSignedRequest) (core.Transaction, error)
}

// UniversalRouterWriter implements IUniversalRouterWriter over a Client.
type UniversalRouterWriter struct {
	c rpc.Client
}

// NewUniversalRouterWriter returns an UniversalRouterWriter calling contracts via c.
func NewUniversalRouterWriter(c rpc.Client) *UniversalRouterWriter {
	return &UniversalRouterWriter{
		c: c,
	}
}

// Execute sends execute(commands, inputs[, deadline]) for req.Plan on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *UniversalRouterWriter) Execute(ctx context.Context, opts *bind.TransactOptions, req *ExecuteRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalrouter: execute: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("universalrouter: execute: %w: value must be nil", bind.ErrInvalidOptions)
	}

	commands, inputs, err := req.Plan.Encode()
	if err != nil {
		return nil, fmt.Errorf("universalrouter: execute: %w", err)
	}

	var calldata []byte
	if req.Deadline == nil {
		calldata, err = EncodeExecute(commands, inputs)
	} else {
		calldata, err = EncodeExecuteWithDeadline(commands, inputs, req.Deadline)
	}
	if err != nil {
		return nil, fmt.Errorf("universalrouter: execute: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("universalrouter: execute: %w", MapRevertError(err))
	}

	return signed, nil
}

// ExecuteSigned sends executeSigned for req.Plan on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *UniversalRouterWriter) ExecuteSigned(ctx context.Context, opts *bind.TransactOptions, req *ExecuteSignedRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("universalrouter: executeSigned: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("universalrouter: executeSigned: %w: value must be nil", bind.ErrInvalidOptions)
	}

	commands, inputs, err := req.Plan.Encode()
	if err != nil {
		return nil, fmt.Errorf("universalrouter: executeSigned: %w", err)
	}

	calldata, err := EncodeExecuteSigned(commands, inputs, req.Intent, req.Data, req.VerifySender, req.Nonce, req.Signature, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("universalrouter: executeSigned: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("universalrouter: executeSigned: %w", MapRevertError(err))
	}

	return signed, nil
}
