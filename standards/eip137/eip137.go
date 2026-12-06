// Package eip137 is a client for EIP-137, the Ethereum Name Service core: namehash, the registry, and the addr resolver profile with ERC-165 promoted from *erc165.ERC165.
// Names must be normalized before Namehash (ENS uses ENSIP-15, see protocols/ens/normalize); deployed ENS contracts live under protocols/ens.
package eip137

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IRegistry mirrors the EIP-137 registry specification.
type IRegistry interface {
	Owner(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error)
	Resolver(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error)
	TTL(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (uint64, error)
	SetOwner(ctx context.Context, opts *bind.TransactOptions, req *SetOwnerRequest) (core.Transaction, *types.Hash, error)
	SetSubnodeOwner(ctx context.Context, opts *bind.TransactOptions, req *SetSubnodeOwnerRequest) (core.Transaction, *types.Hash, error)
	SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, *types.Hash, error)
	SetTTL(ctx context.Context, opts *bind.TransactOptions, req *SetTTLRequest) (core.Transaction, *types.Hash, error)
}

// IAddrResolver mirrors the EIP-137 resolver specification: the mandatory supportsInterface and the addr profile.
type IAddrResolver interface {
	erc165.IERC165

	Addr(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error)
}

// IEIP137 is the registry, the addr resolver, and the two-step resolution of the spec overview.
type IEIP137 interface {
	IRegistry
	IAddrResolver

	ResolveAddr(ctx context.Context, opts *bind.CallOptions, req *ResolveAddrRequest) (*types.Address, error)
}

var _ IEIP137 = (*EIP137)(nil)

// EIP137 calls any EIP-137 registry or resolver over a Client; it holds no contract address.
type EIP137 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an EIP137 calling contracts via cli.
func New(cli rpc.Client) *EIP137 {
	return &EIP137{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// Owner returns the owner of req.Node on the registry req.Contract, the zero address when unowned.
func (e *EIP137) Owner(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: owner: %w", err)
	}

	calldata, err := EncodeOwner(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip137: owner: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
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
func (e *EIP137) Resolver(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: resolver: %w", err)
	}

	calldata, err := EncodeResolver(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip137: resolver: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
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
func (e *EIP137) TTL(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}

	calldata, err := EncodeTTL(req.Node)
	if err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}

	out, err := DecodeTTL(data)
	if err != nil {
		return 0, fmt.Errorf("eip137: ttl: %w", err)
	}
	return out, nil
}

// Addr calls addr(req.Node) on the resolver req.Contract; the zero address means no record and must not receive funds.
func (e *EIP137) Addr(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}

	calldata, err := EncodeAddr(req.Node)
	if err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}

	out, err := DecodeAddr(data)
	if err != nil {
		return nil, fmt.Errorf("eip137: addr: %w", err)
	}
	return out, nil
}

// SetOwner sends setOwner(node, owner); only the current owner of node may call it, and it emits Transfer.
func (e *EIP137) SetOwner(ctx context.Context, opts *bind.TransactOptions, req *SetOwnerRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip137: setOwner: %w", err)
	}

	calldata, err := EncodeSetOwner(req.Node, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("eip137: setOwner: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip137: setOwner: %w", err)
	}

	return signed, hash, nil
}

// SetSubnodeOwner sends setSubnodeOwner(node, label, owner), creating or reassigning Subnode(node, label); only node's owner may call it, and it emits NewOwner.
func (e *EIP137) SetSubnodeOwner(ctx context.Context, opts *bind.TransactOptions, req *SetSubnodeOwnerRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip137: setSubnodeOwner: %w", err)
	}

	calldata, err := EncodeSetSubnodeOwner(req.Node, req.Label, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("eip137: setSubnodeOwner: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip137: setSubnodeOwner: %w", err)
	}

	return signed, hash, nil
}

// SetResolver sends setResolver(node, resolver); only node's owner may call it, and it emits NewResolver.
func (e *EIP137) SetResolver(ctx context.Context, opts *bind.TransactOptions, req *SetResolverRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip137: setResolver: %w", err)
	}

	calldata, err := EncodeSetResolver(req.Node, req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("eip137: setResolver: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip137: setResolver: %w", err)
	}

	return signed, hash, nil
}

// SetTTL sends setTTL(node, ttl); only node's owner may call it, and it emits NewTTL.
func (e *EIP137) SetTTL(ctx context.Context, opts *bind.TransactOptions, req *SetTTLRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip137: setTTL: %w", err)
	}

	calldata, err := EncodeSetTTL(req.Node, req.TTL)
	if err != nil {
		return nil, nil, fmt.Errorf("eip137: setTTL: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip137: setTTL: %w", err)
	}

	return signed, hash, nil
}

// ResolveAddr asks the registry for req.Node's resolver and then that resolver for addr, both with opts; a zero resolver or address is ErrNoResolver or ErrNoAddress.
func (e *EIP137) ResolveAddr(ctx context.Context, opts *bind.CallOptions, req *ResolveAddrRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip137: resolveAddr: %w", err)
	}

	resolver, err := e.Resolver(ctx, opts, NewNodeRequest(req.Registry, req.Node))
	if err != nil {
		return nil, fmt.Errorf("eip137: resolveAddr: %w", err)
	}
	if resolver.IsZero() {
		return nil, fmt.Errorf("eip137: resolveAddr: %s: %w", req.Node, ErrNoResolver)
	}

	addr, err := e.Addr(ctx, opts, NewNodeRequest(resolver, req.Node))
	if err != nil {
		return nil, fmt.Errorf("eip137: resolveAddr: resolver %s: %w", resolver, err)
	}
	if addr.IsZero() {
		return nil, fmt.Errorf("eip137: resolveAddr: %s: %w", req.Node, ErrNoAddress)
	}
	return addr, nil
}
