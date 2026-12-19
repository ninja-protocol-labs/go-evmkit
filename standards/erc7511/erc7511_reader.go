package erc7511

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7511Reader = (*ERC7511Reader)(nil)

// IERC7511Reader is the read surface of IERC7511.
type IERC7511Reader interface {
	GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error)
}

// ERC7511Reader implements IERC7511Reader over a Client.
type ERC7511Reader struct {
	c rpc.Client
}

// NewERC7511Reader returns an ERC7511Reader calling contracts via c.
func NewERC7511Reader(c rpc.Client) *ERC7511Reader {
	return &ERC7511Reader{
		c: c,
	}
}

// GetClone reads req.Contract's code at opts.Block (only Block is read from opts) and returns its Clone, or nil when the code is not an ERC-7511 proxy.
func (r *ERC7511Reader) GetClone(ctx context.Context, opts *bind.CallOptions, req *GetCloneRequest) (*Clone, error) {
	var clone Clone
	elem, err := GetCloneElement("code", opts, req, &clone)
	if err != nil {
		return nil, err
	}

	if err := r.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("erc7511: getClone: %w", err)
	}
	if clone.Implementation == nil {
		return nil, nil
	}
	return &clone, nil
}
