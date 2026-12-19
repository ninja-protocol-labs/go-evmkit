package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStateViewPoolReader = (*StateViewPoolReader)(nil)

// IStateViewPoolReader is the read surface of IStateViewPool.
type IStateViewPoolReader interface {
	GetSlot0(ctx context.Context, opts *bind.CallOptions, req *GetSlot0Request) (*Slot0, error)
	GetLiquidity(ctx context.Context, opts *bind.CallOptions, req *GetLiquidityRequest) (*big.Int, error)
	GetFeeGrowthGlobals(ctx context.Context, opts *bind.CallOptions, req *GetFeeGrowthGlobalsRequest) (*FeeGrowthGlobals, error)
	GetFeeGrowthInside(ctx context.Context, opts *bind.CallOptions, req *GetFeeGrowthInsideRequest) (*FeeGrowthInside, error)
}

// StateViewPoolReader implements IStateViewPoolReader over a Client.
type StateViewPoolReader struct {
	c rpc.Client
}

// NewStateViewPoolReader returns a StateViewPoolReader calling contracts via c.
func NewStateViewPoolReader(c rpc.Client) *StateViewPoolReader {
	return &StateViewPoolReader{
		c: c,
	}
}

// GetSlot0 returns req.PoolID's sqrtPriceX96, tick, protocolFee and lpFee, where an uninitialized pool reads as all zero.
func (r *StateViewPoolReader) GetSlot0(ctx context.Context, opts *bind.CallOptions, req *GetSlot0Request) (*Slot0, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getSlot0: %w", err)
	}

	calldata, err := EncodeGetSlot0(req.PoolID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getSlot0: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getSlot0: %w", err)
	}

	out, err := DecodeGetSlot0(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getSlot0: %w", err)
	}

	return out, nil
}

// GetLiquidity returns req.PoolID's current in-range liquidity.
func (r *StateViewPoolReader) GetLiquidity(ctx context.Context, opts *bind.CallOptions, req *GetLiquidityRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getLiquidity: %w", err)
	}

	calldata, err := EncodeGetLiquidity(req.PoolID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getLiquidity: %w", err)
	}

	out, err := DecodeGetLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getLiquidity: %w", err)
	}

	return out, nil
}

// GetFeeGrowthGlobals returns req.PoolID's global fee growth per unit of liquidity, X128.
func (r *StateViewPoolReader) GetFeeGrowthGlobals(ctx context.Context, opts *bind.CallOptions, req *GetFeeGrowthGlobalsRequest) (*FeeGrowthGlobals, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthGlobals: %w", err)
	}

	calldata, err := EncodeGetFeeGrowthGlobals(req.PoolID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthGlobals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthGlobals: %w", err)
	}

	out, err := DecodeGetFeeGrowthGlobals(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthGlobals: %w", err)
	}

	return out, nil
}

// GetFeeGrowthInside returns req.PoolID's up-to-date fee growth within [req.TickLower, req.TickUpper], X128.
func (r *StateViewPoolReader) GetFeeGrowthInside(ctx context.Context, opts *bind.CallOptions, req *GetFeeGrowthInsideRequest) (*FeeGrowthInside, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthInside: %w", err)
	}

	calldata, err := EncodeGetFeeGrowthInside(req.PoolID, req.TickLower, req.TickUpper)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthInside: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthInside: %w", err)
	}

	out, err := DecodeGetFeeGrowthInside(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getFeeGrowthInside: %w", err)
	}

	return out, nil
}
