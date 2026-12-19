package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStateViewImmutablesReader = (*StateViewImmutablesReader)(nil)

// IStateViewImmutablesReader is the read surface of IStateViewImmutables.
type IStateViewImmutablesReader interface {
	PoolManager(ctx context.Context, opts *bind.CallOptions, req *PoolManagerRequest) (*types.Address, error)
}

// StateViewImmutablesReader implements IStateViewImmutablesReader over a Client.
type StateViewImmutablesReader struct {
	c rpc.Client
}

// NewStateViewImmutablesReader returns a StateViewImmutablesReader calling contracts via c.
func NewStateViewImmutablesReader(c rpc.Client) *StateViewImmutablesReader {
	return &StateViewImmutablesReader{
		c: c,
	}
}

// PoolManager returns req.Contract's immutable PoolManager address.
func (r *StateViewImmutablesReader) PoolManager(ctx context.Context, opts *bind.CallOptions, req *PoolManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewPoolManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStateViewPoolManager())
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewPoolManager: %w", err)
	}

	out, err := DecodeStateViewPoolManager(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: stateViewPoolManager: %w", err)
	}

	return out, nil
}
