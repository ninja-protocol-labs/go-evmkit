package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMActionsReader = (*NFPMActionsReader)(nil)

// INFPMActionsReader is the read surface of INFPMActions.
type INFPMActionsReader interface {
	Positions(ctx context.Context, opts *bind.CallOptions, req *NFPMPositionsRequest) (*Position, error)
	CallMint(ctx context.Context, opts *bind.CallOptions, req *NFPMMintRequest) (*big.Int, *big.Int, *big.Int, *big.Int, error)
	CallIncreaseLiquidity(ctx context.Context, opts *bind.CallOptions, req *IncreaseLiquidityRequest) (*big.Int, *big.Int, *big.Int, error)
	CallDecreaseLiquidity(ctx context.Context, opts *bind.CallOptions, req *DecreaseLiquidityRequest) (*big.Int, *big.Int, error)
	CallCollect(ctx context.Context, opts *bind.CallOptions, req *NFPMCollectRequest) (*big.Int, *big.Int, error)
}

// NFPMActionsReader implements INFPMActionsReader over a Client.
type NFPMActionsReader struct {
	c rpc.Client
}

// NewNFPMActionsReader returns a NFPMActionsReader calling contracts via c.
func NewNFPMActionsReader(c rpc.Client) *NFPMActionsReader {
	return &NFPMActionsReader{
		c: c,
	}
}

// Positions returns the position behind token req.TokenID.
func (r *NFPMActionsReader) Positions(ctx context.Context, opts *bind.CallOptions, req *NFPMPositionsRequest) (*Position, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", err)
	}

	calldata, err := EncodeNfpmPositions(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", mapNFPMRevertError(err))
	}

	out, err := DecodeNfpmPositions(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: positions: %w", err)
	}

	return out, nil
}

// CallMint runs mint via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *NFPMActionsReader) CallMint(ctx context.Context, opts *bind.CallOptions, req *NFPMMintRequest) (*big.Int, *big.Int, *big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("uniswapv3: callMint: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, nil, nil, nil, fmt.Errorf("uniswapv3: callMint: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeNfpmMint(req.Params.Token0, req.Params.Token1, req.Params.Fee, req.Params.TickLower, req.Params.TickUpper, req.Params.Amount0Desired, req.Params.Amount1Desired, req.Params.Amount0Min, req.Params.Amount1Min, req.Params.Recipient, req.Params.Deadline)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("uniswapv3: callMint: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("uniswapv3: callMint: %w", mapNFPMRevertError(err))
	}

	tokenID, liquidity, amount0, amount1, err := DecodeNfpmMint(data)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("uniswapv3: callMint: %w", err)
	}

	return tokenID, liquidity, amount0, amount1, nil
}

// CallIncreaseLiquidity runs increaseLiquidity via eth_call as opts.From with req.NativeAmount as msg.value, returning its result or the revert.
func (r *NFPMActionsReader) CallIncreaseLiquidity(ctx context.Context, opts *bind.CallOptions, req *IncreaseLiquidityRequest) (*big.Int, *big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, nil, fmt.Errorf("uniswapv3: callIncreaseLiquidity: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, nil, nil, fmt.Errorf("uniswapv3: callIncreaseLiquidity: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeIncreaseLiquidity(req.Params.TokenId, req.Params.Amount0Desired, req.Params.Amount1Desired, req.Params.Amount0Min, req.Params.Amount1Min, req.Params.Deadline)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("uniswapv3: callIncreaseLiquidity: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.NativeAmount

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("uniswapv3: callIncreaseLiquidity: %w", mapNFPMRevertError(err))
	}

	liquidity, amount0, amount1, err := DecodeIncreaseLiquidity(data)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("uniswapv3: callIncreaseLiquidity: %w", err)
	}

	return liquidity, amount0, amount1, nil
}

// CallDecreaseLiquidity runs decreaseLiquidity via eth_call as opts.From, returning its result or the revert.
func (r *NFPMActionsReader) CallDecreaseLiquidity(ctx context.Context, opts *bind.CallOptions, req *DecreaseLiquidityRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callDecreaseLiquidity: %w", err)
	}

	calldata, err := EncodeDecreaseLiquidity(req.Params.TokenId, req.Params.Liquidity, req.Params.Amount0Min, req.Params.Amount1Min, req.Params.Deadline)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callDecreaseLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callDecreaseLiquidity: %w", mapNFPMRevertError(err))
	}

	amount0, amount1, err := DecodeDecreaseLiquidity(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callDecreaseLiquidity: %w", err)
	}

	return amount0, amount1, nil
}

// CallCollect runs collect via eth_call as opts.From, returning its result or the revert.
func (r *NFPMActionsReader) CallCollect(ctx context.Context, opts *bind.CallOptions, req *NFPMCollectRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", err)
	}

	calldata, err := EncodeNfpmCollect(req.Params.TokenId, req.Params.Recipient, req.Params.Amount0Max, req.Params.Amount1Max)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", mapNFPMRevertError(err))
	}

	amount0, amount1, err := DecodeNfpmCollect(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollect: %w", err)
	}

	return amount0, amount1, nil
}
