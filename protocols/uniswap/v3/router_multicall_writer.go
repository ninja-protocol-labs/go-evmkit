package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterMulticallWriter = (*RouterMulticallWriter)(nil)

// IRouterMulticallWriter is the write surface of IRouterMulticall.
type IRouterMulticallWriter interface {
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *RouterMulticallRequest) (core.Transaction, error)
}

// RouterMulticallWriter implements IRouterMulticallWriter over a Client.
type RouterMulticallWriter struct {
	c rpc.Client
}

// NewRouterMulticallWriter returns a RouterMulticallWriter calling contracts via c.
func NewRouterMulticallWriter(c rpc.Client) *RouterMulticallWriter {
	return &RouterMulticallWriter{
		c: c,
	}
}

// Multicall runs req.Data as one transaction on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value.
// A non-nil req.Deadline uses the multicall(deadline, data) overload.
func (w *RouterMulticallWriter) Multicall(ctx context.Context, opts *bind.TransactOptions, req *RouterMulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: multicall: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv3: multicall: %w: value must be nil", bind.ErrInvalidOptions)
	}

	var calldata []byte
	var err error
	if req.Deadline != nil {
		calldata, err = EncodeRouterMulticallWithDeadline(req.Deadline, req.Data)
	} else {
		calldata, err = EncodeRouterMulticall(req.Data)
	}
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
		return signed, fmt.Errorf("uniswapv3: multicall: %w", mapRouterRevertError(err))
	}

	return signed, nil
}
