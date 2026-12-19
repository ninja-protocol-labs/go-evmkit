package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerImmutablesReader = (*PositionManagerImmutablesReader)(nil)

// IPositionManagerImmutablesReader is the read surface of IPositionManagerImmutables.
type IPositionManagerImmutablesReader interface {
	PoolManager(ctx context.Context, opts *bind.CallOptions, req *PoolManagerRequest) (*types.Address, error)
	WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error)
	Permit2(ctx context.Context, opts *bind.CallOptions, req *Permit2Request) (*types.Address, error)
}

// PositionManagerImmutablesReader implements IPositionManagerImmutablesReader over a Client.
type PositionManagerImmutablesReader struct {
	c rpc.Client
}

// NewPositionManagerImmutablesReader returns a PositionManagerImmutablesReader calling contracts via c.
func NewPositionManagerImmutablesReader(c rpc.Client) *PositionManagerImmutablesReader {
	return &PositionManagerImmutablesReader{
		c: c,
	}
}

// PoolManager returns the PoolManager req.Contract was deployed against.
func (r *PositionManagerImmutablesReader) PoolManager(ctx context.Context, opts *bind.CallOptions, req *PoolManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: poolManager: %w", err)
	}

	calldata, err := EncodePoolManager()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: poolManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: poolManager: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodePoolManager(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: poolManager: %w", err)
	}

	return out, nil
}

// WETH9 returns the WETH9 req.Contract wraps and unwraps native ETH through.
func (r *PositionManagerImmutablesReader) WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: weth9: %w", err)
	}

	calldata, err := EncodeWETH9()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: weth9: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: weth9: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodeWETH9(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: weth9: %w", err)
	}

	return out, nil
}

// Permit2 returns the Permit2 req.Contract forwards permit and permitBatch to.
func (r *PositionManagerImmutablesReader) Permit2(ctx context.Context, opts *bind.CallOptions, req *Permit2Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2: %w", err)
	}

	calldata, err := EncodePermit2Contract()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodePermit2Contract(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: permit2: %w", err)
	}

	return out, nil
}
