package v2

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
	FeeTo(ctx context.Context, opts *bind.CallOptions, req *FeeToRequest) (*types.Address, error)
	FeeToSetter(ctx context.Context, opts *bind.CallOptions, req *FeeToSetterRequest) (*types.Address, error)
	GetPair(ctx context.Context, opts *bind.CallOptions, req *GetPairRequest) (*types.Address, error)
	AllPairs(ctx context.Context, opts *bind.CallOptions, req *AllPairsRequest) (*types.Address, error)
	AllPairsLength(ctx context.Context, opts *bind.CallOptions, req *AllPairsLengthRequest) (*big.Int, error)
	CallCreatePair(ctx context.Context, opts *bind.CallOptions, req *CreatePairRequest) (*types.Address, error)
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

// FeeTo returns req.Contract's protocol fee recipient (zero when the fee switch is off).
func (r *FactoryReader) FeeTo(ctx context.Context, opts *bind.CallOptions, req *FeeToRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: feeTo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFeeTo())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: feeTo: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeFeeTo(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: feeTo: %w", err)
	}

	return out, nil
}

// FeeToSetter returns req.Contract's governance address, the only account allowed to call SetFeeTo/SetFeeToSetter.
func (r *FactoryReader) FeeToSetter(ctx context.Context, opts *bind.CallOptions, req *FeeToSetterRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: feeToSetter: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFeeToSetter())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: feeToSetter: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeFeeToSetter(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: feeToSetter: %w", err)
	}

	return out, nil
}

// GetPair returns the pair for (req.TokenA, req.TokenB), or the zero address if none exists yet.
func (r *FactoryReader) GetPair(ctx context.Context, opts *bind.CallOptions, req *GetPairRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: getPair: %w", err)
	}

	calldata, err := EncodeGetPair(req.TokenA, req.TokenB)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getPair: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getPair: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeGetPair(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getPair: %w", err)
	}

	return out, nil
}

// AllPairs returns the pair at req.Index in req.Contract's allPairs array.
func (r *FactoryReader) AllPairs(ctx context.Context, opts *bind.CallOptions, req *AllPairsRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairs: %w", err)
	}

	calldata, err := EncodeAllPairs(req.Index)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairs: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeAllPairs(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairs: %w", err)
	}

	return out, nil
}

// AllPairsLength returns how many pairs req.Contract has created.
func (r *FactoryReader) AllPairsLength(ctx context.Context, opts *bind.CallOptions, req *AllPairsLengthRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairsLength: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAllPairsLength())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairsLength: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeAllPairsLength(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: allPairsLength: %w", err)
	}

	return out, nil
}

// CallCreatePair runs createPair(tokenA, tokenB) via eth_call as opts.From, returning the pair it would create or the revert.
func (r *FactoryReader) CallCreatePair(ctx context.Context, opts *bind.CallOptions, req *CreatePairRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callCreatePair: %w", err)
	}

	calldata, err := EncodeCreatePair(req.TokenA, req.TokenB)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callCreatePair: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callCreatePair: %w", mapFactoryRevertError(err))
	}

	out, err := DecodeCreatePair(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callCreatePair: %w", err)
	}

	return out, nil
}
