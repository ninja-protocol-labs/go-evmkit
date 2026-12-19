package v2

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterWriter = (*RouterWriter)(nil)

// IRouterWriter is the write surface of IRouter.
type IRouterWriter interface {
	AddLiquidity(ctx context.Context, opts *bind.TransactOptions, req *AddLiquidityRequest) (core.Transaction, error)
	AddLiquidityETH(ctx context.Context, opts *bind.TransactOptions, req *AddLiquidityETHRequest) (core.Transaction, error)
	RemoveLiquidity(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityRequest) (core.Transaction, error)
	RemoveLiquidityETH(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHRequest) (core.Transaction, error)
	RemoveLiquidityWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityWithPermitRequest) (core.Transaction, error)
	RemoveLiquidityETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHWithPermitRequest) (core.Transaction, error)
	SwapExactTokensForTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForTokensRequest) (core.Transaction, error)
	SwapTokensForExactTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapTokensForExactTokensRequest) (core.Transaction, error)
	SwapExactETHForTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactETHForTokensRequest) (core.Transaction, error)
	SwapTokensForExactETH(ctx context.Context, opts *bind.TransactOptions, req *SwapTokensForExactETHRequest) (core.Transaction, error)
	SwapExactTokensForETH(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForETHRequest) (core.Transaction, error)
	SwapETHForExactTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapETHForExactTokensRequest) (core.Transaction, error)
	RemoveLiquidityETHSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHSupportingFeeOnTransferTokensRequest) (core.Transaction, error)
	RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokensRequest) (core.Transaction, error)
	SwapExactTokensForTokensSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForTokensSupportingFeeOnTransferTokensRequest) (core.Transaction, error)
	SwapExactETHForTokensSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactETHForTokensSupportingFeeOnTransferTokensRequest) (core.Transaction, error)
	SwapExactTokensForETHSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForETHSupportingFeeOnTransferTokensRequest) (core.Transaction, error)
}

// RouterWriter implements IRouterWriter over a Client.
type RouterWriter struct {
	c rpc.Client
}

// NewRouterWriter returns a RouterWriter calling contracts via c.
func NewRouterWriter(c rpc.Client) *RouterWriter {
	return &RouterWriter{
		c: c,
	}
}

