package erc3448

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC3448Reader = (*ERC3448Reader)(nil)

// IERC3448Reader is the read surface of IERC3448.
type IERC3448Reader interface {
	GetMetaProxy(ctx context.Context, opts *bind.CallOptions, req *GetMetaProxyRequest) (*MetaProxy, error)
}

// ERC3448Reader implements IERC3448Reader over a Client.
type ERC3448Reader struct {
	c rpc.Client
}

// NewERC3448Reader returns an ERC3448Reader calling contracts via c.
func NewERC3448Reader(c rpc.Client) *ERC3448Reader {
	return &ERC3448Reader{
		c: c,
	}
}

// GetMetaProxy reads req.Contract's code at opts.Block (only Block is read from opts) and returns its MetaProxy, or nil when the code is not one.
func (r *ERC3448Reader) GetMetaProxy(ctx context.Context, opts *bind.CallOptions, req *GetMetaProxyRequest) (*MetaProxy, error) {
	var proxy MetaProxy
	elem, err := GetMetaProxyElement("code", opts, req, &proxy)
	if err != nil {
		return nil, err
	}

	if err := r.c.Call(ctx, elem); err != nil {
		return nil, fmt.Errorf("erc3448: getMetaProxy: %w", err)
	}
	if proxy.Target == nil {
		return nil, nil
	}
	return &proxy, nil
}
