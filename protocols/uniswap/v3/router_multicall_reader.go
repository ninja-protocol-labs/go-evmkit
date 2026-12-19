package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterMulticallReader = (*RouterMulticallReader)(nil)

// IRouterMulticallReader is the read surface of IRouterMulticall.
type IRouterMulticallReader interface {
	CallMulticall(ctx context.Context, opts *bind.CallOptions, req *RouterMulticallRequest) ([][]byte, error)
}

// RouterMulticallReader implements IRouterMulticallReader over a Client.
type RouterMulticallReader struct {
	c rpc.Client
}

// NewRouterMulticallReader returns a RouterMulticallReader calling contracts via c.
func NewRouterMulticallReader(c rpc.Client) *RouterMulticallReader {
	return &RouterMulticallReader{
		c: c,
	}
}

// CallMulticall runs multicall via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *RouterMulticallReader) CallMulticall(ctx context.Context, opts *bind.CallOptions, req *RouterMulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w: value must be nil", bind.ErrInvalidOptions)
	}

	var calldata []byte
	var err error
	if req.Deadline != nil {
		calldata, err = EncodeRouterMulticallWithDeadline(req.Deadline, req.Data)
	} else {
		calldata, err = EncodeRouterMulticall(req.Data)
	}
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", mapRouterRevertError(err))
	}

	results, err := DecodeRouterMulticall(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callMulticall: %w", err)
	}

	return results, nil
}
