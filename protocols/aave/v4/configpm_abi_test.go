package v4

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestConfigFunctionSelectors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"getConfigPermissionsFn", getConfigPermissionsFn, "0x362bbefa"},
		{"setGlobalPermissionFn", setGlobalPermissionFn, "0xdaa52454"},
		{"setCanSetUsingAsCollateralPermissionFn", setCanSetUsingAsCollateralPermissionFn, "0x39956ce7"},
		{"setCanUpdateUserRiskPremiumPermissionFn", setCanUpdateUserRiskPremiumPermissionFn, "0x83aab1a7"},
		{"setCanUpdateUserDynamicConfigPermissionFn", setCanUpdateUserDynamicConfigPermissionFn, "0xb0eb2cc7"},
		{"renounceGlobalPermissionFn", renounceGlobalPermissionFn, "0x33f451f5"},
		{"renounceCanUpdateUsingAsCollateralPermissionFn", renounceCanUpdateUsingAsCollateralPermissionFn, "0x14047079"},
		{"renounceCanUpdateUserRiskPremiumPermissionFn", renounceCanUpdateUserRiskPremiumPermissionFn, "0x98f370a2"},
		{"renounceCanUpdateUserDynamicConfigPermissionFn", renounceCanUpdateUserDynamicConfigPermissionFn, "0x5e656097"},
		{"setUsingAsCollateralOnBehalfOfFn", setUsingAsCollateralOnBehalfOfFn, "0xf0e302b1"},
		{"updateUserRiskPremiumOnBehalfOfFn", updateUserRiskPremiumOnBehalfOfFn, "0x35a8aa81"},
		{"updateUserDynamicConfigOnBehalfOfFn", updateUserDynamicConfigOnBehalfOfFn, "0xf65af4e2"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
}

func TestConfigCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	spokeWord := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485"
	userWord := "000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52"
	trueWord := "0000000000000000000000000000000000000000000000000000000000000001"
	falseWord := "0000000000000000000000000000000000000000000000000000000000000000"

	get, err := EncodeConfigPermissions(spoke, user, user)
	require.NoError(t, err)
	require.Equal(t, "0x362bbefa"+spokeWord+userWord+userWord, encoding.Hex.EncodePrefixed(get))

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *types.Address, bool) ([]byte, error)
		sel    string
	}{
		{"setGlobalPermission", EncodeSetGlobalPermission, "0xdaa52454"},
		{"setCanSetUsingAsCollateralPermission", EncodeSetCanSetUsingAsCollateralPermission, "0x39956ce7"},
		{"setCanUpdateUserRiskPremiumPermission", EncodeSetCanUpdateUserRiskPremiumPermission, "0x83aab1a7"},
		{"setCanUpdateUserDynamicConfigPermission", EncodeSetCanUpdateUserDynamicConfigPermission, "0xb0eb2cc7"},
	} {
		data, err := tc.encode(spoke, user, true)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.sel+spokeWord+userWord+trueWord, encoding.Hex.EncodePrefixed(data), tc.name)
		data, err = tc.encode(spoke, user, false)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.sel+spokeWord+userWord+falseWord, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	for _, tc := range []struct {
		name   string
		encode func(*types.Address, *types.Address) ([]byte, error)
		sel    string
	}{
		{"renounceGlobalPermission", EncodeRenounceGlobalPermission, "0x33f451f5"},
		{"renounceCanUpdateUsingAsCollateralPermission", EncodeRenounceCanUpdateUsingAsCollateralPermission, "0x14047079"},
		{"renounceCanUpdateUserRiskPremiumPermission", EncodeRenounceCanUpdateUserRiskPremiumPermission, "0x98f370a2"},
		{"renounceCanUpdateUserDynamicConfigPermission", EncodeRenounceCanUpdateUserDynamicConfigPermission, "0x5e656097"},
		{"updateUserRiskPremiumOnBehalfOf", EncodeUpdateUserRiskPremiumOnBehalfOf, "0x35a8aa81"},
		{"updateUserDynamicConfigOnBehalfOf", EncodeUpdateUserDynamicConfigOnBehalfOf, "0xf65af4e2"},
	} {
		data, err := tc.encode(spoke, user)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.sel+spokeWord+userWord, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	data, err := EncodeSetUsingAsCollateralOnBehalfOf(spoke, big.NewInt(7), true, user)
	require.NoError(t, err)
	require.Equal(t, "0xf0e302b1"+spokeWord+"0000000000000000000000000000000000000000000000000000000000000007"+trueWord+userWord, encoding.Hex.EncodePrefixed(data))
	_, err = EncodeSetUsingAsCollateralOnBehalfOf(spoke, big.NewInt(-1), true, user)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeSetUsingAsCollateralOnBehalfOf: ")
}

func TestConfigDecodePermissions(t *testing.T) {
	for _, tc := range []struct {
		a, b, c bool
	}{
		{false, false, false},
		{true, false, false},
		{false, true, true},
		{true, true, true},
	} {
		data, err := abi.Pack(abi.NewTypes(abi.Bool, abi.Bool, abi.Bool), tc.a, tc.b, tc.c)
		require.NoError(t, err)
		out, err := DecodeConfigPermissions(data)
		require.NoError(t, err)
		require.True(t, NewConfigPermissions(tc.a, tc.b, tc.c).Equal(out))
	}

	_, err := DecodeConfigPermissions(make([]byte, 95))
	require.ErrorContains(t, err, "aavev4: decodeConfigPermissions: ")
	bad := make([]byte, 96)
	bad[31] = 2
	_, err = DecodeConfigPermissions(bad)
	require.ErrorContains(t, err, "aavev4: decodeConfigPermissions: ")
}

func TestConfigEventTopics(t *testing.T) {
	for _, tc := range []struct {
		name   string
		event  *abi.Event
		want   string
		topics int
	}{
		{"UpdateConfigPermissions", updateConfigPermissionsEvent, "0xd4fbec2a3b93ec0e6690b7c5381ef39de0f0c5351036191eb0627c2de95c39f1", 4},
		{"SetUsingAsCollateralOnBehalfOf", setUsingAsCollateralOnBehalfOfEvent, "0xf7803d8ee19f0fb4335c683f8fdcada17f94fbf222e1338b56225ef387d852bc", 4},
		{"UpdateUserRiskPremiumOnBehalfOf", updateUserRiskPremiumOnBehalfOfEvent, "0x69952cea6e303cc0fd27632ddcf6123201fa7545c7262d43b82b322b17b182b2", 4},
		{"UpdateUserDynamicConfigOnBehalfOf", updateUserDynamicConfigOnBehalfOfEvent, "0x449e95e7d4ed764b362ae5edce7d98301efe68a97a6d74e135982a72cce4d982", 4},
	} {
		topic, ok := tc.event.Topic0()
		require.True(t, ok, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic[:]), tc.name)
		require.Equal(t, tc.topics, tc.event.TopicCount(), tc.name)
	}
}
