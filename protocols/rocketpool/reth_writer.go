package rocketpool

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRETHWriter = (*RETHWriter)(nil)

// IRETHWriter is the rETH-specific write surface of IRETH.
type IRETHWriter interface {
	Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error)
}

// RETHWriter implements IRETHWriter over a Client.
type RETHWriter struct {
	c rpc.Client
}

// NewRETHWriter returns a RETHWriter calling contracts via c.
func NewRETHWriter(c rpc.Client) *RETHWriter {
	return &RETHWriter{
		c: c,
	}
}

// Burn burns req.RethAmount of opts.Signer's rETH for its ETH value, reverting with ErrInsufficientCollateral when GetTotalCollateral cannot cover it.
func (w *RETHWriter) Burn(ctx context.Context, opts *bind.TransactOptions, req *BurnRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: burn: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("rocketpool: burn: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBurn(req.RethAmount)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: burn: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("rocketpool: burn: %w", MapRevertError(err))
	}

	return signed, nil
}
