package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolActionsReader = (*PoolActionsReader)(nil)

// IPoolActionsReader is the read surface of IPoolActions.
type IPoolActionsReader interface {
	CallMint(ctx context.Context, opts *bind.CallOptions, req *PoolMintRequest) (*big.Int, *big.Int, error)
	CallCollect(ctx context.Context, opts *bind.CallOptions, req *PoolCollectRequest) (*big.Int, *big.Int, error)
	CallBurn(ctx context.Context, opts *bind.CallOptions, req *BurnRequest) (*big.Int, *big.Int, error)
	CallSwap(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*big.Int, *big.Int, error)
}

// PoolActionsReader implements IPoolActionsReader over a Client.
type PoolActionsReader struct {
	c rpc.Client
}

// NewPoolActionsReader returns a PoolActionsReader calling contracts via c.
func NewPoolActionsReader(c rpc.Client) *PoolActionsReader {
	return &PoolActionsReader{
		c: c,
	}
}

// CallMint runs mint via eth_call as opts.From, returning (amount0, amount1) or the revert.
func (r *PoolActionsReader) CallMint(ctx context.Context, opts *bind.CallOptions, req *PoolMintRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callMint: %w", err)
	}

	calldata, err := EncodeMint(req.Recipient, req.TickLower, req.TickUpper, req.Amount, req.CallbackData)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callMint: %w", mapPoolRevertError(err))
	}

	amount0, amount1, err := DecodeMint(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callMint: %w", err)
	}

	return amount0, amount1, nil
}

// CallCollect runs collect via eth_call as opts.From, returning (amount0, amount1) or the revert.
func (r *PoolActionsReader) CallCollect(ctx context.Context, opts *bind.CallOptions, req *PoolCollectRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", err)
	}

	calldata, err := EncodeCollect(req.Recipient, req.TickLower, req.TickUpper, req.Amount0Requested, req.Amount1Requested)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", mapPoolRevertError(err))
	}

	amount0, amount1, err := DecodeCollect(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", err)
	}

	return amount0, amount1, nil
}

// CallBurn runs burn via eth_call as opts.From, returning (amount0, amount1) or the revert.
func (r *PoolActionsReader) CallBurn(ctx context.Context, opts *bind.CallOptions, req *BurnRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callBurn: %w", err)
	}

	calldata, err := EncodeBurn(req.TickLower, req.TickUpper, req.Amount)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callBurn: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callBurn: %w", mapPoolRevertError(err))
	}

	amount0, amount1, err := DecodeBurn(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callBurn: %w", err)
	}

	return amount0, amount1, nil
}

// CallSwap runs swap via eth_call as opts.From, returning (amount0, amount1) or the revert.
func (r *PoolActionsReader) CallSwap(ctx context.Context, opts *bind.CallOptions, req *SwapRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callSwap: %w", err)
	}

	calldata, err := EncodeSwap(req.Recipient, req.ZeroForOne, req.AmountSpecified, req.SqrtPriceLimitX96, req.CallbackData)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callSwap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callSwap: %w", mapPoolRevertError(err))
	}

	amount0, amount1, err := DecodeSwap(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callSwap: %w", err)
	}

	return amount0, amount1, nil
}
