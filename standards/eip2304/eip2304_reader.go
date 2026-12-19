package eip2304

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP2304Reader = (*EIP2304Reader)(nil)

// IEIP2304Reader is the read surface of IEIP2304.
type IEIP2304Reader interface {
	Addr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) ([]byte, error)
}

// EIP2304Reader implements IEIP2304Reader over a Client.
type EIP2304Reader struct {
	c rpc.Client
}

// NewEIP2304Reader returns an EIP2304Reader calling contracts via c.
func NewEIP2304Reader(c rpc.Client) *EIP2304Reader {
	return &EIP2304Reader{
		c: c,
	}
}

// Addr calls addr(req.Node, req.CoinType) on the resolver req.Contract, where empty means no address and FormatAddress gives the text form.
func (r *EIP2304Reader) Addr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}

	calldata, err := EncodeAddr(req.Node, req.CoinType)
	if err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}

	addr, err := DecodeAddr(data)
	if err != nil {
		return nil, fmt.Errorf("eip2304: addr: %w", err)
	}
	return addr, nil
}
