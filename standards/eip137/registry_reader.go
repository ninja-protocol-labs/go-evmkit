package eip137

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRegistryReader = (*RegistryReader)(nil)

// IRegistryReader is the EIP-137 registry read surface: owner, resolver and ttl.
type IRegistryReader interface {
	Owner(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error)
	Resolver(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error)
	TTL(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (uint64, error)
}

// RegistryReader reads any EIP-137 registry over a Client.
type RegistryReader struct {
	c rpc.Client
}

// NewRegistryReader returns a RegistryReader calling registries via c.
func NewRegistryReader(c rpc.Client) *RegistryReader {
	return &RegistryReader{
		c: c,
	}
}

// Owner returns the owner of req.Node on the registry req.Contract, the zero address when unowned.
func (r *RegistryReader) Owner(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: owner: %w", err)
	}

	calldata, err := EncodeOwner(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip137: owner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip137: owner: %w", err)
	}

	out, err := DecodeOwner(data)
	if err != nil {
		return nil, fmt.Errorf("eip137: owner: %w", err)
	}
	return out, nil
}

// Resolver returns the resolver of req.Node on the registry req.Contract, the zero address when none is set.
func (r *RegistryReader) Resolver(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: resolver: %w", err)
	}

	calldata, err := EncodeResolver(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip137: resolver: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip137: resolver: %w", err)
	}

	out, err := DecodeResolver(data)
	if err != nil {
		return nil, fmt.Errorf("eip137: resolver: %w", err)
	}
	return out, nil
}

// TTL returns how many seconds req.Node's registry and resolver records may be cached.
func (r *RegistryReader) TTL(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}

	calldata, err := EncodeTTL(req.Node)
	if err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}

	out, err := DecodeTTL(data)
	if err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}
	return out, nil
}
