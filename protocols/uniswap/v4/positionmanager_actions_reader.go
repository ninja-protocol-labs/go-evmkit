package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerActionsReader = (*PositionManagerActionsReader)(nil)

// IPositionManagerActionsReader is the read surface of IPositionManagerActions.
type IPositionManagerActionsReader interface {
	NextTokenID(ctx context.Context, opts *bind.CallOptions, req *NextTokenIDRequest) (*big.Int, error)
	GetPositionLiquidity(ctx context.Context, opts *bind.CallOptions, req *GetPositionLiquidityRequest) (*big.Int, error)
	GetPoolAndPositionInfo(ctx context.Context, opts *bind.CallOptions, req *GetPoolAndPositionInfoRequest) (*PoolKey, *PositionInfo, error)
	PositionInfo(ctx context.Context, opts *bind.CallOptions, req *PositionInfoRequest) (*PositionInfo, error)
	PoolKeys(ctx context.Context, opts *bind.CallOptions, req *PoolKeysRequest) (*PoolKey, error)
}

// PositionManagerActionsReader implements IPositionManagerActionsReader over a Client.
type PositionManagerActionsReader struct {
	c rpc.Client
}

// NewPositionManagerActionsReader returns a PositionManagerActionsReader calling contracts via c.
func NewPositionManagerActionsReader(c rpc.Client) *PositionManagerActionsReader {
	return &PositionManagerActionsReader{
		c: c,
	}
}

// NextTokenID returns the token ID req.Contract will assign to its next minted position.
func (r *PositionManagerActionsReader) NextTokenID(ctx context.Context, opts *bind.CallOptions, req *NextTokenIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: nextTokenId: %w", err)
	}

	calldata, err := EncodeNextTokenID()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: nextTokenId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: nextTokenId: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodeNextTokenID(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: nextTokenId: %w", err)
	}

	return out, nil
}

// GetPositionLiquidity returns the liquidity of position req.TokenID.
func (r *PositionManagerActionsReader) GetPositionLiquidity(ctx context.Context, opts *bind.CallOptions, req *GetPositionLiquidityRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionLiquidity: %w", err)
	}

	calldata, err := EncodeGetPositionLiquidity(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionLiquidity: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodeGetPositionLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionLiquidity: %w", err)
	}

	return out, nil
}

// GetPoolAndPositionInfo returns the pool key and packed position info of position req.TokenID.
func (r *PositionManagerActionsReader) GetPoolAndPositionInfo(ctx context.Context, opts *bind.CallOptions, req *GetPoolAndPositionInfoRequest) (*PoolKey, *PositionInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: getPoolAndPositionInfo: %w", err)
	}

	calldata, err := EncodeGetPoolAndPositionInfo(req.TokenID)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: getPoolAndPositionInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: getPoolAndPositionInfo: %w", mapPositionManagerRevertError(err))
	}

	key, info, err := DecodeGetPoolAndPositionInfo(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv4: getPoolAndPositionInfo: %w", err)
	}

	return key, info, nil
}

// PositionInfo returns the packed position info of position req.TokenID.
func (r *PositionManagerActionsReader) PositionInfo(ctx context.Context, opts *bind.CallOptions, req *PositionInfoRequest) (*PositionInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: positionInfo: %w", err)
	}

	calldata, err := EncodePositionInfo(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: positionInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: positionInfo: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodePositionInfo(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: positionInfo: %w", err)
	}

	return out, nil
}

// PoolKeys returns the pool key req.Contract stored under the truncated 25-byte req.PoolID.
func (r *PositionManagerActionsReader) PoolKeys(ctx context.Context, opts *bind.CallOptions, req *PoolKeysRequest) (*PoolKey, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: poolKeys: %w", err)
	}

	calldata, err := EncodePoolKeys(req.PoolID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: poolKeys: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: poolKeys: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodePoolKeys(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: poolKeys: %w", err)
	}

	return out, nil
}
