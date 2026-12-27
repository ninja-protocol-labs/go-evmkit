package ccip

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterWriter = (*RouterWriter)(nil)

// IRouterWriter sends CCIP messages through a Router.
type IRouterWriter interface {
	CCIPSend(ctx context.Context, opts *bind.TransactOptions, req *CCIPSendRequest) (core.Transaction, error)
}

// RouterWriter signs and sends Router transactions over a Client.
type RouterWriter struct {
	c rpc.Client
}

func NewRouterWriter(c rpc.Client) *RouterWriter {
	return &RouterWriter{
		c: c,
	}
}

// CCIPSend sends ccipSend with req.Fee as value for a native fee (opts.Value must be nil); token amounts and a token fee need Router allowances first.
func (w *RouterWriter) CCIPSend(ctx context.Context, opts *bind.TransactOptions, req *CCIPSendRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: ccipSend: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("ccip: ccipSend: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("ccip: ccipSend: %w: value must be nil, the call sends req.Fee", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeCCIPSend(req.DestChainSelector, req.Message)
	if err != nil {
		return nil, fmt.Errorf("ccip: ccipSend: %w", err)
	}

	o := *opts
	o.Value = req.Fee
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ccip: ccipSend: %w", MapRevertError(err))
	}

	return signed, nil
}
