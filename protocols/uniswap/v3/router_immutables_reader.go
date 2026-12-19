package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterImmutablesReader = (*RouterImmutablesReader)(nil)

// IRouterImmutablesReader is the read surface of IRouterImmutables.
type IRouterImmutablesReader interface {
	Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error)
	WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error)
}

// RouterImmutablesReader implements IRouterImmutablesReader over a Client.
type RouterImmutablesReader struct {
	c rpc.Client
}

// NewRouterImmutablesReader returns a RouterImmutablesReader calling contracts via c.
func NewRouterImmutablesReader(c rpc.Client) *RouterImmutablesReader {
	return &RouterImmutablesReader{
		c: c,
	}
}

// Factory returns the UniswapV3Factory req.Contract routes through.
func (r *RouterImmutablesReader) Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRouterFactory())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRouterFactory(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	return out, nil
}

// WETH9 returns req.Contract's wrapped native token.
func (r *RouterImmutablesReader) WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRouterWETH9())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRouterWETH9(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", err)
	}

	return out, nil
}
