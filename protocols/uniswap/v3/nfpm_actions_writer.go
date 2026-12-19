package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMActionsWriter = (*NFPMActionsWriter)(nil)

// INFPMActionsWriter is the write surface of INFPMActions.
type INFPMActionsWriter interface {
	Mint(ctx context.Context, opts *bind.TransactOptions, req *NFPMMintRequest) (core.Transaction, error)
	IncreaseLiquidity(ctx context.Context, opts *bind.TransactOptions, req *IncreaseLiquidityRequest) (core.Transaction, error)
	DecreaseLiquidity(ctx context.Context, opts *bind.TransactOptions, req *DecreaseLiquidityRequest) (core.Transaction, error)
	Collect(ctx context.Context, opts *bind.TransactOptions, req *NFPMCollectRequest) (core.Transaction, error)
	Burn(ctx context.Context, opts *bind.TransactOptions, req *NFPMBurnRequest) (core.Transaction, error)
}

// NFPMActionsWriter implements INFPMActionsWriter over a Client.
type NFPMActionsWriter struct {
	c rpc.Client
}

// NewNFPMActionsWriter returns a NFPMActionsWriter calling contracts via c.
func NewNFPMActionsWriter(c rpc.Client) *NFPMActionsWriter {
	return &NFPMActionsWriter{
		c: c,
	}
}

// Mint mints a new position NFT for req.Params, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *NFPMActionsWriter) Mint(ctx context.Context, opts *bind.TransactOptions, req *NFPMMintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: mint: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: mint: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeNfpmMint(req.Params.Token0, req.Params.Token1, req.Params.Fee, req.Params.TickLower, req.Params.TickUpper, req.Params.Amount0Desired, req.Params.Amount1Desired, req.Params.Amount0Min, req.Params.Amount1Min, req.Params.Recipient, req.Params.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: mint: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: mint: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}

// IncreaseLiquidity adds liquidity to an existing position, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *NFPMActionsWriter) IncreaseLiquidity(ctx context.Context, opts *bind.TransactOptions, req *IncreaseLiquidityRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: increaseLiquidity: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: increaseLiquidity: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeIncreaseLiquidity(req.Params.TokenId, req.Params.Amount0Desired, req.Params.Amount1Desired, req.Params.Amount0Min, req.Params.Amount1Min, req.Params.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: increaseLiquidity: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: increaseLiquidity: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}

// DecreaseLiquidity removes liquidity from a position, crediting it as tokens owed, signed by opts.Signer.
func (w *NFPMActionsWriter) DecreaseLiquidity(ctx context.Context, opts *bind.TransactOptions, req *DecreaseLiquidityRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: decreaseLiquidity: %w", err)
	}

	calldata, err := EncodeDecreaseLiquidity(req.Params.TokenId, req.Params.Liquidity, req.Params.Amount0Min, req.Params.Amount1Min, req.Params.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: decreaseLiquidity: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: decreaseLiquidity: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}

// Collect collects tokens owed to a position, up to the requested maxima, signed by opts.Signer.
func (w *NFPMActionsWriter) Collect(ctx context.Context, opts *bind.TransactOptions, req *NFPMCollectRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: collect: %w", err)
	}

	calldata, err := EncodeNfpmCollect(req.Params.TokenId, req.Params.Recipient, req.Params.Amount0Max, req.Params.Amount1Max)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: collect: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: collect: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}

// Burn burns an empty, fully collected position NFT, signed by opts.Signer.
func (w *NFPMActionsWriter) Burn(ctx context.Context, opts *bind.TransactOptions, req *NFPMBurnRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: burn: %w", err)
	}

	calldata, err := EncodeNfpmBurn(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: burn: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: burn: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}
