package reverseregistrar

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets a call without arguments on Contract.
type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ControllerRequest is the input of controllers(Controller) on Contract.
type ControllerRequest struct {
	Contract   *types.Address
	Controller *types.Address
}

func NewControllerRequest(contract, controller *types.Address) *ControllerRequest {
	return &ControllerRequest{
		Contract:   contract,
		Controller: controller,
	}
}

func (r *ControllerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimForAddrRequest is the input of claimForAddr(Addr, Owner, Resolver) on Contract, where the sender must be Addr, a controller, an ENS operator of Addr, or the owner() of contract Addr.
type ClaimForAddrRequest struct {
	Contract *types.Address
	Addr     *types.Address
	Owner    *types.Address
	Resolver *types.Address
}

func NewClaimForAddrRequest(contract, addr, owner, resolver *types.Address) *ClaimForAddrRequest {
	return &ClaimForAddrRequest{
		Contract: contract,
		Addr:     addr,
		Owner:    owner,
		Resolver: resolver,
	}
}

func (r *ClaimForAddrRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Addr == nil {
		return fmt.Errorf("%w: addr is nil", bind.ErrInvalidRequest)
	}
	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}
	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameForAddrRequest is the input of setNameForAddr(Addr, Owner, Resolver, Name) on Contract, where Resolver must accept the registrar's setName.
type SetNameForAddrRequest struct {
	Contract *types.Address
	Addr     *types.Address
	Owner    *types.Address
	Resolver *types.Address
	Name     string
}

func NewSetNameForAddrRequest(contract, addr, owner, resolver *types.Address, name string) *SetNameForAddrRequest {
	return &SetNameForAddrRequest{
		Contract: contract,
		Addr:     addr,
		Owner:    owner,
		Resolver: resolver,
		Name:     name,
	}
}

func (r *SetNameForAddrRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Addr == nil {
		return fmt.Errorf("%w: addr is nil", bind.ErrInvalidRequest)
	}
	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}
	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetDefaultResolverRequest is the input of setDefaultResolver(Resolver) on Contract, which only the owner may send.
type SetDefaultResolverRequest struct {
	Contract *types.Address
	Resolver *types.Address
}

func NewSetDefaultResolverRequest(contract, resolver *types.Address) *SetDefaultResolverRequest {
	return &SetDefaultResolverRequest{
		Contract: contract,
		Resolver: resolver,
	}
}

func (r *SetDefaultResolverRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetControllerRequest is the input of setController(Controller, Enabled) on Contract, which only the owner may send.
type SetControllerRequest struct {
	Contract   *types.Address
	Controller *types.Address
	Enabled    bool
}

func NewSetControllerRequest(contract, controller *types.Address, enabled bool) *SetControllerRequest {
	return &SetControllerRequest{
		Contract:   contract,
		Controller: controller,
		Enabled:    enabled,
	}
}

func (r *SetControllerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Controller == nil {
		return fmt.Errorf("%w: controller is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReverseClaimedEvent is ReverseClaimed(addr indexed, node indexed).
type ReverseClaimedEvent struct {
	Contract *types.Address
	Addr     *types.Address
	Node     *types.Hash
}

func NewReverseClaimedEvent(contract, addr *types.Address, node *types.Hash) *ReverseClaimedEvent {
	return &ReverseClaimedEvent{
		Contract: contract,
		Addr:     addr,
		Node:     node,
	}
}

// DefaultResolverChangedEvent is DefaultResolverChanged(resolver indexed).
type DefaultResolverChangedEvent struct {
	Contract *types.Address
	Resolver *types.Address
}

func NewDefaultResolverChangedEvent(contract, resolver *types.Address) *DefaultResolverChangedEvent {
	return &DefaultResolverChangedEvent{
		Contract: contract,
		Resolver: resolver,
	}
}

// ControllerChangedEvent is ControllerChanged(controller indexed, enabled).
type ControllerChangedEvent struct {
	Contract   *types.Address
	Controller *types.Address
	Enabled    bool
}

func NewControllerChangedEvent(contract, controller *types.Address, enabled bool) *ControllerChangedEvent {
	return &ControllerChangedEvent{
		Contract:   contract,
		Controller: controller,
		Enabled:    enabled,
	}
}
