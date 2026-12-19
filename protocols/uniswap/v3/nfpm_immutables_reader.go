package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMImmutablesReader = (*NFPMImmutablesReader)(nil)

// INFPMImmutablesReader is the read surface of INFPMImmutables.
type INFPMImmutablesReader interface {
	Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error)
	WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error)
}

// NFPMImmutablesReader implements INFPMImmutablesReader over a Client.
type NFPMImmutablesReader struct {
	c rpc.Client
}

// NewNFPMImmutablesReader returns a NFPMImmutablesReader calling contracts via c.
func NewNFPMImmutablesReader(c rpc.Client) *NFPMImmutablesReader {
	return &NFPMImmutablesReader{
		c: c,
	}
}

// Factory returns the UniswapV3Factory req.Contract mints positions against.
func (r *NFPMImmutablesReader) Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNfpmFactory())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeNfpmFactory(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: factory: %w", err)
	}

	return out, nil
}

// WETH9 returns the wrapped native token req.Contract unwraps to and from.
func (r *NFPMImmutablesReader) WETH9(ctx context.Context, opts *bind.CallOptions, req *WETH9Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWETH9())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeWETH9(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: weth9: %w", err)
	}

	return out, nil
}
