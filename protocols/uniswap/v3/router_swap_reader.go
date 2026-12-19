package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterSwapReader = (*RouterSwapReader)(nil)

// IRouterSwapReader is the read surface of IRouterSwap.
type IRouterSwapReader interface {
	CallExactInputSingle(ctx context.Context, opts *bind.CallOptions, req *ExactInputSingleRequest) (*big.Int, error)
	CallExactInput(ctx context.Context, opts *bind.CallOptions, req *ExactInputRequest) (*big.Int, error)
	CallExactOutputSingle(ctx context.Context, opts *bind.CallOptions, req *ExactOutputSingleRequest) (*big.Int, error)
	CallExactOutput(ctx context.Context, opts *bind.CallOptions, req *ExactOutputRequest) (*big.Int, error)
}

// RouterSwapReader implements IRouterSwapReader over a Client.
type RouterSwapReader struct {
	c rpc.Client
}

// NewRouterSwapReader returns a RouterSwapReader calling contracts via c.
func NewRouterSwapReader(c rpc.Client) *RouterSwapReader {
	return &RouterSwapReader{
		c: c,
	}
}

// CallExactInputSingle runs exactInputSingle via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *RouterSwapReader) CallExactInputSingle(ctx context.Context, opts *bind.CallOptions, req *ExactInputSingleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInputSingle: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInputSingle: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactInputSingle(req.Params.TokenIn, req.Params.TokenOut, req.Params.Fee, req.Params.Recipient, req.Params.AmountIn, req.Params.AmountOutMinimum, req.Params.SqrtPriceLimitX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInputSingle: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInputSingle: %w", mapRouterRevertError(err))
	}

	amountOut, err := DecodeExactInputSingle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInputSingle: %w", err)
	}

	return amountOut, nil
}

// CallExactInput runs exactInput via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *RouterSwapReader) CallExactInput(ctx context.Context, opts *bind.CallOptions, req *ExactInputRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInput: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInput: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactInput(req.Params.Path, req.Params.Recipient, req.Params.AmountIn, req.Params.AmountOutMinimum)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInput: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInput: %w", mapRouterRevertError(err))
	}

	amountOut, err := DecodeExactInput(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactInput: %w", err)
	}

	return amountOut, nil
}

// CallExactOutputSingle runs exactOutputSingle via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *RouterSwapReader) CallExactOutputSingle(ctx context.Context, opts *bind.CallOptions, req *ExactOutputSingleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutputSingle: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutputSingle: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactOutputSingle(req.Params.TokenIn, req.Params.TokenOut, req.Params.Fee, req.Params.Recipient, req.Params.AmountOut, req.Params.AmountInMaximum, req.Params.SqrtPriceLimitX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutputSingle: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutputSingle: %w", mapRouterRevertError(err))
	}

	amountIn, err := DecodeExactOutputSingle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutputSingle: %w", err)
	}

	return amountIn, nil
}

// CallExactOutput runs exactOutput via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *RouterSwapReader) CallExactOutput(ctx context.Context, opts *bind.CallOptions, req *ExactOutputRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutput: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutput: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactOutput(req.Params.Path, req.Params.Recipient, req.Params.AmountOut, req.Params.AmountInMaximum)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutput: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutput: %w", mapRouterRevertError(err))
	}

	amountIn, err := DecodeExactOutput(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callExactOutput: %w", err)
	}

	return amountIn, nil
}
