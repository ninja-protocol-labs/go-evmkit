package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolDerivedStateReader = (*PoolDerivedStateReader)(nil)

// IPoolDerivedStateReader is the read surface of IPoolDerivedState.
type IPoolDerivedStateReader interface {
	Observe(ctx context.Context, opts *bind.CallOptions, req *ObserveRequest) (*ObserveResult, error)
	SnapshotCumulativesInside(ctx context.Context, opts *bind.CallOptions, req *SnapshotCumulativesInsideRequest) (*SnapshotCumulativesInside, error)
}

// PoolDerivedStateReader implements IPoolDerivedStateReader over a Client.
type PoolDerivedStateReader struct {
	c rpc.Client
}

// NewPoolDerivedStateReader returns a PoolDerivedStateReader calling contracts via c.
func NewPoolDerivedStateReader(c rpc.Client) *PoolDerivedStateReader {
	return &PoolDerivedStateReader{
		c: c,
	}
}

// Observe returns req.Contract's cumulative tick and seconds-per-liquidity as of each of req.SecondsAgos.
func (r *PoolDerivedStateReader) Observe(ctx context.Context, opts *bind.CallOptions, req *ObserveRequest) (*ObserveResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: observe: %w", err)
	}

	calldata, err := EncodeObserve(req.SecondsAgos)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: observe: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: observe: %w", mapPoolRevertError(err))
	}

	out, err := DecodeObserve(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: observe: %w", err)
	}
	if len(out.TickCumulatives) != len(req.SecondsAgos) || len(out.SecondsPerLiquidityCumulativeX128s) != len(req.SecondsAgos) {
		return nil, fmt.Errorf("uniswapv3: observe: %w: %d tick and %d liquidity cumulatives for %d secondsAgos", rpc.ErrInvalidResponse, len(out.TickCumulatives), len(out.SecondsPerLiquidityCumulativeX128s), len(req.SecondsAgos))
	}

	return out, nil
}

// SnapshotCumulativesInside returns req.Contract's cumulatives inside [req.TickLower, req.TickUpper].
func (r *PoolDerivedStateReader) SnapshotCumulativesInside(ctx context.Context, opts *bind.CallOptions, req *SnapshotCumulativesInsideRequest) (*SnapshotCumulativesInside, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: snapshotCumulativesInside: %w", err)
	}

	calldata, err := EncodeSnapshotCumulativesInside(req.TickLower, req.TickUpper)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: snapshotCumulativesInside: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: snapshotCumulativesInside: %w", mapPoolRevertError(err))
	}

	out, err := DecodeSnapshotCumulativesInside(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: snapshotCumulativesInside: %w", err)
	}

	return out, nil
}
