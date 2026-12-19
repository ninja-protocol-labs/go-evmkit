package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterReader = (*RouterReader)(nil)

// IRouterReader is the read surface of IRouter.
type IRouterReader interface {
	CallExecuteActions(ctx context.Context, opts *bind.CallOptions, req *ExecuteActionsRequest) error
}

// RouterReader implements IRouterReader over a Client.
type RouterReader struct {
	c rpc.Client
}

// NewRouterReader returns a RouterReader calling contracts via c.
func NewRouterReader(c rpc.Client) *RouterReader {
	return &RouterReader{
		c: c,
	}
}

// CallExecuteActions runs executeActions via eth_call as opts.From with req.NativeAmount as msg.value (opts.Value must be nil), returning nil or the revert.
func (r *RouterReader) CallExecuteActions(ctx context.Context, opts *bind.CallOptions, req *ExecuteActionsRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("uniswapv4: callExecuteActions: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return fmt.Errorf("uniswapv4: callExecuteActions: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExecuteActions(req.Actions, req.Params)
	if err != nil {
		return fmt.Errorf("uniswapv4: callExecuteActions: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	if _, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata); err != nil {
		return fmt.Errorf("uniswapv4: callExecuteActions: %w", mapRouterRevertError(err))
	}

	return nil
}
