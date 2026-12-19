package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolStateReader = (*PoolStateReader)(nil)

// IPoolStateReader is the read surface of IPoolState.
type IPoolStateReader interface {
	Slot0(ctx context.Context, opts *bind.CallOptions, req *Slot0Request) (*Slot0, error)
	FeeGrowthGlobal0X128(ctx context.Context, opts *bind.CallOptions, req *FeeGrowthGlobal0X128Request) (*big.Int, error)
	FeeGrowthGlobal1X128(ctx context.Context, opts *bind.CallOptions, req *FeeGrowthGlobal1X128Request) (*big.Int, error)
	ProtocolFees(ctx context.Context, opts *bind.CallOptions, req *ProtocolFeesRequest) (*ProtocolFees, error)
	Liquidity(ctx context.Context, opts *bind.CallOptions, req *LiquidityRequest) (*big.Int, error)
	Ticks(ctx context.Context, opts *bind.CallOptions, req *TicksRequest) (*TickInfo, error)
	TickBitmap(ctx context.Context, opts *bind.CallOptions, req *TickBitmapRequest) (*big.Int, error)
	Positions(ctx context.Context, opts *bind.CallOptions, req *PositionsRequest) (*PositionInfo, error)
	Observations(ctx context.Context, opts *bind.CallOptions, req *ObservationsRequest) (*ObservationInfo, error)
}

// PoolStateReader implements IPoolStateReader over a Client.
type PoolStateReader struct {
	c rpc.Client
}

// NewPoolStateReader returns a PoolStateReader calling contracts via c.
func NewPoolStateReader(c rpc.Client) *PoolStateReader {
	return &PoolStateReader{
		c: c,
	}
}

// Slot0 returns req.Contract's current price, tick and oracle/fee-protocol state.
func (r *PoolStateReader) Slot0(ctx context.Context, opts *bind.CallOptions, req *Slot0Request) (*Slot0, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: slot0: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSlot0())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: slot0: %w", mapPoolRevertError(err))
	}

	out, err := DecodeSlot0(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: slot0: %w", err)
	}

	return out, nil
}

// FeeGrowthGlobal0X128 returns req.Contract's all-time token0 fees per unit of liquidity, as Q128.
func (r *PoolStateReader) FeeGrowthGlobal0X128(ctx context.Context, opts *bind.CallOptions, req *FeeGrowthGlobal0X128Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: feeGrowthGlobal0X128: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFeeGrowthGlobal0X128())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeGrowthGlobal0X128: %w", mapPoolRevertError(err))
	}

	out, err := DecodeFeeGrowthGlobal0X128(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeGrowthGlobal0X128: %w", err)
	}

	return out, nil
}

// FeeGrowthGlobal1X128 returns req.Contract's all-time token1 fees per unit of liquidity, as Q128.
func (r *PoolStateReader) FeeGrowthGlobal1X128(ctx context.Context, opts *bind.CallOptions, req *FeeGrowthGlobal1X128Request) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: feeGrowthGlobal1X128: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFeeGrowthGlobal1X128())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeGrowthGlobal1X128: %w", mapPoolRevertError(err))
	}

	out, err := DecodeFeeGrowthGlobal1X128(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeGrowthGlobal1X128: %w", err)
	}

	return out, nil
}

// ProtocolFees returns req.Contract's uncollected protocol fees.
func (r *PoolStateReader) ProtocolFees(ctx context.Context, opts *bind.CallOptions, req *ProtocolFeesRequest) (*ProtocolFees, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: protocolFees: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolFees())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: protocolFees: %w", mapPoolRevertError(err))
	}

	out, err := DecodeProtocolFees(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: protocolFees: %w", err)
	}

	return out, nil
}

// Liquidity returns req.Contract's in-range liquidity.
func (r *PoolStateReader) Liquidity(ctx context.Context, opts *bind.CallOptions, req *LiquidityRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: liquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePoolLiquidity())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: liquidity: %w", mapPoolRevertError(err))
	}

	out, err := DecodePoolLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: liquidity: %w", err)
	}

	return out, nil
}

// Ticks returns req.Contract's state for req.Tick.
func (r *PoolStateReader) Ticks(ctx context.Context, opts *bind.CallOptions, req *TicksRequest) (*TickInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: ticks: %w", err)
	}

	calldata, err := EncodeTicks(req.Tick)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: ticks: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: ticks: %w", mapPoolRevertError(err))
	}

	out, err := DecodeTicks(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: ticks: %w", err)
	}

	return out, nil
}

// TickBitmap returns req.Contract's initialized-tick bitmap word at req.WordPosition.
func (r *PoolStateReader) TickBitmap(ctx context.Context, opts *bind.CallOptions, req *TickBitmapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: tickBitmap: %w", err)
	}

	calldata, err := EncodeTickBitmap(req.WordPosition)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tickBitmap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tickBitmap: %w", mapPoolRevertError(err))
	}

	out, err := DecodeTickBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: tickBitmap: %w", err)
	}

	return out, nil
}

// Positions returns req.Contract's position for req.Key, keccak256(owner, tickLower, tickUpper).
func (r *PoolStateReader) Positions(ctx context.Context, opts *bind.CallOptions, req *PositionsRequest) (*PositionInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", err)
	}

	calldata, err := EncodePositions(req.Key)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", mapPoolRevertError(err))
	}

	out, err := DecodePositions(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", err)
	}

	return out, nil
}

// Observations returns req.Contract's oracle observation at req.Index.
func (r *PoolStateReader) Observations(ctx context.Context, opts *bind.CallOptions, req *ObservationsRequest) (*ObservationInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: observations: %w", err)
	}

	calldata, err := EncodePoolObservations(req.Index)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: observations: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: observations: %w", mapPoolRevertError(err))
	}

	out, err := DecodePoolObservations(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: observations: %w", err)
	}

	return out, nil
}
