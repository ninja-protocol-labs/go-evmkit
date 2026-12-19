package eip181

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INameResolverReader = (*NameResolverReader)(nil)

// INameResolverReader is the read surface of INameResolver.
type INameResolverReader interface {
	Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error)
}

// NameResolverReader implements INameResolverReader over a Client.
type NameResolverReader struct {
	c rpc.Client
}

// NewNameResolverReader returns a NameResolverReader calling contracts via c.
func NewNameResolverReader(c rpc.Client) *NameResolverReader {
	return &NameResolverReader{
		c: c,
	}
}

// Name calls name(req.Node) on the resolver req.Contract, where "" means no name.
func (r *NameResolverReader) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}

	calldata, err := EncodeName(req.Node)
	if err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}

	name, err := DecodeName(data)
	if err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}
	return name, nil
}
