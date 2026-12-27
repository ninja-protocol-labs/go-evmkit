package v2

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterReader = (*RouterReader)(nil)

// IRouterReader is the read surface of IRouter.
type IRouterReader interface {
	Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error)
	WETH(ctx context.Context, opts *bind.CallOptions, req *WETHRequest) (*types.Address, error)
	Quote(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*big.Int, error)
	GetAmountOut(ctx context.Context, opts *bind.CallOptions, req *GetAmountOutRequest) (*big.Int, error)
	GetAmountIn(ctx context.Context, opts *bind.CallOptions, req *GetAmountInRequest) (*big.Int, error)
	GetAmountsOut(ctx context.Context, opts *bind.CallOptions, req *GetAmountsOutRequest) ([]*big.Int, error)
	GetAmountsIn(ctx context.Context, opts *bind.CallOptions, req *GetAmountsInRequest) ([]*big.Int, error)
	CallAddLiquidity(ctx context.Context, opts *bind.CallOptions, req *AddLiquidityRequest) (*AddLiquidityResult, error)
	CallAddLiquidityETH(ctx context.Context, opts *bind.CallOptions, req *AddLiquidityETHRequest) (*AddLiquidityETHResult, error)
	CallRemoveLiquidity(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityRequest) (*RemoveLiquidityResult, error)
	CallRemoveLiquidityETH(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHRequest) (*RemoveLiquidityETHResult, error)
	CallRemoveLiquidityWithPermit(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityWithPermitRequest) (*RemoveLiquidityResult, error)
	CallRemoveLiquidityETHWithPermit(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHWithPermitRequest) (*RemoveLiquidityETHResult, error)
	CallSwapExactTokensForTokens(ctx context.Context, opts *bind.CallOptions, req *SwapExactTokensForTokensRequest) ([]*big.Int, error)
	CallSwapTokensForExactTokens(ctx context.Context, opts *bind.CallOptions, req *SwapTokensForExactTokensRequest) ([]*big.Int, error)
	CallSwapExactETHForTokens(ctx context.Context, opts *bind.CallOptions, req *SwapExactETHForTokensRequest) ([]*big.Int, error)
	CallSwapTokensForExactETH(ctx context.Context, opts *bind.CallOptions, req *SwapTokensForExactETHRequest) ([]*big.Int, error)
	CallSwapExactTokensForETH(ctx context.Context, opts *bind.CallOptions, req *SwapExactTokensForETHRequest) ([]*big.Int, error)
	CallSwapETHForExactTokens(ctx context.Context, opts *bind.CallOptions, req *SwapETHForExactTokensRequest) ([]*big.Int, error)
	CallRemoveLiquidityETHSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHSupportingFeeOnTransferTokensRequest) (*big.Int, error)
	CallRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokensRequest) (*big.Int, error)
}

// RouterReader implements IRouterReader over a Client.
type RouterReader struct {
	c rpc.Client
}

// NewRouterReader returns a RouterReader calling contracts via c.
func NewRouterReader(c rpc.Client) *RouterReader {
	return &RouterReader{
		c: c,
	}
}

// Factory returns req.Contract's UniswapV2Factory.
func (r *RouterReader) Factory(ctx context.Context, opts *bind.CallOptions, req *FactoryRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: factory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRouterFactory())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: factory: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRouterFactory(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: factory: %w", err)
	}

	return out, nil
}

// WETH returns req.Contract's wrapped native token.
func (r *RouterReader) WETH(ctx context.Context, opts *bind.CallOptions, req *WETHRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: weth: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWETH())
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: weth: %w", mapRouterRevertError(err))
	}

	out, err := DecodeWETH(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: weth: %w", err)
	}

	return out, nil
}

// Quote returns the amount of the other asset equivalent to req.AmountA at the given reserves, with no fee applied.
func (r *RouterReader) Quote(ctx context.Context, opts *bind.CallOptions, req *QuoteRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: quote: %w", err)
	}

	calldata, err := EncodeQuote(req.AmountA, req.ReserveA, req.ReserveB)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: quote: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: quote: %w", mapRouterRevertError(err))
	}

	out, err := DecodeQuote(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: quote: %w", err)
	}

	return out, nil
}

// GetAmountOut returns the output of a single swap of req.AmountIn at the given reserves, after the 0.3% fee.
func (r *RouterReader) GetAmountOut(ctx context.Context, opts *bind.CallOptions, req *GetAmountOutRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountOut: %w", err)
	}

	calldata, err := EncodeGetAmountOut(req.AmountIn, req.ReserveIn, req.ReserveOut)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountOut: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountOut: %w", mapRouterRevertError(err))
	}

	out, err := DecodeGetAmountOut(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountOut: %w", err)
	}

	return out, nil
}

