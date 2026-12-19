package eip181

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ClaimRequest is claim(owner) on the reverse registrar Contract: the caller's reverse record moves to Owner.
type ClaimRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewClaimRequest(contract, owner *types.Address) *ClaimRequest {
	return &ClaimRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *ClaimRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimWithResolverRequest is claimWithResolver(owner, resolver) on the reverse registrar Contract, where a zero Resolver leaves it unchanged.
type ClaimWithResolverRequest struct {
	Contract *types.Address
	Owner    *types.Address
	Resolver *types.Address
}

func NewClaimWithResolverRequest(contract, owner, resolver *types.Address) *ClaimWithResolverRequest {
	return &ClaimWithResolverRequest{
		Contract: contract,
		Owner:    owner,
		Resolver: resolver,
	}
}

func (r *ClaimWithResolverRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameRequest is setName(name) on the reverse registrar Contract, where Name is not checked, so normalize it first, and "" clears it.
type SetNameRequest struct {
	Contract *types.Address
	Name     string
}

func NewSetNameRequest(contract *types.Address, name string) *SetNameRequest {
	return &SetNameRequest{
		Contract: contract,
		Name:     name,
	}
}

func (r *SetNameRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NodeRequest is node(addr) on the reverse registrar Contract.
type NodeRequest struct {
	Contract *types.Address
	Addr     *types.Address
}

func NewNodeRequest(contract, addr *types.Address) *NodeRequest {
	return &NodeRequest{
		Contract: contract,
		Addr:     addr,
	}
}

func (r *NodeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Addr == nil {
		return fmt.Errorf("%w: addr is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NameRequest is name(node) on the resolver Contract.
type NameRequest struct {
	Contract *types.Address
	Node     *types.Hash
}

func NewNameRequest(contract *types.Address, node *types.Hash) *NameRequest {
	return &NameRequest{
		Contract: contract,
		Node:     node,
	}
}

func (r *NameRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	return nil
}