// AddLiquidity adds liquidity to the TokenA/TokenB pair, creating it if needed, signed by opts.Signer.
func (w *RouterWriter) AddLiquidity(ctx context.Context, opts *bind.TransactOptions, req *AddLiquidityRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: addLiquidity: %w", err)
	}

	calldata, err := EncodeAddLiquidity(req.TokenA, req.TokenB, req.AmountADesired, req.AmountBDesired, req.AmountAMin, req.AmountBMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: addLiquidity: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: addLiquidity: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// AddLiquidityETH adds liquidity to the Token/WETH pair with req.AmountETHDesired attached as msg.value and unused ETH refunded, signed by opts.Signer.
func (w *RouterWriter) AddLiquidityETH(ctx context.Context, opts *bind.TransactOptions, req *AddLiquidityETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: addLiquidityETH: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: addLiquidityETH: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeAddLiquidityETH(req.Token, req.AmountTokenDesired, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: addLiquidityETH: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.AmountETHDesired
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: addLiquidityETH: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RemoveLiquidity burns req.Liquidity LP tokens of the TokenA/TokenB pair, which the router must be approved for, signed by opts.Signer.
func (w *RouterWriter) RemoveLiquidity(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidity: %w", err)
	}

	calldata, err := EncodeRemoveLiquidity(req.TokenA, req.TokenB, req.Liquidity, req.AmountAMin, req.AmountBMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidity: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: removeLiquidity: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RemoveLiquidityETH burns req.Liquidity LP tokens of the Token/WETH pair, paying the WETH side out as ETH, signed by opts.Signer.
func (w *RouterWriter) RemoveLiquidityETH(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETH: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETH(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: removeLiquidityETH: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RemoveLiquidityWithPermit is RemoveLiquidity with the LP approval given by req.Sig, an EIP-2612 permit signature, signed by opts.Signer.
func (w *RouterWriter) RemoveLiquidityWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityWithPermit: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityWithPermit(req.TokenA, req.TokenB, req.Liquidity, req.AmountAMin, req.AmountBMin, req.To, req.Deadline, req.ApproveMax, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: removeLiquidityWithPermit: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RemoveLiquidityETHWithPermit is RemoveLiquidityETH with the LP approval given by req.Sig, an EIP-2612 permit signature, signed by opts.Signer.
func (w *RouterWriter) RemoveLiquidityETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETHWithPermit: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETHWithPermit(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline, req.ApproveMax, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETHWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: removeLiquidityETHWithPermit: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapExactTokensForTokens swaps exactly req.AmountIn of Path[0] for at least req.AmountOutMin of the last token, signed by opts.Signer.
func (w *RouterWriter) SwapExactTokensForTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForTokens: %w", err)
	}

	calldata, err := EncodeSwapExactTokensForTokens(req.AmountIn, req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForTokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapExactTokensForTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapTokensForExactTokens swaps at most req.AmountInMax of Path[0] for exactly req.AmountOut of the last token, signed by opts.Signer.
func (w *RouterWriter) SwapTokensForExactTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapTokensForExactTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapTokensForExactTokens: %w", err)
	}

	calldata, err := EncodeSwapTokensForExactTokens(req.AmountOut, req.AmountInMax, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapTokensForExactTokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapTokensForExactTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapExactETHForTokens swaps exactly req.AmountIn of ETH, attached as msg.value, for at least req.AmountOutMin of the last token, signed by opts.Signer.
func (w *RouterWriter) SwapExactETHForTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactETHForTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactETHForTokens: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactETHForTokens: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSwapExactETHForTokens(req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactETHForTokens: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.AmountIn
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapExactETHForTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapTokensForExactETH swaps at most req.AmountInMax of Path[0] for exactly req.AmountOut of ETH, signed by opts.Signer.
func (w *RouterWriter) SwapTokensForExactETH(ctx context.Context, opts *bind.TransactOptions, req *SwapTokensForExactETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapTokensForExactETH: %w", err)
	}

	calldata, err := EncodeSwapTokensForExactETH(req.AmountOut, req.AmountInMax, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapTokensForExactETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapTokensForExactETH: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapExactTokensForETH swaps exactly req.AmountIn of Path[0] for at least req.AmountOutMin of ETH, signed by opts.Signer.
func (w *RouterWriter) SwapExactTokensForETH(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForETH: %w", err)
	}

	calldata, err := EncodeSwapExactTokensForETH(req.AmountIn, req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapExactTokensForETH: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapETHForExactTokens swaps at most req.AmountInMax of ETH, attached as msg.value, for exactly req.AmountOut of the last token and refunds unused ETH, signed by opts.Signer.
func (w *RouterWriter) SwapETHForExactTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapETHForExactTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapETHForExactTokens: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: swapETHForExactTokens: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSwapETHForExactTokens(req.AmountOut, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapETHForExactTokens: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.AmountInMax
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapETHForExactTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RemoveLiquidityETHSupportingFeeOnTransferTokens is RemoveLiquidityETH for tokens that take a fee on transfer, signed by opts.Signer.
func (w *RouterWriter) RemoveLiquidityETHSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHSupportingFeeOnTransferTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETHSupportingFeeOnTransferTokens: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETHSupportingFeeOnTransferTokens(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETHSupportingFeeOnTransferTokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: removeLiquidityETHSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens is RemoveLiquidityETHWithPermit for tokens that take a fee on transfer, signed by opts.Signer.
func (w *RouterWriter) RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *RemoveLiquidityETHWithPermitSupportingFeeOnTransferTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", err)
	}

	calldata, err := EncodeRemoveLiquidityETHWithPermitSupportingFeeOnTransferTokens(req.Token, req.Liquidity, req.AmountTokenMin, req.AmountETHMin, req.To, req.Deadline, req.ApproveMax, req.Sig)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: removeLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: removeLiquidityETHWithPermitSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapExactTokensForTokensSupportingFeeOnTransferTokens is SwapExactTokensForTokens for tokens that take a fee on transfer, signed by opts.Signer.
func (w *RouterWriter) SwapExactTokensForTokensSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForTokensSupportingFeeOnTransferTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForTokensSupportingFeeOnTransferTokens: %w", err)
	}

	calldata, err := EncodeSwapExactTokensForTokensSupportingFeeOnTransferTokens(req.AmountIn, req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForTokensSupportingFeeOnTransferTokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapExactTokensForTokensSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapExactETHForTokensSupportingFeeOnTransferTokens is SwapExactETHForTokens for tokens that take a fee on transfer, signed by opts.Signer.
func (w *RouterWriter) SwapExactETHForTokensSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactETHForTokensSupportingFeeOnTransferTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactETHForTokensSupportingFeeOnTransferTokens: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactETHForTokensSupportingFeeOnTransferTokens: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSwapExactETHForTokensSupportingFeeOnTransferTokens(req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactETHForTokensSupportingFeeOnTransferTokens: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.AmountIn
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapExactETHForTokensSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}

// SwapExactTokensForETHSupportingFeeOnTransferTokens is SwapExactTokensForETH for tokens that take a fee on transfer, signed by opts.Signer.
func (w *RouterWriter) SwapExactTokensForETHSupportingFeeOnTransferTokens(ctx context.Context, opts *bind.TransactOptions, req *SwapExactTokensForETHSupportingFeeOnTransferTokensRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForETHSupportingFeeOnTransferTokens: %w", err)
	}

	calldata, err := EncodeSwapExactTokensForETHSupportingFeeOnTransferTokens(req.AmountIn, req.AmountOutMin, req.Path, req.To, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swapExactTokensForETHSupportingFeeOnTransferTokens: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swapExactTokensForETHSupportingFeeOnTransferTokens: %w", mapRouterRevertError(err))
	}

	return signed, nil
}
