package v2

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPairReader = (*PairReader)(nil)

// IPairReader is the read surface of IPair.
type IPairReader interface {
	MinimumLiquidity(ctx context.Context, opts *bind.CallOptions, req *MinimumLiquidityRequest) (*big.Int, error)
	Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error)
	Token0(ctx context.Context, opts *bind.CallOptions, req *Token0Request) (*types.Address, error)
	Token1(ctx context.Context, opts *bind.CallOptions, req *Token1Request) (*types.Address, error)
	GetReserves(ctx context.Context, opts *bind.CallOptions, req *GetReservesRequest) (*Reserves, error)
	Price0CumulativeLast(ctx context.Context, opts *bind.CallOptions, req *Price0CumulativeLastRequest) (*big.Int, error)
	Price1CumulativeLast(ctx context.Context, opts *bind.CallOptions, req *Price1CumulativeLastRequest) (*big.Int, error)
	KLast(ctx context.Context, opts *bind.CallOptions, req *KLastRequest) (*big.Int, error)
	PermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PermitTypehashRequest) ([]byte, error)
	CallMint(ctx context.Context, opts *bind.CallOptions, req *MintRequest) (*big.Int, error)
	CallBurn(ctx context.Context, opts *bind.CallOptions, req *BurnRequest) (*big.Int, *big.Int, error)
}

// PairReader implements IPairReader over a Client.
type PairReader struct {
	c rpc.Client
}

// NewPairReader returns a PairReader calling contracts via c.
func NewPairReader(c rpc.Client) *PairReader {
	return &PairReader{
		c: c,
	}
}

// MinimumLiquidity returns req.Contract's minimum liquidity burned to the zero address on first mint.
func (r *PairReader) MinimumLiquidity(ctx context.Context, opts *bind.CallOptions, req *MinimumLiquidityRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: minimumLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinimumLiquidity())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: minimumLiquidity: %w", mapPairRevertError(err))
	}

	out, err := DecodeMinimumLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: minimumLiquidity: %w", err)
	}

	return out, nil
}

// Factory returns the UniswapV2Factory that deployed req.Contract.
func (r *PairReader) Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: factory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFactory())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: factory: %w", mapPairRevertError(err))
	}

	out, err := DecodeFactory(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: factory: %w", err)
	}

	return out, nil
}

// Token0 returns req.Contract's token0 (the lower-valued of its two tokens).
func (r *PairReader) Token0(ctx context.Context, opts *bind.CallOptions, req *Token0Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: token0: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken0())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: token0: %w", mapPairRevertError(err))
	}

	out, err := DecodeToken0(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: token0: %w", err)
	}

	return out, nil
}

// Token1 returns req.Contract's token1 (the higher-valued of its two tokens).
func (r *PairReader) Token1(ctx context.Context, opts *bind.CallOptions, req *Token1Request) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: token1: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken1())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: token1: %w", mapPairRevertError(err))
	}

	out, err := DecodeToken1(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: token1: %w", err)
	}

	return out, nil
}

// GetReserves returns req.Contract's current (reserve0, reserve1, blockTimestampLast).
func (r *PairReader) GetReserves(ctx context.Context, opts *bind.CallOptions, req *GetReservesRequest) (*Reserves, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: getReserves: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetReserves())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getReserves: %w", mapPairRevertError(err))
	}

	out, err := DecodeGetReserves(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getReserves: %w", err)
	}

	return out, nil
}

// Price0CumulativeLast returns req.Contract's cumulative price of token0, as of the last update.
func (r *PairReader) Price0CumulativeLast(ctx context.Context, opts *bind.CallOptions, req *Price0CumulativeLastRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: price0CumulativeLast: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePrice0CumulativeLast())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: price0CumulativeLast: %w", mapPairRevertError(err))
	}

	out, err := DecodePrice0CumulativeLast(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: price0CumulativeLast: %w", err)
	}

	return out, nil
}

// Price1CumulativeLast returns req.Contract's cumulative price of token1, as of the last update.
func (r *PairReader) Price1CumulativeLast(ctx context.Context, opts *bind.CallOptions, req *Price1CumulativeLastRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: price1CumulativeLast: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePrice1CumulativeLast())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: price1CumulativeLast: %w", mapPairRevertError(err))
	}

	out, err := DecodePrice1CumulativeLast(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: price1CumulativeLast: %w", err)
	}

	return out, nil
}

// KLast returns req.Contract's reserve0*reserve1 as of the most recent liquidity event.
func (r *PairReader) KLast(ctx context.Context, opts *bind.CallOptions, req *KLastRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: kLast: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeKLast())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: kLast: %w", mapPairRevertError(err))
	}

	out, err := DecodeKLast(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: kLast: %w", err)
	}

	return out, nil
}

// PermitTypehash returns req.Contract's Permit EIP-712 typehash.
func (r *PairReader) PermitTypehash(ctx context.Context, opts *bind.CallOptions, req *PermitTypehashRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: permitTypehash: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePermitTypehash())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: permitTypehash: %w", mapPairRevertError(err))
	}

	out, err := DecodePermitTypehash(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: permitTypehash: %w", err)
	}

	return out, nil
}

// CallMint runs mint(to) via eth_call as opts.From, returning the liquidity it would mint or the revert.
func (r *PairReader) CallMint(ctx context.Context, opts *bind.CallOptions, req *MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callMint: %w", err)
	}

	calldata, err := EncodeMint(req.To)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callMint: %w", mapPairRevertError(err))
	}

	liquidity, err := DecodeMint(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callMint: %w", err)
	}

	return liquidity, nil
}

// CallBurn runs burn(to) via eth_call as opts.From, returning the (amount0, amount1) it would withdraw or the revert.
func (r *PairReader) CallBurn(ctx context.Context, opts *bind.CallOptions, req *BurnRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv2: callBurn: %w", err)
	}

	calldata, err := EncodeBurn(req.To)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv2: callBurn: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv2: callBurn: %w", mapPairRevertError(err))
	}

	amount0, amount1, err := DecodeBurn(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv2: callBurn: %w", err)
	}

	return amount0, amount1, nil
}
