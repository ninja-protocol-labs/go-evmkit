package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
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

func TestConfigPermitDomainTypehashesAndDigests(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xb1d))
	require.NoError(t, err)
	domain := NewConfigPositionManagerDomain(big.NewInt(43114), types.MustNewAddressFromHex("0x50BE00C5EbF6CC230B8970f4205Cd0B5A70EaEB1"))
	sep, err := eip712.DomainSeparator(domain)
	require.NoError(t, err)
	require.Equal(t, "0xac78fc64d91d16b83baeacf38a4c6589b7b5dfe197a81e39ed863333d840c833", sep.String())

	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	delegator := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	delegatee := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)

	for _, tc := range []struct {
		name     string
		types    eip712.Types
		primary  string
		typehash string
		hash     func() (*types.Hash, error)
		sign     func() (*types.Signature, error)
		digest   string
		sig      string
	}{
		{"global", setGlobalPermissionPermitTypes, "SetGlobalPermissionPermit", "0x299f4d5a5eae147b6a362cf3fa36b918afed95d6cc1674d468aa1ba1f75f9313", func() (*types.Hash, error) {
			return NewSetGlobalPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewSetGlobalPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Sign(domain, key)
		}, "0x23b1a23f645289ad5cfd7a6c94949c4a50f71a517faf48e1db6de140dd864956", "0x063425dd5d5b85b1126a21e8dc6ef6703c8469f0b5216bad252e73cddb9cfa04464c4ba79c865609e87fb09a429b0eb628765b7d6b904f524db68f72f1860fae1b"},
		{"collateral", setCanSetUsingAsCollateralPermissionPermitTypes, "SetCanSetUsingAsCollateralPermissionPermit", "0xf91d20e8b46551cc1f73f5de65a9636c103bf0c6bdcf78bae18e7e31917bbd3a", func() (*types.Hash, error) {
			return NewSetCanSetUsingAsCollateralPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewSetCanSetUsingAsCollateralPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Sign(domain, key)
		}, "0x49e1faa217754e3e561a0d1560a17912313f8c5c5c9cb7e5f43723b3841f6ea7", "0x64186de786e8cf275b186f51136a363e39dab32c6bf81c3c3ebbfae4d28f4f1913b05d0e6bfc2cad28a47b27fde2bf7b3910c521787cc286f83a454a951435301c"},
		{"riskPremium", setCanUpdateUserRiskPremiumPermissionPermitTypes, "SetCanUpdateUserRiskPremiumPermissionPermit", "0xa9be2c91fce8dae5daef47eb13dddcc78011c3146f9e066896a58fa093b6fbe6", func() (*types.Hash, error) {
			return NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Sign(domain, key)
		}, "0xa80622a73a6ffe94221805c667af4edb7b360588c0206a81449b36eb7de3054c", "0x53b526225bc793bc2ece8ce63ac21447ee867d8a6c76ceb25fa3c2db232886d47afc5264d1345343523bce62af2ffd2f2aca213789315b8bd9b6a2aec3e297291b"},
		{"dynamicConfig", setCanUpdateUserDynamicConfigPermissionPermitTypes, "SetCanUpdateUserDynamicConfigPermissionPermit", "0x0e3c243284d61e86328d1f15e6b7e5a0f56e428e94005a97dc033c4a5809ac3f", func() (*types.Hash, error) {
			return NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Hash(domain)
		}, func() (*types.Signature, error) {
			return NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Sign(domain, key)
		}, "0xf212cc786ba5e3a59264389e8600a12ce8d6cf4b21c7a738457bd2d0412afe0d", "0x76a0adb7b72188bec0088140bd74a6a27be4d50685a1e6278695f05aa750727460982521bb162ec89896d56ad105514d06b81d1a8b8a6e98495639fcf82028031c"},
	} {
		require.Equal(t, tc.typehash, tc.types.TypeHash(tc.primary).String(), tc.name)
		digest, err := tc.hash()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.digest, digest.String(), tc.name)
		sig, err := tc.sign()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.sig, encoding.Hex.EncodePrefixed(sig.LegacyBytes()), tc.name)
	}

	_, err = NewSetGlobalPermissionPermit(spoke, delegator, delegatee, true, nonce, deadline).Hash(nil)
	require.EqualError(t, err, "aavev4: setGlobalPermissionPermit: hash: invalid request: domain is nil")
}

func TestConfigPermitsAndRequestsValidate(t *testing.T) {
	config := types.MustNewAddressFromHex("0x51305839CE822a7b4b12AA7D86eA7005052d575c")
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	zero := types.NewAddressFromBytes(nil)
	one := big.NewInt(1)
	sig := []byte{1}

	require.NoError(t, NewSetGlobalPermissionWithSigRequest(config, NewSetGlobalPermissionPermit(spoke, user, user, false, one, one), sig).Validate())
	require.NoError(t, NewSetCanSetUsingAsCollateralPermissionWithSigRequest(config, NewSetCanSetUsingAsCollateralPermissionPermit(spoke, user, user, true, one, one), sig).Validate())
	require.NoError(t, NewSetCanUpdateUserRiskPremiumPermissionWithSigRequest(config, NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, user, true, one, one), sig).Validate())
	require.NoError(t, NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(config, NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, user, true, one, one), sig).Validate())

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"nil permit", (*SetGlobalPermissionPermit)(nil).Validate(), "invalid request: params are nil"},
		{"nil delegator", NewSetCanSetUsingAsCollateralPermissionPermit(spoke, nil, user, true, one, one).Validate(), "invalid request: delegator is nil"},
		{"zero delegatee", NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, zero, true, one, one).Validate(), "invalid request: delegatee is the zero address"},
		{"nil nonce", NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, user, true, nil, one).Validate(), "invalid request: nonce is nil"},
		{"nil contract", NewSetGlobalPermissionWithSigRequest(nil, NewSetGlobalPermissionPermit(spoke, user, user, true, one, one), sig).Validate(), "invalid request: contract is nil"},
		{"nil params", NewSetCanSetUsingAsCollateralPermissionWithSigRequest(config, nil, sig).Validate(), "invalid request: params are nil"},
		{"empty signature", NewSetCanUpdateUserDynamicConfigPermissionWithSigRequest(config, NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, user, true, one, one), []byte{}).Validate(), "invalid request: signature is empty"},
	} {
		require.ErrorIs(t, tc.err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, tc.err, tc.want, tc.name)
	}
}