// GetAmountIn returns the input a single swap needs to produce req.AmountOut at the given reserves.
func (r *RouterReader) GetAmountIn(ctx context.Context, opts *bind.CallOptions, req *GetAmountInRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountIn: %w", err)
	}

	calldata, err := EncodeGetAmountIn(req.AmountOut, req.ReserveIn, req.ReserveOut)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountIn: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountIn: %w", mapRouterRevertError(err))
	}

	out, err := DecodeGetAmountIn(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountIn: %w", err)
	}

	return out, nil
}

// GetAmountsOut returns per-hop amounts for swapping req.AmountIn along req.Path, the last being the final output, or rpc.ErrInvalidResponse unless there is one amount per token starting at AmountIn.
func (r *RouterReader) GetAmountsOut(ctx context.Context, opts *bind.CallOptions, req *GetAmountsOutRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsOut: %w", err)
	}

	calldata, err := EncodeGetAmountsOut(req.AmountIn, req.Path)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsOut: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsOut: %w", mapRouterRevertError(err))
	}

	out, err := DecodeGetAmountsOut(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsOut: %w", err)
	}

	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: getAmountsOut: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	if !ops.BigEq(out[0], req.AmountIn) {
		return nil, fmt.Errorf("uniswapv2: getAmountsOut: %w: amounts[0] %s is not amountIn %s", rpc.ErrInvalidResponse, out[0], req.AmountIn)
	}

	return out, nil
}

// GetAmountsIn returns per-hop amounts needed to produce req.AmountOut at the end of req.Path, the first being the required input, or rpc.ErrInvalidResponse unless there is one amount per token ending at AmountOut.
func (r *RouterReader) GetAmountsIn(ctx context.Context, opts *bind.CallOptions, req *GetAmountsInRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsIn: %w", err)
	}

	calldata, err := EncodeGetAmountsIn(req.AmountOut, req.Path)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsIn: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsIn: %w", mapRouterRevertError(err))
	}

	out, err := DecodeGetAmountsIn(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: getAmountsIn: %w", err)
	}

	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: getAmountsIn: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	if !ops.BigEq(out[len(out)-1], req.AmountOut) {
		return nil, fmt.Errorf("uniswapv2: getAmountsIn: %w: amounts[%d] %s is not amountOut %s", rpc.ErrInvalidResponse, len(out)-1, out[len(out)-1], req.AmountOut)
	}

	return out, nil
}

// CallAddLiquidity runs addLiquidity via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallAddLiquidity(ctx context.Context, opts *bind.CallOptions, req *AddLiquidityRequest) (*AddLiquidityResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidity: %w", err)
	}

	calldata, err := EncodeAddLiquidity(req.TokenA, req.TokenB, req.AmountADesired, req.AmountBDesired, req.AmountAMin, req.AmountBMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidity: %w", mapRouterRevertError(err))
	}

	out, err := DecodeAddLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidity: %w", err)
	}

	return out, nil
}

// CallAddLiquidityETH runs addLiquidityETH via eth_call as opts.From with req.AmountETHDesired as msg.value, returning its result or the revert.
func (r *RouterReader) CallAddLiquidityETH(ctx context.Context, opts *bind.CallOptions, req *AddLiquidityETHRequest) (*AddLiquidityETHResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidityETH: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidityETH: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeAddLiquidityETH(req.Token, req.AmountTokenDesired, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidityETH: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.AmountETHDesired

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidityETH: %w", mapRouterRevertError(err))
	}

	out, err := DecodeAddLiquidityETH(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callAddLiquidityETH: %w", err)
	}

	return out, nil
}

// CallRemoveLiquidity runs removeLiquidity via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallRemoveLiquidity(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityRequest) (*RemoveLiquidityResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidity: %w", err)
	}

	calldata, err := EncodeRemoveLiquidity(req.TokenA, req.TokenB, req.Liquidity, req.AmountAMin, req.AmountBMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidity: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRemoveLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidity: %w", err)
	}

	return out, nil
}

// CallRemoveLiquidityETH runs removeLiquidityETH via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallRemoveLiquidityETH(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHRequest) (*RemoveLiquidityETHResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETH: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETH(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETH: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRemoveLiquidityETH(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETH: %w", err)
	}

	return out, nil
}

// CallRemoveLiquidityWithPermit runs removeLiquidityWithPermit via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallRemoveLiquidityWithPermit(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityWithPermitRequest) (*RemoveLiquidityResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityWithPermit: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityWithPermit(req.TokenA, req.TokenB, req.Liquidity, req.AmountAMin, req.AmountBMin, req.To, req.Deadline, req.ApproveMax, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityWithPermit: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRemoveLiquidityWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityWithPermit: %w", err)
	}

	return out, nil
}

// CallRemoveLiquidityETHWithPermit runs removeLiquidityETHWithPermit via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallRemoveLiquidityETHWithPermit(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHWithPermitRequest) (*RemoveLiquidityETHResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermit: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETHWithPermit(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline, req.ApproveMax, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermit: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRemoveLiquidityETHWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermit: %w", err)
	}

	return out, nil
}

