package eip137

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAddrResolverReader = (*AddrResolverReader)(nil)

// IAddrResolverReader is the EIP-137 addr resolver profile: addr.
type IAddrResolverReader interface {
	Addr(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error)
}

// AddrResolverReader reads the addr profile of any EIP-137 resolver over a Client.
type AddrResolverReader struct {
	c rpc.Client
}

// NewAddrResolverReader returns an AddrResolverReader calling resolvers via c.
func NewAddrResolverReader(c rpc.Client) *AddrResolverReader {
	return &AddrResolverReader{
		c: c,
	}
}

// Addr returns the address record of req.Node, where the zero address means no record and must not receive funds.
func (r *AddrResolverReader) Addr(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}

	calldata, err := EncodeAddr(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}

	out, err := DecodeAddr(data)
	if err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}
	return out, nil
}
