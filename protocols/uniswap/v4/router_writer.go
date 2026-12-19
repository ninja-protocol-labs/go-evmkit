package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterWriter = (*RouterWriter)(nil)

// IRouterWriter is the write surface of IRouter.
type IRouterWriter interface {
	ExecuteActions(ctx context.Context, opts *bind.TransactOptions, req *ExecuteActionsRequest) (core.Transaction, error)
}

// RouterWriter implements IRouterWriter over a Client.
type RouterWriter struct {
	c rpc.Client
}

// NewRouterWriter returns a RouterWriter calling contracts via c.
func NewRouterWriter(c rpc.Client) *RouterWriter {
	return &RouterWriter{
		c: c,
	}
}

// ExecuteActions sends executeActions(abi.encode(actions, params)) on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *RouterWriter) ExecuteActions(ctx context.Context, opts *bind.TransactOptions, req *ExecuteActionsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: executeActions: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: executeActions: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecuteActions(req.Actions, req.Params)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: executeActions: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: executeActions: %w", mapRouterRevertError(err))
	}

	return signed, nil
}
