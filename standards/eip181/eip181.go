// Package eip181 is a client for EIP-181 ENS reverse resolution: the addr.reverse records, the reverse registrar, and the name resolver profile.
package eip181

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IReverseRegistrar mirrors the EIP-181 registrar: every write acts on the caller's own reverse record.
type IReverseRegistrar interface {
	Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, *types.Hash, error)
	ClaimWithResolver(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithResolverRequest) (core.Transaction, *types.Hash, error)
	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error)
	Node(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Hash, error)
}

// INameResolver mirrors the EIP-181 resolver interface with the supportsInterface EIP-137 requires; older reverse resolvers lack it.
type INameResolver interface {
	erc165.IERC165

	Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error)
}

// IEIP181 is the reverse registrar and the name resolver profile.
type IEIP181 interface {
	IReverseRegistrar
	INameResolver
}

var _ IEIP181 = (*EIP181)(nil)

// EIP181 calls any EIP-181 registrar or resolver over a Client; it holds no contract address.
type EIP181 struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an EIP181 calling contracts via cli.
func New(cli rpc.Client) *EIP181 {
	return &EIP181{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// Claim sends claim(owner), giving the caller's reverse record to owner; the registry emits NewOwner when the owner changes.
func (e *EIP181) Claim(ctx context.Context, opts *bind.TransactOptions, req *ClaimRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip181: claim: %w", err)
	}

	calldata, err := EncodeClaim(req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("eip181: claim: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip181: claim: %w", err)
	}

	return signed, hash, nil
}

// ClaimWithResolver sends claimWithResolver(owner, resolver), setting the caller's reverse resolver first unless it is zero.
func (e *EIP181) ClaimWithResolver(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithResolverRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip181: claimWithResolver: %w", err)
	}

	calldata, err := EncodeClaimWithResolver(req.Owner, req.Resolver)
	if err != nil {
		return nil, nil, fmt.Errorf("eip181: claimWithResolver: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip181: claimWithResolver: %w", err)
	}

	return signed, hash, nil
}

// SetName sends setName(name), pointing the caller's reverse record at the default resolver and storing name there.
func (e *EIP181) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("eip181: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("eip181: setName: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("eip181: setName: %w", err)
	}

	return signed, hash, nil
}

// Node returns the registrar's node(addr), which must equal ReverseNode(addr).
func (e *EIP181) Node(ctx context.Context, opts *bind.CallOptions, req *NodeRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}

	calldata, err := EncodeNode(req.Addr)
	if err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}

	node, err := DecodeNode(data)
	if err != nil {
		return nil, fmt.Errorf("eip181: node: %w", err)
	}
	return node, nil
}

// Name calls name(req.Node) on the resolver req.Contract; "" means no name.
func (e *EIP181) Name(ctx context.Context, opts *bind.CallOptions, req *NameRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}

	calldata, err := EncodeName(req.Node)
	if err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}

	name, err := DecodeName(data)
	if err != nil {
		return "", fmt.Errorf("eip181: name: %w", err)
	}
	return name, nil
}
