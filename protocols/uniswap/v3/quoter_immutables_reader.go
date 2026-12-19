package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IQuoterImmutablesReader = (*QuoterImmutablesReader)(nil)

// IQuoterImmutablesReader is the read surface of IQuoterImmutables.
type IQuoterImmutablesReader interface {
	Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error)
	WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error)
}

// QuoterImmutablesReader implements IQuoterImmutablesReader over a Client.
type QuoterImmutablesReader struct {
	c rpc.Client
}

// NewQuoterImmutablesReader returns a QuoterImmutablesReader calling contracts via c.
func NewQuoterImmutablesReader(c rpc.Client) *QuoterImmutablesReader {
	return &QuoterImmutablesReader{
		c: c,
	}
}

// Factory returns the UniswapV3Factory req.Contract quotes against.
func (r *QuoterImmutablesReader) Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeQuoterFactory())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoterFactory(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	return out, nil
}

// WETH9 returns req.Contract's wrapped native token.
func (r *QuoterImmutablesReader) WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeQuoterWETH9())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoterWETH9(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", err)
	}

	return out, nil
}
