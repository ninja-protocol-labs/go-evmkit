package userregistry

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
)

// InitializeRequest is the input of initialize(Grants) on an uninitialized UserRegistry proxy Contract, where at least one grant must carry roles.
type InitializeRequest struct {
	Contract *types.Address
	Grants   []permissionedresolver.Grant
}

func NewInitializeRequest(contract *types.Address, grants []permissionedresolver.Grant) *InitializeRequest {
	return &InitializeRequest{
		Contract: contract,
		Grants:   grants,
	}
}

func (r *InitializeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	for i, grant := range r.Grants {
		if grant.Account == nil {
			return fmt.Errorf("%w: grants[%d] account is nil", bind.ErrInvalidRequest, i)
		}
		if grant.RoleBitmap == nil {
			return fmt.Errorf("%w: grants[%d] role bitmap is nil", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// UpgradeFromRequest is the input of canUpgradeFrom(Previous) on the implementation Contract.
type UpgradeFromRequest struct {
	Contract *types.Address
	Previous *types.Address
}

func NewUpgradeFromRequest(contract, previous *types.Address) *UpgradeFromRequest {
	return &UpgradeFromRequest{
		Contract: contract,
		Previous: previous,
	}
}

func (r *UpgradeFromRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if r.Previous == nil {
		return fmt.Errorf("%w: previous is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradeTargetNotApprovedError is UpgradeTargetNotApproved(implementation): an emancipated registry may only move to UPGRADE_SET members.
type UpgradeTargetNotApprovedError struct {
	Implementation *types.Address
}

func NewUpgradeTargetNotApprovedError(implementation *types.Address) *UpgradeTargetNotApprovedError {
	return &UpgradeTargetNotApprovedError{
		Implementation: implementation,
	}
}

// Error formats the revert with its decoded arguments.
func (e *UpgradeTargetNotApprovedError) Error() string {
	return fmt.Sprintf("%s: %s", ErrUpgradeTargetNotApproved, e.Implementation)
}

// Unwrap returns ErrUpgradeTargetNotApproved, so errors.Is matches it.
func (e *UpgradeTargetNotApprovedError) Unwrap() error {
	return ErrUpgradeTargetNotApproved
}
