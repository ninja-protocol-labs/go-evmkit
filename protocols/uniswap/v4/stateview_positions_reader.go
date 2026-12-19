package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStateViewPositionsReader = (*StateViewPositionsReader)(nil)

// IStateViewPositionsReader is the read surface of IStateViewPositions.
type IStateViewPositionsReader interface {
	GetPositionInfo(ctx context.Context, opts *bind.CallOptions, req *GetPositionInfoRequest) (*PositionState, error)
	GetPositionInfoByID(ctx context.Context, opts *bind.CallOptions, req *GetPositionInfoByIDRequest) (*PositionState, error)
	GetPositionLiquidity(ctx context.Context, opts *bind.CallOptions, req *StateViewGetPositionLiquidityRequest) (*big.Int, error)
}

// StateViewPositionsReader implements IStateViewPositionsReader over a Client.
type StateViewPositionsReader struct {
	c rpc.Client
}

// NewStateViewPositionsReader returns a StateViewPositionsReader calling contracts via c.
func NewStateViewPositionsReader(c rpc.Client) *StateViewPositionsReader {
	return &StateViewPositionsReader{
		c: c,
	}
}

// GetPositionInfo returns the position (req.Owner, req.TickLower, req.TickUpper, req.Salt) in req.PoolID.
func (r *StateViewPositionsReader) GetPositionInfo(ctx context.Context, opts *bind.CallOptions, req *GetPositionInfoRequest) (*PositionState, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfo: %w", err)
	}

	calldata, err := EncodeGetPositionInfo(req.PoolID, req.Owner, req.TickLower, req.TickUpper, req.Salt)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfo: %w", err)
	}

	out, err := DecodeGetPositionInfo(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfo: %w", err)
	}

	return out, nil
}

// GetPositionInfoByID returns the position req.PositionID in req.PoolID, with the ID computed by CalculatePositionKey.
func (r *StateViewPositionsReader) GetPositionInfoByID(ctx context.Context, opts *bind.CallOptions, req *GetPositionInfoByIDRequest) (*PositionState, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfoByID: %w", err)
	}

	calldata, err := EncodeGetPositionInfoByID(req.PoolID, req.PositionID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfoByID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfoByID: %w", err)
	}

	out, err := DecodeGetPositionInfo(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: getPositionInfoByID: %w", err)
	}

	return out, nil
}

// GetPositionLiquidity returns the liquidity of position req.PositionID in req.PoolID.
func (r *StateViewPositionsReader) GetPositionLiquidity(ctx context.Context, opts *bind.CallOptions, req *StateViewGetPositionLiquidityRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewGetPositionLiquidity: %w", err)
	}

	calldata, err := EncodeStateViewGetPositionLiquidity(req.PoolID, req.PositionID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewGetPositionLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewGetPositionLiquidity: %w", err)
	}

	out, err := DecodeStateViewGetPositionLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewGetPositionLiquidity: %w", err)
	}

	return out, nil
}
