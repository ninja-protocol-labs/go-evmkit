package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IFactoryReader = (*FactoryReader)(nil)

// IFactoryReader is the read surface of IFactory.
type IFactoryReader interface {
	Owner(ctx context.Context, opts *bind.CallOptions, req *OwnerRequest) (*types.Address, error)
	FeeAmountTickSpacing(ctx context.Context, opts *bind.CallOptions, req *FeeAmountTickSpacingRequest) (*big.Int, error)
	GetPool(ctx context.Context, opts *bind.CallOptions, req *GetPoolRequest) (*types.Address, error)
	CallCreatePool(ctx context.Context, opts *bind.CallOptions, req *CreatePoolRequest) (*types.Address, error)
}

// FactoryReader implements IFactoryReader over a Client.
type FactoryReader struct {
	c rpc.Client
}

// NewFactoryReader returns a FactoryReader calling contracts via c.
func NewFactoryReader(c rpc.Client) *FactoryReader {
	return &FactoryReader{
		c: c,
	}
}

// Owner returns req.Contract's owner, the only account allowed to call SetOwner/EnableFeeAmount.
func (r *FactoryReader) Owner(ctx context.Context, opts *bind.CallOptions, req *OwnerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: owner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOwner())
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: owner: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeOwner(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: owner: %w", err)
	}

	return out, nil
}

// FeeAmountTickSpacing returns the tick spacing req.Contract enforces for req.Fee, or zero if the tier isn't enabled.
func (r *FactoryReader) FeeAmountTickSpacing(ctx context.Context, opts *bind.CallOptions, req *FeeAmountTickSpacingRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: feeAmountTickSpacing: %w", err)
	}

	calldata, err := EncodeFeeAmountTickSpacing(req.Fee)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeAmountTickSpacing: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeAmountTickSpacing: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeFeeAmountTickSpacing(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: feeAmountTickSpacing: %w", err)
	}

	return out, nil
}

// GetPool returns the pool for (req.TokenA, req.TokenB, req.Fee), or the zero address if none exists yet.
func (r *FactoryReader) GetPool(ctx context.Context, opts *bind.CallOptions, req *GetPoolRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: getPool: %w", err)
	}

	calldata, err := EncodeGetPool(req.TokenA, req.TokenB, req.Fee)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: getPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: getPool: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeGetPool(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: getPool: %w", err)
	}

	return out, nil
}

// CallCreatePool runs createPool(tokenA, tokenB, fee) via eth_call as opts.From, returning the pool it would create or the revert.
func (r *FactoryReader) CallCreatePool(ctx context.Context, opts *bind.CallOptions, req *CreatePoolRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreatePool: %w", err)
	}

	calldata, err := EncodeCreatePool(req.TokenA, req.TokenB, req.Fee)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreatePool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreatePool: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeCreatePool(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: callCreatePool: %w", err)
	}

	return out, nil
}
