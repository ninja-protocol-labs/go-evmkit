package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// GetConfigPermissionsRequest is getConfigPermissions(spoke, delegatee, onBehalfOf)'s input on the Config Contract.
type GetConfigPermissionsRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	Delegatee  *types.Address
	OnBehalfOf *types.Address
}

func NewGetConfigPermissionsRequest(contract, spoke, delegatee, onBehalfOf *types.Address) *GetConfigPermissionsRequest {
	return &GetConfigPermissionsRequest{
		Contract:   contract,
		Spoke:      spoke,
		Delegatee:  delegatee,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *GetConfigPermissionsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetGlobalPermissionRequest is setGlobalPermission(spoke, delegatee, status)'s input on the Config Contract.
type SetGlobalPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegatee *types.Address
	Status    bool
}

func NewSetGlobalPermissionRequest(contract, spoke, delegatee *types.Address, status bool) *SetGlobalPermissionRequest {
	return &SetGlobalPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegatee: delegatee,
		Status:    status,
	}
}

func (r *SetGlobalPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetCanSetUsingAsCollateralPermissionRequest is setCanSetUsingAsCollateralPermission(spoke, delegatee, status)'s input on the Config Contract.
type SetCanSetUsingAsCollateralPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegatee *types.Address
	Status    bool
}

func NewSetCanSetUsingAsCollateralPermissionRequest(contract, spoke, delegatee *types.Address, status bool) *SetCanSetUsingAsCollateralPermissionRequest {
	return &SetCanSetUsingAsCollateralPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegatee: delegatee,
		Status:    status,
	}
}

func (r *SetCanSetUsingAsCollateralPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetCanUpdateUserRiskPremiumPermissionRequest is setCanUpdateUserRiskPremiumPermission(spoke, delegatee, status)'s input on the Config Contract.
type SetCanUpdateUserRiskPremiumPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegatee *types.Address
	Status    bool
}

func NewSetCanUpdateUserRiskPremiumPermissionRequest(contract, spoke, delegatee *types.Address, status bool) *SetCanUpdateUserRiskPremiumPermissionRequest {
	return &SetCanUpdateUserRiskPremiumPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegatee: delegatee,
		Status:    status,
	}
}

func (r *SetCanUpdateUserRiskPremiumPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetCanUpdateUserDynamicConfigPermissionRequest is setCanUpdateUserDynamicConfigPermission(spoke, delegatee, status)'s input on the Config Contract.
type SetCanUpdateUserDynamicConfigPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegatee *types.Address
	Status    bool
}

func NewSetCanUpdateUserDynamicConfigPermissionRequest(contract, spoke, delegatee *types.Address, status bool) *SetCanUpdateUserDynamicConfigPermissionRequest {
	return &SetCanUpdateUserDynamicConfigPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegatee: delegatee,
		Status:    status,
	}
}

func (r *SetCanUpdateUserDynamicConfigPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if r.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceGlobalPermissionRequest is renounceGlobalPermission(spoke, delegator)'s input on the Config Contract, renouncing what Delegator granted the caller.
type RenounceGlobalPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegator *types.Address
}

func NewRenounceGlobalPermissionRequest(contract, spoke, delegator *types.Address) *RenounceGlobalPermissionRequest {
	return &RenounceGlobalPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegator: delegator,
	}
}

func (r *RenounceGlobalPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceCanUpdateUsingAsCollateralPermissionRequest is renounceCanUpdateUsingAsCollateralPermission(spoke, delegator)'s input on the Config Contract, renouncing what Delegator granted the caller.
type RenounceCanUpdateUsingAsCollateralPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegator *types.Address
}

func NewRenounceCanUpdateUsingAsCollateralPermissionRequest(contract, spoke, delegator *types.Address) *RenounceCanUpdateUsingAsCollateralPermissionRequest {
	return &RenounceCanUpdateUsingAsCollateralPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegator: delegator,
	}
}

