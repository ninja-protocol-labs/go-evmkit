package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IQuoterQuotesReader = (*QuoterQuotesReader)(nil)

// IQuoterQuotesReader is the read surface of IQuoterQuotes.
type IQuoterQuotesReader interface {
	CallQuoteExactInputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputSingleRequest) (*QuoteExactInputResult, error)
	CallQuoteExactInput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputRequest) (*QuoteExactInputResult, error)
	CallQuoteExactOutputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputSingleRequest) (*QuoteExactOutputResult, error)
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

// CallQuoteExactInputSingle runs quoteExactInputSingle via eth_call as opts.From, returning the output for req.Params.ExactAmount in or the revert.
func (r *QuoterQuotesReader) CallQuoteExactInputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputSingleRequest) (*QuoteExactInputResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInputSingle: %w", err)
	}

	calldata, err := EncodeQuoteExactInputSingle(req.Params)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInputSingle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInputSingle: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactInputSingle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInputSingle: %w", err)
	}

	return out, nil
}

// CallQuoteExactInput runs quoteExactInput via eth_call as opts.From, returning the final output for req.Params.ExactAmount of ExactCurrency in or the revert.
func (r *QuoterQuotesReader) CallQuoteExactInput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactInputRequest) (*QuoteExactInputResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInput: %w", err)
	}

	calldata, err := EncodeQuoteExactInput(req.Params)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInput: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInput: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactInput(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactInput: %w", err)
	}

	return out, nil
}

// CallQuoteExactOutputSingle runs quoteExactOutputSingle via eth_call as opts.From, returning the input required for req.Params.ExactAmount out or the revert.
func (r *QuoterQuotesReader) CallQuoteExactOutputSingle(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputSingleRequest) (*QuoteExactOutputResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutputSingle: %w", err)
	}

	calldata, err := EncodeQuoteExactOutputSingle(req.Params)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutputSingle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutputSingle: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactOutputSingle(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutputSingle: %w", err)
	}

	return out, nil
}

// CallQuoteExactOutput runs quoteExactOutput via eth_call as opts.From, returning the input required for req.Params.ExactAmount of ExactCurrency out or the revert.
func (r *QuoterQuotesReader) CallQuoteExactOutput(ctx context.Context, opts *bind.CallOptions, req *QuoteExactOutputRequest) (*QuoteExactOutputResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutput: %w", err)
	}

	calldata, err := EncodeQuoteExactOutput(req.Params)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutput: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutput: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoteExactOutput(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callQuoteExactOutput: %w", err)
	}

	return out, nil
}
