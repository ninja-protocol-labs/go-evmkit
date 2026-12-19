package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerPoolInitializerReader = (*PositionManagerPoolInitializerReader)(nil)

// IPositionManagerPoolInitializerReader is the read surface of IPositionManagerPoolInitializer.
type IPositionManagerPoolInitializerReader interface {
	CallInitializePool(ctx context.Context, opts *bind.CallOptions, req *InitializePoolRequest) (*big.Int, error)
}

// PositionManagerPoolInitializerReader implements IPositionManagerPoolInitializerReader over a Client.
type PositionManagerPoolInitializerReader struct {
	c rpc.Client
}

// NewPositionManagerPoolInitializerReader returns a PositionManagerPoolInitializerReader calling contracts via c.
func NewPositionManagerPoolInitializerReader(c rpc.Client) *PositionManagerPoolInitializerReader {
	return &PositionManagerPoolInitializerReader{
		c: c,
	}
}

// CallInitializePool runs initializePool via eth_call as opts.From, returning the new tick (type(int24).max if the pool existed) or the revert.
func (r *PositionManagerPoolInitializerReader) CallInitializePool(ctx context.Context, opts *bind.CallOptions, req *InitializePoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitializePool: %w", err)
	}

	calldata, err := EncodeInitializePool(req.Key, req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitializePool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitializePool: %w", mapPositionManagerRevertError(err))
	}

	tick, err := DecodeInitializePool(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: callInitializePool: %w", err)
	}

	return tick, nil
}