func (r *RenounceCanUpdateUsingAsCollateralPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceCanUpdateUserRiskPremiumPermissionRequest is renounceCanUpdateUserRiskPremiumPermission(spoke, delegator)'s input on the Config Contract, renouncing what Delegator granted the caller.
type RenounceCanUpdateUserRiskPremiumPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegator *types.Address
}

func NewRenounceCanUpdateUserRiskPremiumPermissionRequest(contract, spoke, delegator *types.Address) *RenounceCanUpdateUserRiskPremiumPermissionRequest {
	return &RenounceCanUpdateUserRiskPremiumPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegator: delegator,
	}
}

func (r *RenounceCanUpdateUserRiskPremiumPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceCanUpdateUserDynamicConfigPermissionRequest is renounceCanUpdateUserDynamicConfigPermission(spoke, delegator)'s input on the Config Contract, renouncing what Delegator granted the caller.
type RenounceCanUpdateUserDynamicConfigPermissionRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	Delegator *types.Address
}

func NewRenounceCanUpdateUserDynamicConfigPermissionRequest(contract, spoke, delegator *types.Address) *RenounceCanUpdateUserDynamicConfigPermissionRequest {
	return &RenounceCanUpdateUserDynamicConfigPermissionRequest{
		Contract:  contract,
		Spoke:     spoke,
		Delegator: delegator,
	}
}

