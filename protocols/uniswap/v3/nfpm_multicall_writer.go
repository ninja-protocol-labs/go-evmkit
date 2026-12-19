package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INFPMMulticallWriter = (*NFPMMulticallWriter)(nil)

// INFPMMulticallWriter is the write surface of INFPMMulticall.
type INFPMMulticallWriter interface {
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *NFPMMulticallRequest) (core.Transaction, error)
}

// NFPMMulticallWriter implements INFPMMulticallWriter over a Client.
type NFPMMulticallWriter struct {
	c rpc.Client
}

// NewNFPMMulticallWriter returns a NFPMMulticallWriter calling contracts via c.
func NewNFPMMulticallWriter(c rpc.Client) *NFPMMulticallWriter {
	return &NFPMMulticallWriter{
		c: c,
	}
}

// Multicall runs req.Data as one transaction on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
func (w *NFPMMulticallWriter) Multicall(ctx context.Context, opts *bind.TransactOptions, req *NFPMMulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: multicall: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: multicall: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeMulticall(req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: multicall: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: multicall: %w", mapNFPMRevertError(err))
	}

	return signed, nil
}
