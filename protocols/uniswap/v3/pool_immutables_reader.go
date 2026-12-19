package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolImmutablesReader = (*PoolImmutablesReader)(nil)

// IPoolImmutablesReader is the read surface of IPoolImmutables.
type IPoolImmutablesReader interface {
	Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error)
	Token0(ctx context.Context, opts *bind.CallOptions, req *Token0Request) (*types.Address, error)
	Token1(ctx context.Context, opts *bind.CallOptions, req *Token1Request) (*types.Address, error)
	Fee(ctx context.Context, opts *bind.CallOptions, req *FeeRequest) (*big.Int, error)
	TickSpacing(ctx context.Context, opts *bind.CallOptions, req *TickSpacingRequest) (*big.Int, error)
	MaxLiquidityPerTick(ctx context.Context, opts *bind.CallOptions, req *MaxLiquidityPerTickRequest) (*big.Int, error)
}

// PoolImmutablesReader implements IPoolImmutablesReader over a Client.
type PoolImmutablesReader struct {
	c rpc.Client
}

// NewPoolImmutablesReader returns a PoolImmutablesReader calling contracts via c.
func NewPoolImmutablesReader(c rpc.Client) *PoolImmutablesReader {
	return &PoolImmutablesReader{
		c: c,
	}
}

// Factory returns the UniswapV3Factory that deployed req.Contract.
func (r *PoolImmutablesReader) Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFactory())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", mapPoolRevertError(err))
	}

	out, err := DecodeFactory(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	return out, nil
}

// Token0 returns req.Contract's token0 (the lower-sorted token).
func (r *PoolImmutablesReader) Token0(ctx context.Context, opts *bind.CallOptions, req *Token0Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: token0: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken0())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: token0: %w", mapPoolRevertError(err))
	}

	out, err := DecodeToken0(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: token0: %w", err)
	}

	return out, nil
}

// Token1 returns req.Contract's token1 (the higher-sorted token).
func (r *PoolImmutablesReader) Token1(ctx context.Context, opts *bind.CallOptions, req *Token1Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: token1: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken1())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: token1: %w", mapPoolRevertError(err))
	}

	out, err := DecodeToken1(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: token1: %w", err)
	}

	return out, nil
}

// Fee returns req.Contract's fee in hundredths of a bip.
func (r *PoolImmutablesReader) Fee(ctx context.Context, opts *bind.CallOptions, req *FeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: fee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePoolFee())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: fee: %w", mapPoolRevertError(err))
	}

	out, err := DecodePoolFee(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: fee: %w", err)
	}

	return out, nil
}

// TickSpacing returns req.Contract's tick spacing.
func (r *PoolImmutablesReader) TickSpacing(ctx context.Context, opts *bind.CallOptions, req *TickSpacingRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: tickSpacing: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePoolTickSpacing())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tickSpacing: %w", mapPoolRevertError(err))
	}

	out, err := DecodePoolTickSpacing(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tickSpacing: %w", err)
	}

	return out, nil
}

// MaxLiquidityPerTick returns the most liquidity any tick of req.Contract can hold.
func (r *PoolImmutablesReader) MaxLiquidityPerTick(ctx context.Context, opts *bind.CallOptions, req *MaxLiquidityPerTickRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: maxLiquidityPerTick: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxLiquidityPerTick())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: maxLiquidityPerTick: %w", mapPoolRevertError(err))
	}

	out, err := DecodeMaxLiquidityPerTick(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: maxLiquidityPerTick: %w", err)
	}

	return out, nil
}
