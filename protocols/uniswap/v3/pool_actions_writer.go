package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolActionsWriter = (*PoolActionsWriter)(nil)

// IPoolActionsWriter is the write surface of IPoolActions.
type IPoolActionsWriter interface {
	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *PoolMintRequest) (core.Transaction, error)
	Collect(ctx context.Context, opts *bind.TransactOptions, req *PoolCollectRequest) (core.Transaction, error)
	Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error)
	Swap(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error)
	Flash(ctx context.Context, opts *bind.TransactOptions, req *FlashRequest) (core.Transaction, error)
	IncreaseObservationCardinalityNext(ctx context.Context, opts *bind.TransactOptions, req *IncreaseObservationCardinalityNextRequest) (core.Transaction, error)
}

// PoolActionsWriter implements IPoolActionsWriter over a Client.
type PoolActionsWriter struct {
	c rpc.Client
}

// NewPoolActionsWriter returns a PoolActionsWriter calling contracts via c.
func NewPoolActionsWriter(c rpc.Client) *PoolActionsWriter {
	return &PoolActionsWriter{
		c: c,
	}
}

// Initialize sets req.Contract's starting price once, callable by anyone, signed by opts.Signer.
func (w *PoolActionsWriter) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: initialize: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: initialize: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// Mint adds req.Amount liquidity for req.Recipient, signed by opts.Signer, and the sender must pay through uniswapV3MintCallback.
func (w *PoolActionsWriter) Mint(ctx context.Context, opts *bind.TransactOptions, req *PoolMintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: mint: %w", err)
	}

	calldata, err := EncodeMint(req.Recipient, req.TickLower, req.TickUpper, req.Amount, req.CallbackData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: mint: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// Collect collects tokens owed to the sender's position, up to the requested amounts, signed by opts.Signer.
func (w *PoolActionsWriter) Collect(ctx context.Context, opts *bind.TransactOptions, req *PoolCollectRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: collect: %w", err)
	}

	calldata, err := EncodeCollect(req.Recipient, req.TickLower, req.TickUpper, req.Amount0Requested, req.Amount1Requested)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: collect: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: collect: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// Burn removes req.Amount liquidity from the sender's position, crediting it as tokens owed, signed by opts.Signer.
func (w *PoolActionsWriter) Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: burn: %w", err)
	}

	calldata, err := EncodeBurn(req.TickLower, req.TickUpper, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: burn: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: burn: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// Swap swaps on req.Contract, signed by opts.Signer, and the sender must pay through uniswapV3SwapCallback.
func (w *PoolActionsWriter) Swap(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: swap: %w", err)
	}

	calldata, err := EncodeSwap(req.Recipient, req.ZeroForOne, req.AmountSpecified, req.SqrtPriceLimitX96, req.CallbackData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: swap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: swap: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// Flash lends tokens to req.Recipient, signed by opts.Signer, and the sender must repay plus fee through uniswapV3FlashCallback.
func (w *PoolActionsWriter) Flash(ctx context.Context, opts *bind.TransactOptions, req *FlashRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: flash: %w", err)
	}

	calldata, err := EncodeFlash(req.Recipient, req.Amount0, req.Amount1, req.CallbackData)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: flash: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: flash: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// IncreaseObservationCardinalityNext grows req.Contract's oracle buffer to at least req.ObservationCardinalityNext, signed by opts.Signer.
func (w *PoolActionsWriter) IncreaseObservationCardinalityNext(ctx context.Context, opts *bind.TransactOptions, req *IncreaseObservationCardinalityNextRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: increaseObservationCardinalityNext: %w", err)
	}

	calldata, err := EncodeIncreaseObservationCardinalityNext(req.ObservationCardinalityNext)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: increaseObservationCardinalityNext: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: increaseObservationCardinalityNext: %w", mapPoolRevertError(err))
	}

	return signed, nil
}
