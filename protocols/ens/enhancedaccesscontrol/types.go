package enhancedaccesscontrol

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest targets a view without arguments on Contract.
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

// ResourceRequest is the input of roleCount on Contract.
type ResourceRequest struct {
	Contract *types.Address
	Resource *big.Int
}

func NewResourceRequest(contract *types.Address, resource *big.Int) *ResourceRequest {
	return &ResourceRequest{
		Contract: contract,
		Resource: resource,
	}
}

func (r *ResourceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Resource == nil {
		return fmt.Errorf("%w: resource is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Resource, 256) {
		return fmt.Errorf("%w: resource is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// AccountRequest is the input of roles on Contract.
type AccountRequest struct {
	Contract *types.Address
	Resource *big.Int
	Account  *types.Address
}

func NewAccountRequest(contract *types.Address, resource *big.Int, account *types.Address) *AccountRequest {
	return &AccountRequest{
		Contract: contract,
		Resource: resource,
		Account:  account,
	}
}

func (r *AccountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Resource == nil {
		return fmt.Errorf("%w: resource is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Resource, 256) {
		return fmt.Errorf("%w: resource is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AssigneeRequest is the input of getAssigneeCount and hasAssignees on Contract.
type AssigneeRequest struct {
	Contract   *types.Address
	Resource   *big.Int
	RoleBitmap *big.Int
}

func NewAssigneeRequest(contract *types.Address, resource, roleBitmap *big.Int) *AssigneeRequest {
	return &AssigneeRequest{
		Contract:   contract,
		Resource:   resource,
		RoleBitmap: roleBitmap,
	}
}

func (r *AssigneeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Resource == nil {
		return fmt.Errorf("%w: resource is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Resource, 256) {
		return fmt.Errorf("%w: resource is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.RoleBitmap == nil {
		return fmt.Errorf("%w: role bitmap is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RoleBitmap, 256) {
		return fmt.Errorf("%w: role bitmap is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RolesRequest is the input of hasRoles, isOnlyAssignee, grantRoles and revokeRoles on Contract.
type RolesRequest struct {
	Contract   *types.Address
	Resource   *big.Int
	RoleBitmap *big.Int
	Account    *types.Address
}

func NewRolesRequest(contract *types.Address, resource, roleBitmap *big.Int, account *types.Address) *RolesRequest {
	return &RolesRequest{
		Contract:   contract,
		Resource:   resource,
		RoleBitmap: roleBitmap,
		Account:    account,
	}
}

func (r *RolesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Resource == nil {
		return fmt.Errorf("%w: resource is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Resource, 256) {
		return fmt.Errorf("%w: resource is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.RoleBitmap == nil {
		return fmt.Errorf("%w: role bitmap is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RoleBitmap, 256) {
		return fmt.Errorf("%w: role bitmap is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RootRolesRequest is the input of hasRootRoles, grantRootRoles and revokeRootRoles on Contract.
type RootRolesRequest struct {
	Contract   *types.Address
	RoleBitmap *big.Int
	Account    *types.Address
}

func NewRootRolesRequest(contract *types.Address, roleBitmap *big.Int, account *types.Address) *RootRolesRequest {
	return &RootRolesRequest{
		Contract:   contract,
		RoleBitmap: roleBitmap,
		Account:    account,
	}
}

func (r *RootRolesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RoleBitmap == nil {
		return fmt.Errorf("%w: role bitmap is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RoleBitmap, 256) {
		return fmt.Errorf("%w: role bitmap is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AssigneeCount is getAssigneeCount's (counts, mask): a 4-bit assignee count per role nybble, masked to the queried roles.
type AssigneeCount struct {
	Counts *big.Int
	Mask   *big.Int
}

func NewAssigneeCount(counts, mask *big.Int) *AssigneeCount {
	return &AssigneeCount{
		Counts: counts,
		Mask:   mask,
	}
}

// Of returns the assignee count of the role at nybble (0-31 roles, 32-63 their admin roles).
func (c *AssigneeCount) Of(nybble uint) uint8 {
	if c == nil || c.Counts == nil || nybble > MaxNybble {
		return 0
	}
	return uint8(new(big.Int).Rsh(c.Counts, 4*nybble).Uint64() & 0xf)
}

// RolesChangedEvent is EACRolesChanged(resource indexed, account indexed, oldRoleBitmap, newRoleBitmap).
type RolesChangedEvent struct {
	Contract      *types.Address
	Resource      *big.Int
	Account       *types.Address
	OldRoleBitmap *big.Int
	NewRoleBitmap *big.Int
}

func NewRolesChangedEvent(contract *types.Address, resource *big.Int, account *types.Address, oldRoleBitmap, newRoleBitmap *big.Int) *RolesChangedEvent {
	return &RolesChangedEvent{
		Contract:      contract,
		Resource:      resource,
		Account:       account,
		OldRoleBitmap: oldRoleBitmap,
		NewRoleBitmap: newRoleBitmap,
	}
}

// AccountRolesError is EACUnauthorizedAccountRoles, EACCannotGrantRoles or EACCannotRevokeRoles(resource, roleBitmap, account) and unwraps to the matching sentinel.
type AccountRolesError struct {
	Err        error
	Resource   *big.Int
	RoleBitmap *big.Int
	Account    *types.Address
}

func NewAccountRolesError(err error, resource, roleBitmap *big.Int, account *types.Address) *AccountRolesError {
	return &AccountRolesError{
		Err:        err,
		Resource:   resource,
		RoleBitmap: roleBitmap,
		Account:    account,
	}
}

// Error formats the revert with its decoded arguments.
func (e *AccountRolesError) Error() string {
	return fmt.Sprintf("%s: resource %s, roles 0x%x, account %s", e.Err, e.Resource, e.RoleBitmap, e.Account)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *AccountRolesError) Unwrap() error {
	return e.Err
}

// AssigneesError is EACMaxAssignees or EACMinAssignees(resource, role), raised when a role count would leave 0-15, and unwraps to the matching sentinel.
type AssigneesError struct {
	Err      error
	Resource *big.Int
	Role     *big.Int
}

func NewAssigneesError(err error, resource, role *big.Int) *AssigneesError {
	return &AssigneesError{
		Err:      err,
		Resource: resource,
		Role:     role,
	}
}

// Error formats the revert with its decoded arguments.
func (e *AssigneesError) Error() string {
	return fmt.Sprintf("%s: resource %s, roles 0x%x", e.Err, e.Resource, e.Role)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *AssigneesError) Unwrap() error {
	return e.Err
}

// InvalidRoleBitmapError is EACInvalidRoleBitmap(roleBitmap): a bit outside bit 0 of a nybble is set.
type InvalidRoleBitmapError struct {
	RoleBitmap *big.Int
}

func NewInvalidRoleBitmapError(roleBitmap *big.Int) *InvalidRoleBitmapError {
	return &InvalidRoleBitmapError{
		RoleBitmap: roleBitmap,
	}
}

// Error formats the revert with its decoded arguments.
func (e *InvalidRoleBitmapError) Error() string {
	return fmt.Sprintf("%s: 0x%x", ErrInvalidRoleBitmap, e.RoleBitmap)
}

// Unwrap returns ErrInvalidRoleBitmap, so errors.Is matches it.
func (e *InvalidRoleBitmapError) Unwrap() error {
	return ErrInvalidRoleBitmap
}
