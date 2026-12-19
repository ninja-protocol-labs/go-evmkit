package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStateViewTicksReader = (*StateViewTicksReader)(nil)

// IStateViewTicksReader is the read surface of IStateViewTicks.
type IStateViewTicksReader interface {
	GetTickInfo(ctx context.Context, opts *bind.CallOptions, req *GetTickInfoRequest) (*TickInfo, error)
	GetTickLiquidity(ctx context.Context, opts *bind.CallOptions, req *GetTickLiquidityRequest) (*TickLiquidity, error)
	GetTickFeeGrowthOutside(ctx context.Context, opts *bind.CallOptions, req *GetTickFeeGrowthOutsideRequest) (*TickFeeGrowthOutside, error)
	GetTickBitmap(ctx context.Context, opts *bind.CallOptions, req *GetTickBitmapRequest) (*big.Int, error)
}

// StateViewTicksReader implements IStateViewTicksReader over a Client.
type StateViewTicksReader struct {
	c rpc.Client
}

// NewStateViewTicksReader returns a StateViewTicksReader calling contracts via c.
func NewStateViewTicksReader(c rpc.Client) *StateViewTicksReader {
	return &StateViewTicksReader{
		c: c,
	}
}

// GetTickInfo returns req.PoolID's full info for req.Tick.
func (r *StateViewTicksReader) GetTickInfo(ctx context.Context, opts *bind.CallOptions, req *GetTickInfoRequest) (*TickInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickInfo: %w", err)
	}

	calldata, err := EncodeGetTickInfo(req.PoolID, req.Tick)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickInfo: %w", err)
	}

	out, err := DecodeGetTickInfo(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickInfo: %w", err)
	}

	return out, nil
}

// GetTickLiquidity returns req.PoolID's liquidityGross and liquidityNet for req.Tick.
func (r *StateViewTicksReader) GetTickLiquidity(ctx context.Context, opts *bind.CallOptions, req *GetTickLiquidityRequest) (*TickLiquidity, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickLiquidity: %w", err)
	}

	calldata, err := EncodeGetTickLiquidity(req.PoolID, req.Tick)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickLiquidity: %w", err)
	}

	out, err := DecodeGetTickLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickLiquidity: %w", err)
	}

	return out, nil
}

// GetTickFeeGrowthOutside returns req.PoolID's fee growth outside req.Tick, X128.
func (r *StateViewTicksReader) GetTickFeeGrowthOutside(ctx context.Context, opts *bind.CallOptions, req *GetTickFeeGrowthOutsideRequest) (*TickFeeGrowthOutside, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickFeeGrowthOutside: %w", err)
	}

	calldata, err := EncodeGetTickFeeGrowthOutside(req.PoolID, req.Tick)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickFeeGrowthOutside: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickFeeGrowthOutside: %w", err)
	}

	out, err := DecodeGetTickFeeGrowthOutside(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickFeeGrowthOutside: %w", err)
	}

	return out, nil
}

// GetTickBitmap returns req.PoolID's tick bitmap word at req.WordPosition, i.e. (tick / tickSpacing) >> 8.
func (r *StateViewTicksReader) GetTickBitmap(ctx context.Context, opts *bind.CallOptions, req *GetTickBitmapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickBitmap: %w", err)
	}

	calldata, err := EncodeGetTickBitmap(req.PoolID, req.WordPosition)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickBitmap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickBitmap: %w", err)
	}

	out, err := DecodeGetTickBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getTickBitmap: %w", err)
	}

	return out, nil
}