func (r *RenounceCanUpdateUserDynamicConfigPermissionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SetUsingAsCollateralOnBehalfOfRequest is setUsingAsCollateralOnBehalfOf(spoke, reserveId, usingAsCollateral, onBehalfOf)'s input on the Config Contract.
type SetUsingAsCollateralOnBehalfOfRequest struct {
	Contract          *types.Address
	Spoke             *types.Address
	ReserveID         *big.Int
	UsingAsCollateral bool
	OnBehalfOf        *types.Address
}

func NewSetUsingAsCollateralOnBehalfOfRequest(contract, spoke *types.Address, reserveID *big.Int, usingAsCollateral bool, onBehalfOf *types.Address) *SetUsingAsCollateralOnBehalfOfRequest {
	return &SetUsingAsCollateralOnBehalfOfRequest{
		Contract:          contract,
		Spoke:             spoke,
		ReserveID:         reserveID,
		UsingAsCollateral: usingAsCollateral,
		OnBehalfOf:        onBehalfOf,
	}
}

func (r *SetUsingAsCollateralOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// UpdateUserRiskPremiumOnBehalfOfRequest is updateUserRiskPremiumOnBehalfOf(spoke, onBehalfOf)'s input on the Config Contract.
type UpdateUserRiskPremiumOnBehalfOfRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	OnBehalfOf *types.Address
}

func NewUpdateUserRiskPremiumOnBehalfOfRequest(contract, spoke, onBehalfOf *types.Address) *UpdateUserRiskPremiumOnBehalfOfRequest {
	return &UpdateUserRiskPremiumOnBehalfOfRequest{
		Contract:   contract,
		Spoke:      spoke,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *UpdateUserRiskPremiumOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// UpdateUserDynamicConfigOnBehalfOfRequest is updateUserDynamicConfigOnBehalfOf(spoke, onBehalfOf)'s input on the Config Contract.
type UpdateUserDynamicConfigOnBehalfOfRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	OnBehalfOf *types.Address
}

func NewUpdateUserDynamicConfigOnBehalfOfRequest(contract, spoke, onBehalfOf *types.Address) *UpdateUserDynamicConfigOnBehalfOfRequest {
	return &UpdateUserDynamicConfigOnBehalfOfRequest{
		Contract:   contract,
		Spoke:      spoke,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *UpdateUserDynamicConfigOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ConfigPermissions is what a delegator lets a delegatee configure through a ConfigPositionManager.
type ConfigPermissions struct {
	CanSetUsingAsCollateral    bool
	CanUpdateUserRiskPremium   bool
	CanUpdateUserDynamicConfig bool
}

func NewConfigPermissions(canSetUsingAsCollateral, canUpdateUserRiskPremium, canUpdateUserDynamicConfig bool) *ConfigPermissions {
	return &ConfigPermissions{
		CanSetUsingAsCollateral:    canSetUsingAsCollateral,
		CanUpdateUserRiskPremium:   canUpdateUserRiskPremium,
		CanUpdateUserDynamicConfig: canUpdateUserDynamicConfig,
	}
}

// Equal reports whether p and o grant the same permissions, treating nil as none.
func (p *ConfigPermissions) Equal(o *ConfigPermissions) bool {
	var a, b ConfigPermissions
	if p != nil {
		a = *p
	}
	if o != nil {
		b = *o
	}
	return a == b
}

// UpdateConfigPermissionsEvent is an UpdateConfigPermissions log of what Delegator lets Delegatee configure, with Contract the Config that emitted it.
type UpdateConfigPermissionsEvent struct {
	Contract       *types.Address
	Spoke          *types.Address
	Delegator      *types.Address
	Delegatee      *types.Address
	OldPermissions *ConfigPermissions
	NewPermissions *ConfigPermissions
}

func NewUpdateConfigPermissionsEvent(contract, spoke, delegator, delegatee *types.Address, oldPermissions, newPermissions *ConfigPermissions) *UpdateConfigPermissionsEvent {
	return &UpdateConfigPermissionsEvent{
		Contract:       contract,
		Spoke:          spoke,
		Delegator:      delegator,
		Delegatee:      delegatee,
		OldPermissions: oldPermissions,
		NewPermissions: newPermissions,
	}
}

// SetUsingAsCollateralOnBehalfOfEvent is a SetUsingAsCollateralOnBehalfOf log, where Caller toggled OnBehalfOf's collateral, with Contract the Config that emitted it.
type SetUsingAsCollateralOnBehalfOfEvent struct {
	Contract          *types.Address
	Spoke             *types.Address
	Caller            *types.Address
	OnBehalfOf        *types.Address
	ReserveID         *big.Int
	UsingAsCollateral bool
}

func NewSetUsingAsCollateralOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address, reserveID *big.Int, usingAsCollateral bool) *SetUsingAsCollateralOnBehalfOfEvent {
	return &SetUsingAsCollateralOnBehalfOfEvent{
		Contract:          contract,
		Spoke:             spoke,
		Caller:            caller,
		OnBehalfOf:        onBehalfOf,
		ReserveID:         reserveID,
		UsingAsCollateral: usingAsCollateral,
	}
}

// UpdateUserRiskPremiumOnBehalfOfEvent is an UpdateUserRiskPremiumOnBehalfOf log, with Contract the Config that emitted it.
type UpdateUserRiskPremiumOnBehalfOfEvent struct {
	Contract   *types.Address
	Spoke      *types.Address
	Caller     *types.Address
	OnBehalfOf *types.Address
}

func NewUpdateUserRiskPremiumOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address) *UpdateUserRiskPremiumOnBehalfOfEvent {
	return &UpdateUserRiskPremiumOnBehalfOfEvent{
		Contract:   contract,
		Spoke:      spoke,
		Caller:     caller,
		OnBehalfOf: onBehalfOf,
	}
}

// UpdateUserDynamicConfigOnBehalfOfEvent is an UpdateUserDynamicConfigOnBehalfOf log, with Contract the Config that emitted it.
type UpdateUserDynamicConfigOnBehalfOfEvent struct {
	Contract   *types.Address
	Spoke      *types.Address
	Caller     *types.Address
	OnBehalfOf *types.Address
}

func NewUpdateUserDynamicConfigOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address) *UpdateUserDynamicConfigOnBehalfOfEvent {
	return &UpdateUserDynamicConfigOnBehalfOfEvent{
		Contract:   contract,
		Spoke:      spoke,
		Caller:     caller,
		OnBehalfOf: onBehalfOf,
	}
}
