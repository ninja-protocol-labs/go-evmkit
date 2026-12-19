package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerPoolInitializerWriter = (*PositionManagerPoolInitializerWriter)(nil)

// IPositionManagerPoolInitializerWriter is the write surface of IPositionManagerPoolInitializer.
type IPositionManagerPoolInitializerWriter interface {
	InitializePool(ctx context.Context, opts *bind.TransactOptions, req *InitializePoolRequest) (core.Transaction, error)
}

// PositionManagerPoolInitializerWriter implements IPositionManagerPoolInitializerWriter over a Client.
type PositionManagerPoolInitializerWriter struct {
	c rpc.Client
}

// NewPositionManagerPoolInitializerWriter returns a PositionManagerPoolInitializerWriter calling contracts via c.
func NewPositionManagerPoolInitializerWriter(c rpc.Client) *PositionManagerPoolInitializerWriter {
	return &PositionManagerPoolInitializerWriter{
		c: c,
	}
}

// InitializePool sends initializePool(key, sqrtPriceX96) on req.Contract, signed by opts.Signer.
func (w *PositionManagerPoolInitializerWriter) InitializePool(ctx context.Context, opts *bind.TransactOptions, req *InitializePoolRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: initializePool: %w", err)
	}

	calldata, err := EncodeInitializePool(req.Key, req.SqrtPriceX96)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: initializePool: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: initializePool: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}
