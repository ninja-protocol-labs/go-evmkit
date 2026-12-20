package migrationhelper

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/universalresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// LockedChildren is the LockedChildren struct: groups of locked children of ParentName (e.g. "parent.eth"), each group sharing one NameWrapper owner.
type LockedChildren struct {
	ParentName string
	Groups     [][]unlockedmigrationcontroller.MigrationData
}

func NewLockedChildren(parentName string, groups [][]unlockedmigrationcontroller.MigrationData) *LockedChildren {
	return &LockedChildren{
		ParentName: parentName,
		Groups:     groups,
	}
}

func (c *LockedChildren) Validate() error {
	if c == nil {
		return fmt.Errorf("%w: locked children are nil", bind.ErrInvalidRequest)
	}

	if c.ParentName == "" {
		return fmt.Errorf("%w: parent name is empty", bind.ErrInvalidRequest)
	}

	return validateGroups(c.Groups)
}

// MigrateRequest is the input of migrate on Contract, where the caller must own every name or be approved for all by its owner, and each owner must approve Contract on the BaseRegistrar or NameWrapper.
type MigrateRequest struct {
	Contract       *types.Address
	Unwrapped      []unlockedmigrationcontroller.MigrationData
	UnlockedGroups [][]unlockedmigrationcontroller.MigrationData
	LockedGroups   [][]unlockedmigrationcontroller.MigrationData
	LockedChildren []LockedChildren
}

func NewMigrateRequest(contract *types.Address, unwrapped []unlockedmigrationcontroller.MigrationData, unlockedGroups, lockedGroups [][]unlockedmigrationcontroller.MigrationData, lockedChildren []LockedChildren) *MigrateRequest {
	return &MigrateRequest{
		Contract:       contract,
		Unwrapped:      unwrapped,
		UnlockedGroups: unlockedGroups,
		LockedGroups:   lockedGroups,
		LockedChildren: lockedChildren,
	}
}

func (r *MigrateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	if len(r.Unwrapped)+len(r.UnlockedGroups)+len(r.LockedGroups)+len(r.LockedChildren) == 0 {
		return fmt.Errorf("%w: nothing to migrate", bind.ErrInvalidRequest)
	}
	for i, md := range r.Unwrapped {
		if err := md.Validate(); err != nil {
			return fmt.Errorf("unwrapped[%d]: %w", i, err)
		}
	}
	if err := validateGroups(r.UnlockedGroups); err != nil {
		return fmt.Errorf("unlockedGroups%w", err)
	}
	if err := validateGroups(r.LockedGroups); err != nil {
		return fmt.Errorf("lockedGroups%w", err)
	}
	for i, children := range r.LockedChildren {
		if err := children.Validate(); err != nil {
			return fmt.Errorf("lockedChildren[%d]: %w", i, err)
		}
	}

	return nil
}

// validateGroups rejects empty groups and invalid entries, prefixing errors with the failing [group][index].
func validateGroups(groups [][]unlockedmigrationcontroller.MigrationData) error {
	for i, group := range groups {
		if len(group) == 0 {
			return fmt.Errorf("[%d]: %w: group is empty", i, bind.ErrInvalidRequest)
		}
		for j, md := range group {
			if err := md.Validate(); err != nil {
				return fmt.Errorf("[%d][%d]: %w", i, j, err)
			}
		}
	}
	return nil
}

// ParentNotMigratedError is ParentNotMigrated(name): Name, DNS-encoded, has no v2 registry for its locked children yet.
type ParentNotMigratedError struct {
	Name []byte
}

func NewParentNotMigratedError(name []byte) *ParentNotMigratedError {
	return &ParentNotMigratedError{
		Name: name,
	}
}

// Error formats the revert with its decoded arguments.
func (e *ParentNotMigratedError) Error() string {
	if name, err := universalresolver.DecodeName(e.Name); err == nil {
		return fmt.Sprintf("%s: %s", ErrParentNotMigrated, name)
	}
	return fmt.Sprintf("%s: %s", ErrParentNotMigrated, encoding.Hex.EncodePrefixed(e.Name))
}

// Unwrap returns ErrParentNotMigrated, so errors.Is matches it.
func (e *ParentNotMigratedError) Unwrap() error {
	return ErrParentNotMigrated
}

// NotApprovedOperatorError is NotApprovedOperator(nft, owner): the caller is neither Owner nor approved for all by Owner on NFT.
type NotApprovedOperatorError struct {
	NFT   *types.Address
	Owner *types.Address
}

func NewNotApprovedOperatorError(nft, owner *types.Address) *NotApprovedOperatorError {
	return &NotApprovedOperatorError{
		NFT:   nft,
		Owner: owner,
	}
}

// Error formats the revert with its decoded arguments.
func (e *NotApprovedOperatorError) Error() string {
	return fmt.Sprintf("%s: owner %s on %s", ErrNotApprovedOperator, e.Owner, e.NFT)
}

// Unwrap returns ErrNotApprovedOperator, so errors.Is matches it.
func (e *NotApprovedOperatorError) Unwrap() error {
	return ErrNotApprovedOperator
}
