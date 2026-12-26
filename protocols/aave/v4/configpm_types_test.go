package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConfigRequestsValidate(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	id := big.NewInt(7)

	require.NoError(t, NewGetConfigPermissionsRequest(config, spoke, user, user).Validate())
	require.EqualError(t, (*GetConfigPermissionsRequest)(nil).Validate(), "invalid request: request is nil")
	require.EqualError(t, NewGetConfigPermissionsRequest(zero, spoke, user, user).Validate(), "invalid request: contract is the zero address")
	require.EqualError(t, NewGetConfigPermissionsRequest(config, nil, user, user).Validate(), "invalid request: spoke is nil")
	require.EqualError(t, NewGetConfigPermissionsRequest(config, spoke, zero, user).Validate(), "invalid request: delegatee is the zero address")
	require.EqualError(t, NewGetConfigPermissionsRequest(config, spoke, user, nil).Validate(), "invalid request: onBehalfOf is nil")

	for name, build := range map[string]func(c, s, d *types.Address, status bool) interface{ Validate() error }{
		"setGlobalPermission": func(c, s, d *types.Address, status bool) interface{ Validate() error } {
			return NewSetGlobalPermissionRequest(c, s, d, status)
		},
		"setCanSetUsingAsCollateralPermission": func(c, s, d *types.Address, status bool) interface{ Validate() error } {
			return NewSetCanSetUsingAsCollateralPermissionRequest(c, s, d, status)
		},
		"setCanUpdateUserRiskPremiumPermission": func(c, s, d *types.Address, status bool) interface{ Validate() error } {
			return NewSetCanUpdateUserRiskPremiumPermissionRequest(c, s, d, status)
		},
		"setCanUpdateUserDynamicConfigPermission": func(c, s, d *types.Address, status bool) interface{ Validate() error } {
			return NewSetCanUpdateUserDynamicConfigPermissionRequest(c, s, d, status)
		},
	} {
		require.NoError(t, build(config, spoke, user, true).Validate(), name)
		require.NoError(t, build(config, spoke, user, false).Validate(), name)
		require.EqualError(t, build(nil, spoke, user, true).Validate(), "invalid request: contract is nil", name)
		require.EqualError(t, build(config, zero, user, true).Validate(), "invalid request: spoke is the zero address", name)
		require.EqualError(t, build(config, spoke, nil, true).Validate(), "invalid request: delegatee is nil", name)
		require.EqualError(t, build(config, spoke, zero, true).Validate(), "invalid request: delegatee is the zero address", name)
	}

	for name, build := range map[string]func(c, s, d *types.Address) interface{ Validate() error }{
		"renounceGlobalPermission": func(c, s, d *types.Address) interface{ Validate() error } {
			return NewRenounceGlobalPermissionRequest(c, s, d)
		},
		"renounceCanUpdateUsingAsCollateralPermission": func(c, s, d *types.Address) interface{ Validate() error } {
			return NewRenounceCanUpdateUsingAsCollateralPermissionRequest(c, s, d)
		},
		"renounceCanUpdateUserRiskPremiumPermission": func(c, s, d *types.Address) interface{ Validate() error } {
			return NewRenounceCanUpdateUserRiskPremiumPermissionRequest(c, s, d)
		},
		"renounceCanUpdateUserDynamicConfigPermission": func(c, s, d *types.Address) interface{ Validate() error } {
			return NewRenounceCanUpdateUserDynamicConfigPermissionRequest(c, s, d)
		},
	} {
		require.NoError(t, build(config, spoke, user).Validate(), name)
		require.EqualError(t, build(zero, spoke, user).Validate(), "invalid request: contract is the zero address", name)
		require.EqualError(t, build(config, nil, user).Validate(), "invalid request: spoke is nil", name)
		require.EqualError(t, build(config, spoke, nil).Validate(), "invalid request: delegator is nil", name)
		require.EqualError(t, build(config, spoke, zero).Validate(), "invalid request: delegator is the zero address", name)
	}

	for name, build := range map[string]func(c, s, u *types.Address) interface{ Validate() error }{
		"updateUserRiskPremiumOnBehalfOf": func(c, s, u *types.Address) interface{ Validate() error } {
			return NewUpdateUserRiskPremiumOnBehalfOfRequest(c, s, u)
		},
		"updateUserDynamicConfigOnBehalfOf": func(c, s, u *types.Address) interface{ Validate() error } {
			return NewUpdateUserDynamicConfigOnBehalfOfRequest(c, s, u)
		},
	} {
		require.NoError(t, build(config, spoke, user).Validate(), name)
		require.EqualError(t, build(nil, spoke, user).Validate(), "invalid request: contract is nil", name)
		require.EqualError(t, build(config, zero, user).Validate(), "invalid request: spoke is the zero address", name)
		require.EqualError(t, build(config, spoke, zero).Validate(), "invalid request: onBehalfOf is the zero address", name)
	}

	require.NoError(t, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, id, true, user).Validate())
	require.NoError(t, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, id, false, user).Validate())
	require.EqualError(t, NewSetUsingAsCollateralOnBehalfOfRequest(config, nil, id, true, user).Validate(), "invalid request: spoke is nil")
	require.EqualError(t, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, nil, true, user).Validate(), "invalid request: reserveId is nil")
	require.EqualError(t, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, big.NewInt(-1), true, user).Validate(), "invalid request: reserveId is out of uint256 range")
	require.EqualError(t, NewSetUsingAsCollateralOnBehalfOfRequest(config, spoke, id, true, zero).Validate(), "invalid request: onBehalfOf is the zero address")

	for _, r := range []interface{ Validate() error }{
		(*SetGlobalPermissionRequest)(nil),
		(*SetCanSetUsingAsCollateralPermissionRequest)(nil),
		(*SetCanUpdateUserRiskPremiumPermissionRequest)(nil),
		(*SetCanUpdateUserDynamicConfigPermissionRequest)(nil),
		(*RenounceGlobalPermissionRequest)(nil),
		(*RenounceCanUpdateUsingAsCollateralPermissionRequest)(nil),
		(*RenounceCanUpdateUserRiskPremiumPermissionRequest)(nil),
		(*RenounceCanUpdateUserDynamicConfigPermissionRequest)(nil),
		(*SetUsingAsCollateralOnBehalfOfRequest)(nil),
		(*UpdateUserRiskPremiumOnBehalfOfRequest)(nil),
		(*UpdateUserDynamicConfigOnBehalfOfRequest)(nil),
	} {
		require.EqualError(t, r.Validate(), "invalid request: request is nil")
	}
}

func TestConfigPermissionsEqual(t *testing.T) {
	none := NewConfigPermissions(false, false, false)
	all := NewConfigPermissions(true, true, true)

	require.True(t, none.Equal(nil))
	require.True(t, (*ConfigPermissions)(nil).Equal(none))
	require.True(t, all.Equal(NewConfigPermissions(true, true, true)))
	require.False(t, all.Equal(none))
	require.False(t, all.Equal(nil))
	require.False(t, NewConfigPermissions(true, false, false).Equal(NewConfigPermissions(false, true, false)))
}