// CallSwapExactTokensForTokens runs swapExactTokensForTokens via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallSwapExactTokensForTokens(ctx context.Context, opts *bind.CallOptions, req *SwapExactTokensForTokensRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForTokens: %w", err)
	}

	calldata, err := EncodeSwapExactTokensForTokens(req.AmountIn, req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForTokens: %w", mapRouterRevertError(err))
	}

	out, err := DecodeSwapExactTokensForTokens(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForTokens: %w", err)
	}
	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForTokens: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	return out, nil
}

// CallSwapTokensForExactTokens runs swapTokensForExactTokens via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallSwapTokensForExactTokens(ctx context.Context, opts *bind.CallOptions, req *SwapTokensForExactTokensRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactTokens: %w", err)
	}

	calldata, err := EncodeSwapTokensForExactTokens(req.AmountOut, req.AmountInMax, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactTokens: %w", mapRouterRevertError(err))
	}

	out, err := DecodeSwapTokensForExactTokens(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactTokens: %w", err)
	}
	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactTokens: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	return out, nil
}

// CallSwapExactETHForTokens runs swapExactETHForTokens via eth_call as opts.From with req.AmountIn as msg.value, returning its result or the revert.
func (r *RouterReader) CallSwapExactETHForTokens(ctx context.Context, opts *bind.CallOptions, req *SwapExactETHForTokensRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactETHForTokens: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactETHForTokens: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSwapExactETHForTokens(req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactETHForTokens: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.AmountIn

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactETHForTokens: %w", mapRouterRevertError(err))
	}

	out, err := DecodeSwapExactETHForTokens(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactETHForTokens: %w", err)
	}
	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: callSwapExactETHForTokens: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	return out, nil
}

// CallSwapTokensForExactETH runs swapTokensForExactETH via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallSwapTokensForExactETH(ctx context.Context, opts *bind.CallOptions, req *SwapTokensForExactETHRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactETH: %w", err)
	}

	calldata, err := EncodeSwapTokensForExactETH(req.AmountOut, req.AmountInMax, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactETH: %w", mapRouterRevertError(err))
	}

	out, err := DecodeSwapTokensForExactETH(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactETH: %w", err)
	}
	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: callSwapTokensForExactETH: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	return out, nil
}

// CallSwapExactTokensForETH runs swapExactTokensForETH via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallSwapExactTokensForETH(ctx context.Context, opts *bind.CallOptions, req *SwapExactTokensForETHRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForETH: %w", err)
	}

	calldata, err := EncodeSwapExactTokensForETH(req.AmountIn, req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForETH: %w", mapRouterRevertError(err))
	}

	out, err := DecodeSwapExactTokensForETH(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForETH: %w", err)
	}
	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: callSwapExactTokensForETH: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	return out, nil
}

// CallSwapETHForExactTokens runs swapETHForExactTokens via eth_call as opts.From with req.AmountInMax as msg.value, returning its result or the revert.
func (r *RouterReader) CallSwapETHForExactTokens(ctx context.Context, opts *bind.CallOptions, req *SwapETHForExactTokensRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapETHForExactTokens: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapETHForExactTokens: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSwapETHForExactTokens(req.AmountOut, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapETHForExactTokens: %w", err)
	}

	callOpts := bind.NewCallOptions()
	if opts != nil {
		*callOpts = *opts
	}
	callOpts.Value = req.AmountInMax

	data, err := bind.Call(ctx, r.c, callOpts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapETHForExactTokens: %w", mapRouterRevertError(err))
	}

	out, err := DecodeSwapETHForExactTokens(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callSwapETHForExactTokens: %w", err)
	}
	if len(out) != len(req.Path) {
		return nil, fmt.Errorf("uniswapv2: callSwapETHForExactTokens: %w: %d amounts for %d tokens", rpc.ErrInvalidResponse, len(out), len(req.Path))
	}

	return out, nil
}

// CallRemoveLiquidityETHSupportingFeeOnTransferTokens runs removeLiquidityETHSupportingFeeOnTransferTokens via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallRemoveLiquidityETHSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHSupportingFeeOnTransferTokensRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHSupportingFeeOnTransferTokens: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETHSupportingFeeOnTransferTokens(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHSupportingFeeOnTransferTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRemoveLiquidityETHSupportingFeeOnTransferTokens(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHSupportingFeeOnTransferTokens: %w", err)
	}

	return out, nil
}

// CallRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens runs removeLiquidityETHWithPermitSupportingFeeOnTransferTokens via eth_call as opts.From, returning its result or the revert.
func (r *RouterReader) CallRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.CallOptions, req *RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokensRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline, req.ApproveMax, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	out, err := DecodeRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: callRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", err)
	}

	return out, nil
}
