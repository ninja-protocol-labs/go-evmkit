package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IConfigPositionManager's user-facing surface.
var (
	getConfigPermissionsFn                         = abi.NewFunction("getConfigPermissions", abi.NewTypes(abi.Address, abi.Address, abi.Address), abi.NewTypes(abi.Tuple(abi.Bool, abi.Bool, abi.Bool)))
	setGlobalPermissionFn                          = abi.NewFunction("setGlobalPermission", abi.NewTypes(abi.Address, abi.Address, abi.Bool), nil)
	setCanSetUsingAsCollateralPermissionFn         = abi.NewFunction("setCanSetUsingAsCollateralPermission", abi.NewTypes(abi.Address, abi.Address, abi.Bool), nil)
	setCanUpdateUserRiskPremiumPermissionFn        = abi.NewFunction("setCanUpdateUserRiskPremiumPermission", abi.NewTypes(abi.Address, abi.Address, abi.Bool), nil)
	setCanUpdateUserDynamicConfigPermissionFn      = abi.NewFunction("setCanUpdateUserDynamicConfigPermission", abi.NewTypes(abi.Address, abi.Address, abi.Bool), nil)
	renounceGlobalPermissionFn                     = abi.NewFunction("renounceGlobalPermission", abi.NewTypes(abi.Address, abi.Address), nil)
	renounceCanUpdateUsingAsCollateralPermissionFn = abi.NewFunction("renounceCanUpdateUsingAsCollateralPermission", abi.NewTypes(abi.Address, abi.Address), nil)
	renounceCanUpdateUserRiskPremiumPermissionFn   = abi.NewFunction("renounceCanUpdateUserRiskPremiumPermission", abi.NewTypes(abi.Address, abi.Address), nil)
	renounceCanUpdateUserDynamicConfigPermissionFn = abi.NewFunction("renounceCanUpdateUserDynamicConfigPermission", abi.NewTypes(abi.Address, abi.Address), nil)
	setUsingAsCollateralOnBehalfOfFn               = abi.NewFunction("setUsingAsCollateralOnBehalfOf", abi.NewTypes(abi.Address, abi.Uint256, abi.Bool, abi.Address), nil)
	updateUserRiskPremiumOnBehalfOfFn              = abi.NewFunction("updateUserRiskPremiumOnBehalfOf", abi.NewTypes(abi.Address, abi.Address), nil)
	updateUserDynamicConfigOnBehalfOfFn            = abi.NewFunction("updateUserDynamicConfigOnBehalfOf", abi.NewTypes(abi.Address, abi.Address), nil)
)

// Events from IConfigPositionManager.
var (
	updateConfigPermissionsEvent = abi.NewEvent("UpdateConfigPermissions", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint8},
		{Type: abi.Uint8},
	}, false)
	setUsingAsCollateralOnBehalfOfEvent = abi.NewEvent("SetUsingAsCollateralOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Bool},
	}, false)
	updateUserRiskPremiumOnBehalfOfEvent = abi.NewEvent("UpdateUserRiskPremiumOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	updateUserDynamicConfigOnBehalfOfEvent = abi.NewEvent("UpdateUserDynamicConfigOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
)

// EncodeConfigPermissions returns the calldata for getConfigPermissions(spoke, delegatee, onBehalfOf).
func EncodeConfigPermissions(spoke, delegatee, onBehalfOf *types.Address) ([]byte, error) {
	data, err := getConfigPermissionsFn.EncodeCall(spoke, delegatee, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeConfigPermissions: %w", err)
	}
	return data, nil
}

// DecodeConfigPermissions decodes the ConfigPermissionValues getConfigPermissions returns.
func DecodeConfigPermissions(data []byte) (*ConfigPermissions, error) {
	fields, err := getConfigPermissionsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeConfigPermissions: %w", err)
	}
	if len(fields) != 3 {
		return nil, fmt.Errorf("aavev4: decodeConfigPermissions: expected 3 fields, got %d", len(fields))
	}

	canSetUsingAsCollateral, ok := fields[0].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeConfigPermissions: unexpected decoded type for canSetUsingAsCollateral: %T", fields[0])
	}
	canUpdateUserRiskPremium, ok := fields[1].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeConfigPermissions: unexpected decoded type for canUpdateUserRiskPremium: %T", fields[1])
	}
	canUpdateUserDynamicConfig, ok := fields[2].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeConfigPermissions: unexpected decoded type for canUpdateUserDynamicConfig: %T", fields[2])
	}

	return NewConfigPermissions(canSetUsingAsCollateral, canUpdateUserRiskPremium, canUpdateUserDynamicConfig), nil
}

// EncodeSetGlobalPermission returns the calldata for setGlobalPermission(spoke, delegatee, status).
func EncodeSetGlobalPermission(spoke, delegatee *types.Address, status bool) ([]byte, error) {
	data, err := setGlobalPermissionFn.EncodeCall(spoke, delegatee, status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetGlobalPermission: %w", err)
	}
	return data, nil
}

