package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMPoolInitializerReader = (*NFPMPoolInitializerReader)(nil)

// INFPMPoolInitializerReader is the read surface of INFPMPoolInitializer.
type INFPMPoolInitializerReader interface {
	CallCreateAndInitializePoolIfNecessary(ctx context.Context, opts *bind.CallOptions, req *CreateAndInitializePoolIfNecessaryRequest) (*types.Address, error)
}

// NFPMPoolInitializerReader implements INFPMPoolInitializerReader over a Client.
type NFPMPoolInitializerReader struct {
	c rpc.Client
}

// NewNFPMPoolInitializerReader returns a NFPMPoolInitializerReader calling contracts via c.
func NewNFPMPoolInitializerReader(c rpc.Client) *NFPMPoolInitializerReader {
	return &NFPMPoolInitializerReader{
		c: c,
	}
}

// CallCreateAndInitializePoolIfNecessary runs createAndInitializePoolIfNecessary via eth_call as opts.From, returning its result or the revert.
func (r *NFPMPoolInitializerReader) CallCreateAndInitializePoolIfNecessary(ctx context.Context, opts *bind.CallOptions, req *CreateAndInitializePoolIfNecessaryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreateAndInitializePoolIfNecessary: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: callCreateAndInitializePoolIfNecessary: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeCreateAndInitializePoolIfNecessary(req.Token0, req.Token1, req.Fee, req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreateAndInitializePoolIfNecessary: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreateAndInitializePoolIfNecessary: %w", mapNFPMRevertError(err))
	}

	pool, err := DecodeCreateAndInitializePoolIfNecessary(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreateAndInitializePoolIfNecessary: %w", err)
	}

	return pool, nil
}
