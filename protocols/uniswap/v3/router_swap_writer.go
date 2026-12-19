package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterSwapWriter = (*RouterSwapWriter)(nil)

// IRouterSwapWriter is the write surface of IRouterSwap.
type IRouterSwapWriter interface {
	ExactInputSingle(ctx context.Context, opts *bind.TransactOptions, req *ExactInputSingleRequest) (core.Transaction, error)
	ExactInput(ctx context.Context, opts *bind.TransactOptions, req *ExactInputRequest) (core.Transaction, error)
	ExactOutputSingle(ctx context.Context, opts *bind.TransactOptions, req *ExactOutputSingleRequest) (core.Transaction, error)
	ExactOutput(ctx context.Context, opts *bind.TransactOptions, req *ExactOutputRequest) (core.Transaction, error)
}

// RouterSwapWriter implements IRouterSwapWriter over a Client.
type RouterSwapWriter struct {
	c rpc.Client
}

// NewRouterSwapWriter returns a RouterSwapWriter calling contracts via c.
func NewRouterSwapWriter(c rpc.Client) *RouterSwapWriter {
	return &RouterSwapWriter{
		c: c,
	}
}

// ExactInputSingle swaps exactly Params.AmountIn of TokenIn for as much TokenOut as possible in one pool, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *RouterSwapWriter) ExactInputSingle(ctx context.Context, opts *bind.TransactOptions, req *ExactInputSingleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: exactInputSingle: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: exactInputSingle: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactInputSingle(req.Params.TokenIn, req.Params.TokenOut, req.Params.Fee, req.Params.Recipient, req.Params.AmountIn, req.Params.AmountOutMinimum, req.Params.SqrtPriceLimitX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: exactInputSingle: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: exactInputSingle: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// ExactInput swaps exactly Params.AmountIn along Params.Path (see EncodePath), signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *RouterSwapWriter) ExactInput(ctx context.Context, opts *bind.TransactOptions, req *ExactInputRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: exactInput: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: exactInput: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactInput(req.Params.Path, req.Params.Recipient, req.Params.AmountIn, req.Params.AmountOutMinimum)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: exactInput: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: exactInput: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// ExactOutputSingle swaps as little TokenIn as possible for exactly Params.AmountOut in one pool, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *RouterSwapWriter) ExactOutputSingle(ctx context.Context, opts *bind.TransactOptions, req *ExactOutputSingleRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: exactOutputSingle: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: exactOutputSingle: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactOutputSingle(req.Params.TokenIn, req.Params.TokenOut, req.Params.Fee, req.Params.Recipient, req.Params.AmountOut, req.Params.AmountInMaximum, req.Params.SqrtPriceLimitX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: exactOutputSingle: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: exactOutputSingle: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// ExactOutput swaps for exactly Params.AmountOut along Params.Path, which runs tokenOut to tokenIn, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *RouterSwapWriter) ExactOutput(ctx context.Context, opts *bind.TransactOptions, req *ExactOutputRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: exactOutput: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: exactOutput: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeExactOutput(req.Params.Path, req.Params.Recipient, req.Params.AmountOut, req.Params.AmountInMaximum)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: exactOutput: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: exactOutput: %w", mapRouterRevertError(err))
	}

	return signed, nil
}