// EncodeSetCanSetUsingAsCollateralPermission returns the calldata for setCanSetUsingAsCollateralPermission(spoke, delegatee, status).
func EncodeSetCanSetUsingAsCollateralPermission(spoke, delegatee *types.Address, status bool) ([]byte, error) {
	data, err := setCanSetUsingAsCollateralPermissionFn.EncodeCall(spoke, delegatee, status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanSetUsingAsCollateralPermission: %w", err)
	}
	return data, nil
}

// EncodeSetCanUpdateUserRiskPremiumPermission returns the calldata for setCanUpdateUserRiskPremiumPermission(spoke, delegatee, status).
func EncodeSetCanUpdateUserRiskPremiumPermission(spoke, delegatee *types.Address, status bool) ([]byte, error) {
	data, err := setCanUpdateUserRiskPremiumPermissionFn.EncodeCall(spoke, delegatee, status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanUpdateUserRiskPremiumPermission: %w", err)
	}
	return data, nil
}

// EncodeSetCanUpdateUserDynamicConfigPermission returns the calldata for setCanUpdateUserDynamicConfigPermission(spoke, delegatee, status).
func EncodeSetCanUpdateUserDynamicConfigPermission(spoke, delegatee *types.Address, status bool) ([]byte, error) {
	data, err := setCanUpdateUserDynamicConfigPermissionFn.EncodeCall(spoke, delegatee, status)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanUpdateUserDynamicConfigPermission: %w", err)
	}
	return data, nil
}

// EncodeRenounceGlobalPermission returns the calldata for renounceGlobalPermission(spoke, delegator).
func EncodeRenounceGlobalPermission(spoke, delegator *types.Address) ([]byte, error) {
	data, err := renounceGlobalPermissionFn.EncodeCall(spoke, delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceGlobalPermission: %w", err)
	}
	return data, nil
}

// EncodeRenounceCanUpdateUsingAsCollateralPermission returns the calldata for renounceCanUpdateUsingAsCollateralPermission(spoke, delegator).
func EncodeRenounceCanUpdateUsingAsCollateralPermission(spoke, delegator *types.Address) ([]byte, error) {
	data, err := renounceCanUpdateUsingAsCollateralPermissionFn.EncodeCall(spoke, delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceCanUpdateUsingAsCollateralPermission: %w", err)
	}
	return data, nil
}

// EncodeRenounceCanUpdateUserRiskPremiumPermission returns the calldata for renounceCanUpdateUserRiskPremiumPermission(spoke, delegator).
func EncodeRenounceCanUpdateUserRiskPremiumPermission(spoke, delegator *types.Address) ([]byte, error) {
	data, err := renounceCanUpdateUserRiskPremiumPermissionFn.EncodeCall(spoke, delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceCanUpdateUserRiskPremiumPermission: %w", err)
	}
	return data, nil
}

// EncodeRenounceCanUpdateUserDynamicConfigPermission returns the calldata for renounceCanUpdateUserDynamicConfigPermission(spoke, delegator).
func EncodeRenounceCanUpdateUserDynamicConfigPermission(spoke, delegator *types.Address) ([]byte, error) {
	data, err := renounceCanUpdateUserDynamicConfigPermissionFn.EncodeCall(spoke, delegator)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceCanUpdateUserDynamicConfigPermission: %w", err)
	}
	return data, nil
}

// EncodeSetUsingAsCollateralOnBehalfOf returns the calldata for setUsingAsCollateralOnBehalfOf(spoke, reserveId, usingAsCollateral, onBehalfOf).
func EncodeSetUsingAsCollateralOnBehalfOf(spoke *types.Address, reserveID *big.Int, usingAsCollateral bool, onBehalfOf *types.Address) ([]byte, error) {
	data, err := setUsingAsCollateralOnBehalfOfFn.EncodeCall(spoke, reserveID, usingAsCollateral, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetUsingAsCollateralOnBehalfOf: %w", err)
	}
	return data, nil
}

// EncodeUpdateUserRiskPremiumOnBehalfOf returns the calldata for updateUserRiskPremiumOnBehalfOf(spoke, onBehalfOf).
func EncodeUpdateUserRiskPremiumOnBehalfOf(spoke, onBehalfOf *types.Address) ([]byte, error) {
	data, err := updateUserRiskPremiumOnBehalfOfFn.EncodeCall(spoke, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeUpdateUserRiskPremiumOnBehalfOf: %w", err)
	}
	return data, nil
}

// EncodeUpdateUserDynamicConfigOnBehalfOf returns the calldata for updateUserDynamicConfigOnBehalfOf(spoke, onBehalfOf).
func EncodeUpdateUserDynamicConfigOnBehalfOf(spoke, onBehalfOf *types.Address) ([]byte, error) {
	data, err := updateUserDynamicConfigOnBehalfOfFn.EncodeCall(spoke, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeUpdateUserDynamicConfigOnBehalfOf: %w", err)
	}
	return data, nil
}

