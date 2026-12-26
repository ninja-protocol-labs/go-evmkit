package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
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

// NewConfigPositionManagerDomain returns the EIP-712 domain the ConfigPositionManager at contract checks signed permits against.
func NewConfigPositionManagerDomain(chainID *big.Int, contract *types.Address) *eip712.Domain {
	return eip712.NewDomain("ConfigPositionManager", "1", chainID, contract, nil)
}

// setGlobalPermissionPermitTypes matches SetGlobalPermissionPermit's typehash.
var setGlobalPermissionPermitTypes = eip712.NewTypes("SetGlobalPermissionPermit",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("delegator", abi.Address.String()),
	eip712.NewField("delegatee", abi.Address.String()),
	eip712.NewField("status", abi.Bool.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// SetGlobalPermissionPermit is IConfigPositionManager.SetGlobalPermissionPermit, granting or revoking all of Delegatee's config permissions over Delegator.
type SetGlobalPermissionPermit struct {
	Spoke     *types.Address
	Delegator *types.Address
	Delegatee *types.Address
	Status    bool
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewSetGlobalPermissionPermit(spoke, delegator, delegatee *types.Address, status bool, nonce, deadline *big.Int) *SetGlobalPermissionPermit {
	return &SetGlobalPermissionPermit{
		Spoke:     spoke,
		Delegator: delegator,
		Delegatee: delegatee,
		Status:    status,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *SetGlobalPermissionPermit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if p.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if p.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Delegator signs for p under domain.
func (p *SetGlobalPermissionPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermit: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermit: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":     p.Spoke,
		"delegator": p.Delegator,
		"delegatee": p.Delegatee,
		"status":    p.Status,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "SetGlobalPermissionPermit", setGlobalPermissionPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermit: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SetGlobalPermissionPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermit: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermissionPermit: sign: %w", err)
	}

	return sig, nil
}

// setCanSetUsingAsCollateralPermissionPermitTypes matches SetCanSetUsingAsCollateralPermissionPermit's typehash.
var setCanSetUsingAsCollateralPermissionPermitTypes = eip712.NewTypes("SetCanSetUsingAsCollateralPermissionPermit",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("delegator", abi.Address.String()),
	eip712.NewField("delegatee", abi.Address.String()),
	eip712.NewField("status", abi.Bool.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// SetCanSetUsingAsCollateralPermissionPermit is IConfigPositionManager.SetCanSetUsingAsCollateralPermissionPermit, granting or revoking Delegatee's collateral flag permission over Delegator.
type SetCanSetUsingAsCollateralPermissionPermit struct {
	Spoke     *types.Address
	Delegator *types.Address
	Delegatee *types.Address
	Status    bool
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewSetCanSetUsingAsCollateralPermissionPermit(spoke, delegator, delegatee *types.Address, status bool, nonce, deadline *big.Int) *SetCanSetUsingAsCollateralPermissionPermit {
	return &SetCanSetUsingAsCollateralPermissionPermit{
		Spoke:     spoke,
		Delegator: delegator,
		Delegatee: delegatee,
		Status:    status,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *SetCanSetUsingAsCollateralPermissionPermit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if p.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if p.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Delegator signs for p under domain.
func (p *SetCanSetUsingAsCollateralPermissionPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermit: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermit: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":     p.Spoke,
		"delegator": p.Delegator,
		"delegatee": p.Delegatee,
		"status":    p.Status,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "SetCanSetUsingAsCollateralPermissionPermit", setCanSetUsingAsCollateralPermissionPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermit: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SetCanSetUsingAsCollateralPermissionPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermit: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermissionPermit: sign: %w", err)
	}

	return sig, nil
}

// setCanUpdateUserRiskPremiumPermissionPermitTypes matches SetCanUpdateUserRiskPremiumPermissionPermit's typehash.
var setCanUpdateUserRiskPremiumPermissionPermitTypes = eip712.NewTypes("SetCanUpdateUserRiskPremiumPermissionPermit",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("delegator", abi.Address.String()),
	eip712.NewField("delegatee", abi.Address.String()),
	eip712.NewField("status", abi.Bool.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// SetCanUpdateUserRiskPremiumPermissionPermit is IConfigPositionManager.SetCanUpdateUserRiskPremiumPermissionPermit, granting or revoking Delegatee's risk premium permission over Delegator.
type SetCanUpdateUserRiskPremiumPermissionPermit struct {
	Spoke     *types.Address
	Delegator *types.Address
	Delegatee *types.Address
	Status    bool
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, delegator, delegatee *types.Address, status bool, nonce, deadline *big.Int) *SetCanUpdateUserRiskPremiumPermissionPermit {
	return &SetCanUpdateUserRiskPremiumPermissionPermit{
		Spoke:     spoke,
		Delegator: delegator,
		Delegatee: delegatee,
		Status:    status,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *SetCanUpdateUserRiskPremiumPermissionPermit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if p.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if p.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Delegator signs for p under domain.
func (p *SetCanUpdateUserRiskPremiumPermissionPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermit: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermit: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":     p.Spoke,
		"delegator": p.Delegator,
		"delegatee": p.Delegatee,
		"status":    p.Status,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "SetCanUpdateUserRiskPremiumPermissionPermit", setCanUpdateUserRiskPremiumPermissionPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermit: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SetCanUpdateUserRiskPremiumPermissionPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermit: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermissionPermit: sign: %w", err)
	}

	return sig, nil
}

// setCanUpdateUserDynamicConfigPermissionPermitTypes matches SetCanUpdateUserDynamicConfigPermissionPermit's typehash.
var setCanUpdateUserDynamicConfigPermissionPermitTypes = eip712.NewTypes("SetCanUpdateUserDynamicConfigPermissionPermit",
	eip712.NewField("spoke", abi.Address.String()),
	eip712.NewField("delegator", abi.Address.String()),
	eip712.NewField("delegatee", abi.Address.String()),
	eip712.NewField("status", abi.Bool.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// SetCanUpdateUserDynamicConfigPermissionPermit is IConfigPositionManager.SetCanUpdateUserDynamicConfigPermissionPermit, granting or revoking Delegatee's dynamic config permission over Delegator.
type SetCanUpdateUserDynamicConfigPermissionPermit struct {
	Spoke     *types.Address
	Delegator *types.Address
	Delegatee *types.Address
	Status    bool
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, delegator, delegatee *types.Address, status bool, nonce, deadline *big.Int) *SetCanUpdateUserDynamicConfigPermissionPermit {
	return &SetCanUpdateUserDynamicConfigPermissionPermit{
		Spoke:     spoke,
		Delegator: delegator,
		Delegatee: delegatee,
		Status:    status,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *SetCanUpdateUserDynamicConfigPermissionPermit) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if p.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if p.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if p.Delegatee == nil {
		return fmt.Errorf("%w: delegatee is nil", bind.ErrInvalidRequest)
	}

	if p.Delegatee.IsZero() {
		return fmt.Errorf("%w: delegatee is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Delegator signs for p under domain.
func (p *SetCanUpdateUserDynamicConfigPermissionPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermit: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermit: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"spoke":     p.Spoke,
		"delegator": p.Delegator,
		"delegatee": p.Delegatee,
		"status":    p.Status,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "SetCanUpdateUserDynamicConfigPermissionPermit", setCanUpdateUserDynamicConfigPermissionPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermit: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *SetCanUpdateUserDynamicConfigPermissionPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermit: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermissionPermit: sign: %w", err)
	}

	return sig, nil
}

// SetGlobalPermissionWithSigRequest is setGlobalPermissionWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SetGlobalPermissionWithSigRequest struct {
	Contract  *types.Address
	Params    *SetGlobalPermissionPermit
	Signature []byte
}

func NewSetGlobalPermissionWithSigRequest(contract *types.Address, params *SetGlobalPermissionPermit, signature []byte) *SetGlobalPermissionWithSigRequest {
	return &SetGlobalPermissionWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SetGlobalPermissionWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// SetCanSetUsingAsCollateralPermissionWithSigRequest is setCanSetUsingAsCollateralPermissionWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SetCanSetUsingAsCollateralPermissionWithSigRequest struct {
	Contract  *types.Address
	Params    *SetCanSetUsingAsCollateralPermissionPermit
	Signature []byte
}

func NewSetCanSetUsingAsCollateralPermissionWithSigRequest(contract *types.Address, params *SetCanSetUsingAsCollateralPermissionPermit, signature []byte) *SetCanSetUsingAsCollateralPermissionWithSigRequest {
	return &SetCanSetUsingAsCollateralPermissionWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SetCanSetUsingAsCollateralPermissionWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// SetCanUpdateUserRiskPremiumPermissionWithSigRequest is setCanUpdateUserRiskPremiumPermissionWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SetCanUpdateUserRiskPremiumPermissionWithSigRequest struct {
	Contract  *types.Address
	Params    *SetCanUpdateUserRiskPremiumPermissionPermit
	Signature []byte
}

func NewSetCanUpdateUserRiskPremiumPermissionWithSigRequest(contract *types.Address, params *SetCanUpdateUserRiskPremiumPermissionPermit, signature []byte) *SetCanUpdateUserRiskPremiumPermissionWithSigRequest {
	return &SetCanUpdateUserRiskPremiumPermissionWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SetCanUpdateUserRiskPremiumPermissionWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// SetCanUpdateUserDynamicConfigPermissionWithSigRequest is setCanUpdateUserDynamicConfigPermissionWithSig(params, signature)'s input on Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type SetCanUpdateUserDynamicConfigPermissionWithSigRequest struct {
	Contract  *types.Address
	Params    *SetCanUpdateUserDynamicConfigPermissionPermit
	Signature []byte
}

func NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(contract *types.Address, params *SetCanUpdateUserDynamicConfigPermissionPermit, signature []byte) *SetCanUpdateUserDynamicConfigPermissionWithSigRequest {
	return &SetCanUpdateUserDynamicConfigPermissionWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *SetCanUpdateUserDynamicConfigPermissionWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}
