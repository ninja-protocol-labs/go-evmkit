package eip1167

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP1167Reader = (*EIP1167Reader)(nil)

// IEIP1167Reader is the read surface of IEIP1167.
type IEIP1167Reader interface {
	GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error)
}

// EIP1167Reader implements IEIP1167Reader over a Client.
type EIP1167Reader struct {
	c rpc.Client
}

// NewEIP1167Reader returns an EIP1167Reader calling contracts via c.
func NewEIP1167Reader(c rpc.Client) *EIP1167Reader {
	return &EIP1167Reader{
		c: c,
	}
}

// GetClone reads req.Contract's code at opts.Block (only Block is read from opts) and returns its Clone, or nil when the code is not a minimal proxy.
func (r *EIP1167Reader) GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error) {
	var clone Clone
	elem, err := GetCloneElement("code", opts, req, &clone)
	if err != nil {
		return nil, err
	}

	if err := r.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("eip1167: getClone: %w", err)
	}
	if clone.Implementation == nil {
		return nil, nil
	}
	return &clone, nil
}
