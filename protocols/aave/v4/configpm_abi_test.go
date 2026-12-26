package v4

import (
	"math/big"
	"strings"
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

func TestConfigPermitSelectorsAndCalldata(t *testing.T) {
	spoke := types.MustNewAddressFromHex("0x94e7A5dCbE816e498b89aB752661904E2F56c485")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	delegatee := types.MustNewAddressFromHex("0x6E3B91A951DA9b515a5E98F0c7D210a697382e7F")
	nonce, err := PackKeyNonce(big.NewInt(5), 3)
	require.NoError(t, err)
	deadline := big.NewInt(1_800_000_000)
	sig, err := encoding.Hex.Decode("0x" + strings.Repeat("ab", 65))
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		fn   *abi.Function
		want string
	}{
		{"setGlobalPermissionWithSigFn", setGlobalPermissionWithSigFn, "0xf048fd38"},
		{"setCanSetUsingAsCollateralPermissionWithSigFn", setCanSetUsingAsCollateralPermissionWithSigFn, "0x92335e24"},
		{"setCanUpdateUserRiskPremiumPermissionWithSigFn", setCanUpdateUserRiskPremiumPermissionWithSigFn, "0x80f6cef4"},
		{"setCanUpdateUserDynamicConfigPermissionWithSigFn", setCanUpdateUserDynamicConfigPermissionWithSigFn, "0xa2fca77f"},
		{"setGlobalPermissionPermitTypehashFn", setGlobalPermissionPermitTypehashFn, "0xab45f528"},
		{"setCanSetUsingAsCollateralPermissionPermitTypehashFn", setCanSetUsingAsCollateralPermissionPermitTypehashFn, "0xc69c495e"},
		{"setCanUpdateUserRiskPremiumPermissionPermitTypehashFn", setCanUpdateUserRiskPremiumPermissionPermitTypehashFn, "0xb8c32556"},
		{"setCanUpdateUserDynamicConfigPermissionPermitTypehashFn", setCanUpdateUserDynamicConfigPermissionPermitTypehashFn, "0xb1dda8bf"},
	} {
		sel := tc.fn.Selector()
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(sel[:]), tc.name)
	}
	require.Equal(t, "0xab45f528", encoding.Hex.EncodePrefixed(EncodeSetGlobalPermissionPermitTypehash()))
	require.Equal(t, "0xc69c495e", encoding.Hex.EncodePrefixed(EncodeSetCanSetUsingAsCollateralPermissionPermitTypehash()))
	require.Equal(t, "0xb8c32556", encoding.Hex.EncodePrefixed(EncodeSetCanUpdateUserRiskPremiumPermissionPermitTypehash()))
	require.Equal(t, "0xb1dda8bf", encoding.Hex.EncodePrefixed(EncodeSetCanUpdateUserDynamicConfigPermissionPermitTypehash()))

	tail := "00000000000000000000000094e7a5dcbe816e498b89ab752661904e2f56c485" +
		"000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52" +
		"0000000000000000000000006e3b91a951da9b515a5e98f0c7d210a697382e7f" +
		"0000000000000000000000000000000000000000000000000000000000000001" +
		"0000000000000000000000000000000000000000000000050000000000000003" +
		"000000000000000000000000000000000000000000000000000000006b49d200" +
		"00000000000000000000000000000000000000000000000000000000000000e0" +
		"0000000000000000000000000000000000000000000000000000000000000041" +
		strings.Repeat("ab", 65) + strings.Repeat("00", 31)
	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		want   string
	}{
		{"setGlobalPermissionWithSig", func() ([]byte, error) {
			return EncodeSetGlobalPermissionWithSig(NewSetGlobalPermissionPermit(spoke, user, delegatee, true, nonce, deadline), sig)
		}, "0xf048fd38" + tail},
		{"setCanSetUsingAsCollateralPermissionWithSig", func() ([]byte, error) {
			return EncodeSetCanSetUsingAsCollateralPermissionWithSig(NewSetCanSetUsingAsCollateralPermissionPermit(spoke, user, delegatee, true, nonce, deadline), sig)
		}, "0x92335e24" + tail},
		{"setCanUpdateUserRiskPremiumPermissionWithSig", func() ([]byte, error) {
			return EncodeSetCanUpdateUserRiskPremiumPermissionWithSig(NewSetCanUpdateUserRiskPremiumPermissionPermit(spoke, user, delegatee, true, nonce, deadline), sig)
		}, "0x80f6cef4" + tail},
		{"setCanUpdateUserDynamicConfigPermissionWithSig", func() ([]byte, error) {
			return EncodeSetCanUpdateUserDynamicConfigPermissionWithSig(NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, delegatee, true, nonce, deadline), sig)
		}, "0xa2fca77f" + tail},
	} {
		data, err := tc.encode()
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(data), tc.name)
	}

	_, err = EncodeSetGlobalPermissionWithSig(nil, sig)
	require.EqualError(t, err, "aavev4: encodeSetGlobalPermissionWithSig: params are nil")
	_, err = EncodeSetCanUpdateUserDynamicConfigPermissionWithSig(NewSetCanUpdateUserDynamicConfigPermissionPermit(spoke, user, delegatee, true, big.NewInt(-1), deadline), sig)
	require.ErrorIs(t, err, abi.ErrIntegerOutOfRange)
	require.ErrorContains(t, err, "aavev4: encodeSetCanUpdateUserDynamicConfigPermissionWithSig: ")
}
