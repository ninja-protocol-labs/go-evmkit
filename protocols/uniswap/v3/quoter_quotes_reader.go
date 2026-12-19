package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IQuoterQuotesReader = (*QuoterQuotesReader)(nil)

// IQuoterQuotesReader is the read surface of IQuoterQuotes.
type IQuoterQuotesReader interface {
	CallQuoteExactInputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputSingleRequest) (*QuoteExactInputSingleResult, error)
	CallQuoteExactInput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputRequest) (*QuoteExactInputResult, error)
	CallQuoteExactOutputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputSingleRequest) (*QuoteExactOutputSingleResult, error)
	CallQuoteExactOutput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputRequest) (*QuoteExactOutputResult, error)
}

// QuoterQuotesReader implements IQuoterQuotesReader over a Client.
type QuoterQuotesReader struct {
	c rpc.Client
}

// NewQuoterQuotesReader returns a QuoterQuotesReader calling contracts via c.
func NewQuoterQuotesReader(c rpc.Client) *QuoterQuotesReader {
	return &QuoterQuotesReader{
		c: c,
	}
}

// CallQuoteExactInputSingle quotes a single-pool exact-input swap via eth_call as opts.From.
func (r *QuoterQuotesReader) CallQuoteExactInputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputSingleRequest) (*QuoteExactInputSingleResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInputSingle: %w", err)
	}

	calldata, err := EncodeQuoteExactInputSingle(req.Params.TokenIn, req.Params.TokenOut, req.Params.AmountIn, req.Params.Fee, req.Params.SqrtPriceLimitX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInputSingle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInputSingle: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactInputSingle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInputSingle: %w", err)
	}

	return out, nil
}

// CallQuoteExactInput quotes an exact-input swap along req.Path (see EncodePath) via eth_call as opts.From.
func (r *QuoterQuotesReader) CallQuoteExactInput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputRequest) (*QuoteExactInputResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInput: %w", err)
	}

	calldata, err := EncodeQuoteExactInput(req.Path, req.AmountIn)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInput: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInput: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactInput(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInput: %w", err)
	}

	if hops, _ := PathHopCount(req.Path); len(out.SqrtPriceX96AfterList) != hops || len(out.InitializedTicksCrossedList) != hops {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactInput: %w: %d prices and %d tick counts for %d hops", rpc.ErrInvalidResponse, len(out.SqrtPriceX96AfterList), len(out.InitializedTicksCrossedList), hops)
	}

	return out, nil
}

// CallQuoteExactOutputSingle quotes a single-pool exact-output swap via eth_call as opts.From.
func (r *QuoterQuotesReader) CallQuoteExactOutputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputSingleRequest) (*QuoteExactOutputSingleResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutputSingle: %w", err)
	}

	calldata, err := EncodeQuoteExactOutputSingle(req.Params.TokenIn, req.Params.TokenOut, req.Params.Amount, req.Params.Fee, req.Params.SqrtPriceLimitX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutputSingle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutputSingle: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactOutputSingle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutputSingle: %w", err)
	}

	return out, nil
}

// CallQuoteExactOutput quotes an exact-output swap along req.Path, which runs tokenOut to tokenIn, via eth_call as opts.From.
func (r *QuoterQuotesReader) CallQuoteExactOutput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputRequest) (*QuoteExactOutputResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutput: %w", err)
	}

	calldata, err := EncodeQuoteExactOutput(req.Path, req.AmountOut)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutput: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutput: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactOutput(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutput: %w", err)
	}

	if hops, _ := PathHopCount(req.Path); len(out.SqrtPriceX96AfterList) != hops || len(out.InitializedTicksCrossedList) != hops {
		return nil, fmt.Errorf("uniswapv3: callQuoteExactOutput: %w: %d prices and %d tick counts for %d hops", rpc.ErrInvalidResponse, len(out.SqrtPriceX96AfterList), len(out.InitializedTicksCrossedList), hops)
	}

	return out, nil
}