// Function signatures from IConfigPositionManager's EIP-712 surface.
var (
	setGlobalPermissionWithSigFn                            = abi.NewFunction("setGlobalPermissionWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	setCanSetUsingAsCollateralPermissionWithSigFn           = abi.NewFunction("setCanSetUsingAsCollateralPermissionWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	setCanUpdateUserRiskPremiumPermissionWithSigFn          = abi.NewFunction("setCanUpdateUserRiskPremiumPermissionWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	setCanUpdateUserDynamicConfigPermissionWithSigFn        = abi.NewFunction("setCanUpdateUserDynamicConfigPermissionWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	setGlobalPermissionPermitTypehashFn                     = abi.NewFunction("SET_GLOBAL_PERMISSION_PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	setCanSetUsingAsCollateralPermissionPermitTypehashFn    = abi.NewFunction("SET_CAN_SET_USING_AS_COLLATERAL_PERMISSION_PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	setCanUpdateUserRiskPremiumPermissionPermitTypehashFn   = abi.NewFunction("SET_CAN_UPDATE_USER_RISK_PREMIUM_PERMISSION_PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	setCanUpdateUserDynamicConfigPermissionPermitTypehashFn = abi.NewFunction("SET_CAN_UPDATE_USER_DYNAMIC_CONFIG_PERMISSION_PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
)

// EncodeSetGlobalPermissionWithSig returns the calldata for setGlobalPermissionWithSig(params, signature).
func EncodeSetGlobalPermissionWithSig(params *SetGlobalPermissionPermit, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSetGlobalPermissionWithSig: params are nil")
	}

	data, err := setGlobalPermissionWithSigFn.EncodeCall([]any{params.Spoke, params.Delegator, params.Delegatee, params.Status, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetGlobalPermissionWithSig: %w", err)
	}
	return data, nil
}

// EncodeSetCanSetUsingAsCollateralPermissionWithSig returns the calldata for setCanSetUsingAsCollateralPermissionWithSig(params, signature).
func EncodeSetCanSetUsingAsCollateralPermissionWithSig(params *SetCanSetUsingAsCollateralPermissionPermit, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanSetUsingAsCollateralPermissionWithSig: params are nil")
	}

	data, err := setCanSetUsingAsCollateralPermissionWithSigFn.EncodeCall([]any{params.Spoke, params.Delegator, params.Delegatee, params.Status, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanSetUsingAsCollateralPermissionWithSig: %w", err)
	}
	return data, nil
}

// EncodeSetCanUpdateUserRiskPremiumPermissionWithSig returns the calldata for setCanUpdateUserRiskPremiumPermissionWithSig(params, signature).
func EncodeSetCanUpdateUserRiskPremiumPermissionWithSig(params *SetCanUpdateUserRiskPremiumPermissionPermit, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanUpdateUserRiskPremiumPermissionWithSig: params are nil")
	}

	data, err := setCanUpdateUserRiskPremiumPermissionWithSigFn.EncodeCall([]any{params.Spoke, params.Delegator, params.Delegatee, params.Status, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanUpdateUserRiskPremiumPermissionWithSig: %w", err)
	}
	return data, nil
}

// EncodeSetCanUpdateUserDynamicConfigPermissionWithSig returns the calldata for setCanUpdateUserDynamicConfigPermissionWithSig(params, signature).
func EncodeSetCanUpdateUserDynamicConfigPermissionWithSig(params *SetCanUpdateUserDynamicConfigPermissionPermit, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanUpdateUserDynamicConfigPermissionWithSig: params are nil")
	}

	data, err := setCanUpdateUserDynamicConfigPermissionWithSigFn.EncodeCall([]any{params.Spoke, params.Delegator, params.Delegatee, params.Status, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetCanUpdateUserDynamicConfigPermissionWithSig: %w", err)
	}
	return data, nil
}

// EncodeSetGlobalPermissionPermitTypehash returns the calldata for SET_GLOBAL_PERMISSION_PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSetGlobalPermissionPermitTypehash() []byte {
	return setGlobalPermissionPermitTypehashFn.SelectorBytes()
}

// EncodeSetCanSetUsingAsCollateralPermissionPermitTypehash returns the calldata for SET_CAN_SET_USING_AS_COLLATERAL_PERMISSION_PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSetCanSetUsingAsCollateralPermissionPermitTypehash() []byte {
	return setCanSetUsingAsCollateralPermissionPermitTypehashFn.SelectorBytes()
}

// EncodeSetCanUpdateUserRiskPremiumPermissionPermitTypehash returns the calldata for SET_CAN_UPDATE_USER_RISK_PREMIUM_PERMISSION_PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSetCanUpdateUserRiskPremiumPermissionPermitTypehash() []byte {
	return setCanUpdateUserRiskPremiumPermissionPermitTypehashFn.SelectorBytes()
}

// EncodeSetCanUpdateUserDynamicConfigPermissionPermitTypehash returns the calldata for SET_CAN_UPDATE_USER_DYNAMIC_CONFIG_PERMISSION_PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSetCanUpdateUserDynamicConfigPermissionPermitTypehash() []byte {
	return setCanUpdateUserDynamicConfigPermissionPermitTypehashFn.SelectorBytes()
}
