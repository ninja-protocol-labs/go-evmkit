package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerMulticallWriter = (*PositionManagerMulticallWriter)(nil)

// IPositionManagerMulticallWriter is the write surface of IPositionManagerMulticall.
type IPositionManagerMulticallWriter interface {
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, error)
}

// PositionManagerMulticallWriter implements IPositionManagerMulticallWriter over a Client.
type PositionManagerMulticallWriter struct {
	c rpc.Client
}

// NewPositionManagerMulticallWriter returns a PositionManagerMulticallWriter calling contracts via c.
func NewPositionManagerMulticallWriter(c rpc.Client) *PositionManagerMulticallWriter {
	return &PositionManagerMulticallWriter{
		c: c,
	}
}

// Multicall sends multicall(data) on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *PositionManagerMulticallWriter) Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: multicall: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: multicall: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeMulticall(req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: multicall: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: multicall: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}
