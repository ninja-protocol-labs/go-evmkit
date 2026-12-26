package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IConfigPositionManagerWriter = (*ConfigPositionManagerWriter)(nil)

// IConfigPositionManagerWriter sends IConfigPositionManager's permission and onBehalfOf calls, where the onBehalfOf calls need the Config approved as onBehalfOf's position manager.
type IConfigPositionManagerWriter interface {
	SetGlobalPermission(ctx context.Context, opts *bind.TransactOptions, req *SetGlobalPermissionRequest) (core.Transaction, error)
	SetCanSetUsingAsCollateralPermission(ctx context.Context, opts *bind.TransactOptions, req *SetCanSetUsingAsCollateralPermissionRequest) (core.Transaction, error)
	SetCanUpdateUserRiskPremiumPermission(ctx context.Context, opts *bind.TransactOptions, req *SetCanUpdateUserRiskPremiumPermissionRequest) (core.Transaction, error)
	SetCanUpdateUserDynamicConfigPermission(ctx context.Context, opts *bind.TransactOptions, req *SetCanUpdateUserDynamicConfigPermissionRequest) (core.Transaction, error)
	RenounceGlobalPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceGlobalPermissionRequest) (core.Transaction, error)
	RenounceCanUpdateUsingAsCollateralPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceCanUpdateUsingAsCollateralPermissionRequest) (core.Transaction, error)
	RenounceCanUpdateUserRiskPremiumPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceCanUpdateUserRiskPremiumPermissionRequest) (core.Transaction, error)
	RenounceCanUpdateUserDynamicConfigPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceCanUpdateUserDynamicConfigPermissionRequest) (core.Transaction, error)
	SetUsingAsCollateralOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUsingAsCollateralOnBehalfOfRequest) (core.Transaction, error)
	UpdateUserRiskPremiumOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserRiskPremiumOnBehalfOfRequest) (core.Transaction, error)
	UpdateUserDynamicConfigOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserDynamicConfigOnBehalfOfRequest) (core.Transaction, error)
}

// ConfigPositionManagerWriter signs and sends ConfigPositionManager transactions over a Client.
type ConfigPositionManagerWriter struct {
	c rpc.Client
}

func NewConfigPositionManagerWriter(c rpc.Client) *ConfigPositionManagerWriter {
	return &ConfigPositionManagerWriter{
		c: c,
	}
}

// SetGlobalPermission grants or revokes req.Delegatee's three permissions at once for opts.Signer on req.Spoke.
func (w *ConfigPositionManagerWriter) SetGlobalPermission(ctx context.Context, opts *bind.TransactOptions, req *SetGlobalPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setGlobalPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetGlobalPermission(req.Spoke, req.Delegatee, req.Status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setGlobalPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setGlobalPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetCanSetUsingAsCollateralPermission grants or revokes req.Delegatee's permission to toggle collateral for opts.Signer on req.Spoke.
func (w *ConfigPositionManagerWriter) SetCanSetUsingAsCollateralPermission(ctx context.Context, opts *bind.TransactOptions, req *SetCanSetUsingAsCollateralPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetCanSetUsingAsCollateralPermission(req.Spoke, req.Delegatee, req.Status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setCanSetUsingAsCollateralPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetCanUpdateUserRiskPremiumPermission grants or revokes req.Delegatee's permission to refresh the risk premium for opts.Signer on req.Spoke.
func (w *ConfigPositionManagerWriter) SetCanUpdateUserRiskPremiumPermission(ctx context.Context, opts *bind.TransactOptions, req *SetCanUpdateUserRiskPremiumPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetCanUpdateUserRiskPremiumPermission(req.Spoke, req.Delegatee, req.Status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setCanUpdateUserRiskPremiumPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetCanUpdateUserDynamicConfigPermission grants or revokes req.Delegatee's permission to refresh the dynamic config for opts.Signer on req.Spoke.
func (w *ConfigPositionManagerWriter) SetCanUpdateUserDynamicConfigPermission(ctx context.Context, opts *bind.TransactOptions, req *SetCanUpdateUserDynamicConfigPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetCanUpdateUserDynamicConfigPermission(req.Spoke, req.Delegatee, req.Status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setCanUpdateUserDynamicConfigPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceGlobalPermission drops opts.Signer's three permissions from req.Delegator on req.Spoke.
func (w *ConfigPositionManagerWriter) RenounceGlobalPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceGlobalPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceGlobalPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceGlobalPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceGlobalPermission(req.Spoke, req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceGlobalPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceGlobalPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceCanUpdateUsingAsCollateralPermission drops opts.Signer's permission to toggle collateral from req.Delegator on req.Spoke.
func (w *ConfigPositionManagerWriter) RenounceCanUpdateUsingAsCollateralPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceCanUpdateUsingAsCollateralPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUsingAsCollateralPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUsingAsCollateralPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceCanUpdateUsingAsCollateralPermission(req.Spoke, req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUsingAsCollateralPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceCanUpdateUsingAsCollateralPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceCanUpdateUserRiskPremiumPermission drops opts.Signer's permission to refresh the risk premium from req.Delegator on req.Spoke.
func (w *ConfigPositionManagerWriter) RenounceCanUpdateUserRiskPremiumPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceCanUpdateUserRiskPremiumPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUserRiskPremiumPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUserRiskPremiumPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceCanUpdateUserRiskPremiumPermission(req.Spoke, req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUserRiskPremiumPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceCanUpdateUserRiskPremiumPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenounceCanUpdateUserDynamicConfigPermission drops opts.Signer's permission to refresh the dynamic config from req.Delegator on req.Spoke.
func (w *ConfigPositionManagerWriter) RenounceCanUpdateUserDynamicConfigPermission(ctx context.Context, opts *bind.TransactOptions, req *RenounceCanUpdateUserDynamicConfigPermissionRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUserDynamicConfigPermission: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUserDynamicConfigPermission: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRenounceCanUpdateUserDynamicConfigPermission(req.Spoke, req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: renounceCanUpdateUserDynamicConfigPermission: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: renounceCanUpdateUserDynamicConfigPermission: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetUsingAsCollateralOnBehalfOf turns req.OnBehalfOf's collateral flag on req.Spoke to req.UsingAsCollateral and still emits when it already matches.
func (w *ConfigPositionManagerWriter) SetUsingAsCollateralOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *SetUsingAsCollateralOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetUsingAsCollateralOnBehalfOf(req.Spoke, req.ReserveID, req.UsingAsCollateral, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: setUsingAsCollateralOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: setUsingAsCollateralOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpdateUserRiskPremiumOnBehalfOf refreshes req.OnBehalfOf's risk premium on req.Spoke.
func (w *ConfigPositionManagerWriter) UpdateUserRiskPremiumOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserRiskPremiumOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUpdateUserRiskPremiumOnBehalfOf(req.Spoke, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserRiskPremiumOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: updateUserRiskPremiumOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// UpdateUserDynamicConfigOnBehalfOf moves req.OnBehalfOf's positions on req.Spoke to the latest dynamic reserve configs.
func (w *ConfigPositionManagerWriter) UpdateUserDynamicConfigOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *UpdateUserDynamicConfigOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUpdateUserDynamicConfigOnBehalfOf(req.Spoke, req.OnBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: updateUserDynamicConfigOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("aavev4: updateUserDynamicConfigOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}
