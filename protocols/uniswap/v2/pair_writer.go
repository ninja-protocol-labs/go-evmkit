package v2

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPairWriter = (*PairWriter)(nil)

// IPairWriter is the write surface of IPair.
type IPairWriter interface {
	Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error)
	Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, error)
	Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error)
	Swap(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error)
	Skim(ctx context.Context, opts *bind.TransactOptions, req *SkimRequest) (core.Transaction, error)
	Sync(ctx context.Context, opts *bind.TransactOptions, req *SyncRequest) (core.Transaction, error)
}

// PairWriter implements IPairWriter over a Client.
type PairWriter struct {
	c rpc.Client
}

// NewPairWriter returns a PairWriter calling contracts via c.
func NewPairWriter(c rpc.Client) *PairWriter {
	return &PairWriter{
		c: c,
	}
}

// Initialize sends initialize(token0, token1) on req.Contract, signed by opts.Signer, which must be the pair's factory or it reverts with ErrForbidden.
func (w *PairWriter) Initialize(ctx context.Context, opts *bind.TransactOptions, req *InitializeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: initialize: %w", err)
	}

	calldata, err := EncodeInitialize(req.Token0, req.Token1)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: initialize: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: initialize: %w", mapPairRevertError(err))
	}

	return signed, nil
}

// Mint sends mint(to) on req.Contract, signed by opts.Signer, and both tokens must already be in the pair.
func (w *PairWriter) Mint(ctx context.Context, opts *bind.TransactOptions, req *MintRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: mint: %w", err)
	}

	calldata, err := EncodeMint(req.To)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: mint: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: mint: %w", mapPairRevertError(err))
	}

	return signed, nil
}

// Burn sends burn(to) on req.Contract, signed by opts.Signer, and the LP tokens must already be in the pair.
func (w *PairWriter) Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: burn: %w", err)
	}

	calldata, err := EncodeBurn(req.To)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: burn: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: burn: %w", mapPairRevertError(err))
	}

	return signed, nil
}

// Swap sends swap(amount0Out, amount1Out, to, data) on req.Contract, signed by opts.Signer, and a non-empty Data makes it a flash swap.
func (w *PairWriter) Swap(ctx context.Context, opts *bind.TransactOptions, req *SwapRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: swap: %w", err)
	}

	calldata, err := EncodeSwap(req.Amount0Out, req.Amount1Out, req.To, req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: swap: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: swap: %w", mapPairRevertError(err))
	}

	return signed, nil
}

// Skim sends skim(to) on req.Contract, signed by opts.Signer, sending any balance above the reserves to req.To.
func (w *PairWriter) Skim(ctx context.Context, opts *bind.TransactOptions, req *SkimRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: skim: %w", err)
	}

	calldata, err := EncodeSkim(req.To)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: skim: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: skim: %w", mapPairRevertError(err))
	}

	return signed, nil
}

// Sync sends sync() on req.Contract, signed by opts.Signer, forcing the reserves to match the pair's balances.
func (w *PairWriter) Sync(ctx context.Context, opts *bind.TransactOptions, req *SyncRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: sync: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeSync())
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: sync: %w", mapPairRevertError(err))
	}

	return signed, nil
}
