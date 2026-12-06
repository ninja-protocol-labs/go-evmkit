package eip137

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// NodeRequest reads one record of Node on Contract: owner, resolver and ttl on a registry, addr on a resolver.
type NodeRequest struct {
	Contract *types.Address
	Node     *types.Hash
}

func NewNodeRequest(contract *types.Address, node *types.Hash) *NodeRequest {
	return &NodeRequest{
		Contract: contract,
		Node:     node,
	}
}

func (r *NodeRequest) Validate() error {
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

// SetOwnerRequest is setOwner(node, owner) on the registry Contract; a zero Owner is allowed, a nil one is invalid.
type SetOwnerRequest struct {
	Contract *types.Address
	Node     *types.Hash
	Owner    *types.Address
}

func NewSetOwnerRequest(contract *types.Address, node *types.Hash, owner *types.Address) *SetOwnerRequest {
	return &SetOwnerRequest{
		Contract: contract,
		Node:     node,
		Owner:    owner,
	}
}

func (r *SetOwnerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetSubnodeOwnerRequest is setSubnodeOwner(node, label, owner) on the registry Contract, where Label is a labelhash.
type SetSubnodeOwnerRequest struct {
	Contract *types.Address
	Node     *types.Hash
	Label    *types.Hash
	Owner    *types.Address
}

func NewSetSubnodeOwnerRequest(contract *types.Address, node *types.Hash, label *types.Hash, owner *types.Address) *SetSubnodeOwnerRequest {
	return &SetSubnodeOwnerRequest{
		Contract: contract,
		Node:     node,
		Label:    label,
		Owner:    owner,
	}
}

func (r *SetSubnodeOwnerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	if r.Label == nil {
		return fmt.Errorf("%w: label is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetResolverRequest is setResolver(node, resolver) on the registry Contract; a zero Resolver clears it.
type SetResolverRequest struct {
	Contract *types.Address
	Node     *types.Hash
	Resolver *types.Address
}

func NewSetResolverRequest(contract *types.Address, node *types.Hash, resolver *types.Address) *SetResolverRequest {
	return &SetResolverRequest{
		Contract: contract,
		Node:     node,
		Resolver: resolver,
	}
}

func (r *SetResolverRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetTTLRequest is setTTL(node, ttl) on the registry Contract.
type SetTTLRequest struct {
	Contract *types.Address
	Node     *types.Hash
	TTL      uint64
}

func NewSetTTLRequest(contract *types.Address, node *types.Hash, ttl uint64) *SetTTLRequest {
	return &SetTTLRequest{
		Contract: contract,
		Node:     node,
		TTL:      ttl,
	}
}

func (r *SetTTLRequest) Validate() error {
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

// ResolveAddrRequest resolves Node's address through Registry: resolver(node), then addr(node) on it.
type ResolveAddrRequest struct {
	Registry *types.Address
	Node     *types.Hash
}

func NewResolveAddrRequest(registry *types.Address, node *types.Hash) *ResolveAddrRequest {
	return &ResolveAddrRequest{
		Registry: registry,
		Node:     node,
	}
}

func (r *ResolveAddrRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Registry == nil {
		return fmt.Errorf("%w: registry is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NewOwnerEvent is NewOwner: Node's owner created or reassigned the subnode keccak256(Node ‖ Label) to Owner.
type NewOwnerEvent struct {
	Contract *types.Address
	Node     *types.Hash
	Label    *types.Hash
	Owner    *types.Address
}

func NewNewOwnerEvent(contract *types.Address, node *types.Hash, label *types.Hash, owner *types.Address) *NewOwnerEvent {
	return &NewOwnerEvent{
		Contract: contract,
		Node:     node,
		Label:    label,
		Owner:    owner,
	}
}

// TransferEvent is Transfer: Node's ownership moved to Owner.
type TransferEvent struct {
	Contract *types.Address
	Node     *types.Hash
	Owner    *types.Address
}

func NewTransferEvent(contract *types.Address, node *types.Hash, owner *types.Address) *TransferEvent {
	return &TransferEvent{
		Contract: contract,
		Node:     node,
		Owner:    owner,
	}
}

// NewResolverEvent is NewResolver: Node's resolver became Resolver.
type NewResolverEvent struct {
	Contract *types.Address
	Node     *types.Hash
	Resolver *types.Address
}

func NewNewResolverEvent(contract *types.Address, node *types.Hash, resolver *types.Address) *NewResolverEvent {
	return &NewResolverEvent{
		Contract: contract,
		Node:     node,
		Resolver: resolver,
	}
}

// NewTTLEvent is NewTTL: Node's TTL became TTL seconds.
type NewTTLEvent struct {
	Contract *types.Address
	Node     *types.Hash
	TTL      uint64
}

func NewNewTTLEvent(contract *types.Address, node *types.Hash, ttl uint64) *NewTTLEvent {
	return &NewTTLEvent{
		Contract: contract,
		Node:     node,
		TTL:      ttl,
	}
}

// AddrChangedEvent is a resolver's AddrChanged: Node's addr record became Addr.
type AddrChangedEvent struct {
	Contract *types.Address
	Node     *types.Hash
	Addr     *types.Address
}

func NewAddrChangedEvent(contract *types.Address, node *types.Hash, addr *types.Address) *AddrChangedEvent {
	return &AddrChangedEvent{
		Contract: contract,
		Node:     node,
		Addr:     addr,
	}
}

// Subnode returns the node this event assigned, keccak256(Node ‖ Label).
func (e *NewOwnerEvent) Subnode() *types.Hash {
	return Subnode(e.Node, e.Label)
}
