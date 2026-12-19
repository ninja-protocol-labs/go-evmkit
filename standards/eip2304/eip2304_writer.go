package eip2304

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP2304Writer = (*EIP2304Writer)(nil)

// IEIP2304Writer is the write surface of IEIP2304.
type IEIP2304Writer interface {
	SetAddr(ctx context.Context, opts *bind.TransactOptions, req *SetAddrRequest) (core.Transaction, error)
}

// EIP2304Writer implements IEIP2304Writer over a Client.
type EIP2304Writer struct {
	c rpc.Client
}

// NewEIP2304Writer returns an EIP2304Writer calling contracts via c.
func NewEIP2304Writer(c rpc.Client) *EIP2304Writer {
	return &EIP2304Writer{
		c: c,
	}
}

// SetAddr sends setAddr(req.Node, req.CoinType, req.Addr), which the resolver decides who may call and which emits AddressChanged.
func (w *EIP2304Writer) SetAddr(ctx context.Context, opts *bind.TransactOptions, req *SetAddrRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip2304: setAddr: %w", err)
	}

	calldata, err := EncodeSetAddr(req.Node, req.CoinType, req.Addr)
	if err != nil {
		return nil, fmt.Errorf("eip2304: setAddr: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("eip2304: setAddr: %w", err)
	}

	return signed, nil
}
