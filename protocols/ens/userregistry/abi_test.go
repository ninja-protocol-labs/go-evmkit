package userregistry

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/verifiablefactory"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1967"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSelectors(t *testing.T) {
	for want, calldata := range map[string][]byte{
		"0x9c42d7e8": EncodeURIRenderer(),
		"0xbf08765b": EncodeUpgradeSet(),
	} {
		require.Equal(t, want, encoding.Hex.EncodePrefixed(calldata))
	}
	require.Equal(t, IEACGrantInitializableID, erc165.NewInterfaceID(initializeFn.Selector()))

	for want, e := range map[string]*abi.Error{
		"0xf74d7dd0": errUpgradeTargetNotApproved,
		"0x8c5d8cf3": errNestedUpgradeNotAllowed,
		"0x49e27cff": errInvalidOwner,
		"0xf92ee8a9": errInvalidInitialization,
		"0xd7e6bcf8": errNotInitializing,
	} {
		sel := e.Selector()
		require.Equal(t, want, encoding.Hex.EncodePrefixed(sel[:]))
	}

	require.Equal(t, "0xf41a143d", IProxyAuthorizationID.String())
	require.Equal(t, "0xb0f3d367", UUPSUpgradeableID.String())
}

func TestEncodeInitialize(t *testing.T) {
	first := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	second := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	roles, ok := new(big.Int).SetString("10000000000000000000000000000011", 16)
	require.True(t, ok)

	calldata, err := EncodeInitialize([]permissionedresolver.Grant{*permissionedresolver.NewGrant(first, roles), *permissionedresolver.NewGrant(second, big.NewInt(1))})
	require.NoError(t, err)
	require.Equal(t, "0x37cb53a8000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000020000000000000000000000003333333333333333333333333333333333333333000000000000000000000000000000001000000000000000000000000000001100000000000000000000000044444444444444444444444444444444444444440000000000000000000000000000000000000000000000000000000000000001", encoding.Hex.EncodePrefixed(calldata))

	empty, err := EncodeInitialize(nil)
	require.NoError(t, err)
	require.Equal(t, "0x37cb53a800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000000", encoding.Hex.EncodePrefixed(empty))

	_, err = EncodeInitialize([]permissionedresolver.Grant{*permissionedresolver.NewGrant(first, big.NewInt(-1))})
	require.ErrorContains(t, err, "userregistry: encodeInitialize: ")
}

func TestDecodeAddress(t *testing.T) {
	word, err := encoding.Hex.Decode("0x0000000000000000000000000f5b101b6fc626b9b210bb5e70f60f3dd9ca0d96")
	require.NoError(t, err)
	addr, err := DecodeAddress(word)
	require.NoError(t, err)
	require.Equal(t, "0x0f5B101b6Fc626b9b210bB5E70f60F3dd9cA0d96", addr.String())

	_, err = DecodeAddress([]byte{0x01})
	require.ErrorContains(t, err, "userregistry: decodeAddress: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"UpgradeTargetNotApproved", "0xf74d7dd0000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c", ErrUpgradeTargetNotApproved, "upgrade target not approved: 0x115eb53F0c60696633855F90b138178Fb40b2b2C"},
		{"UpgradeTargetNotApproved truncated", "0xf74d7dd0", ErrUpgradeTargetNotApproved, "upgrade target not approved"},
		{"NestedUpgradeNotAllowed", "0x8c5d8cf3", ErrNestedUpgradeNotAllowed, "nested upgrade not allowed"},
		{"InvalidOwner", "0x49e27cff", ErrInvalidOwner, "initialize grants no roles"},
		{"InvalidInitialization", "0xf92ee8a9", ErrInvalidInitialization, "invalid initialization"},
		{"NotInitializing", "0xd7e6bcf8", ErrNotInitializing, "not initializing"},
		{"proxy InvalidUpgradeTarget", "0xca3316870000000000000000000000000822d199699f0a9d378617817a1439663234a1260000000000000000000000000822d199699f0a9d378617817a1439663234a126", verifiablefactory.ErrInvalidUpgradeTarget, "invalid upgrade target: 0x0822d199699f0a9D378617817a1439663234a126 cannot upgrade from 0x0822d199699f0a9D378617817a1439663234a126"},
		{"proxy ImplementationCannotBeZeroAddress", "0x0760838f", verifiablefactory.ErrImplementationCannotBeZeroAddress, "implementation is the zero address"},
		{"registry LabelAlreadyRegistered", "0xdef545a40000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000568656c6c6f000000000000000000000000000000000000000000000000000000", permissionedregistry.ErrLabelAlreadyRegistered, ""},
		{"foreign", "0x4b27a133", ErrUnknown, "unknown revert: 0x4b27a133"},
		{"short", "0x01", ErrUnknown, "unknown revert: 0x01"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(raw)
			require.ErrorIs(t, err, tc.want)
			if tc.msg != "" {
				require.EqualError(t, err, tc.msg)
			}
		})
	}
}

func TestDecodeErrorTypedFields(t *testing.T) {
	data, err := encoding.Hex.Decode("0xf74d7dd0000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c")
	require.NoError(t, err)
	typed, ok := errors.AsType[*UpgradeTargetNotApprovedError](DecodeError(data))
	require.True(t, ok)
	require.Equal(t, "0x115eb53F0c60696633855F90b138178Fb40b2b2C", typed.Implementation.String())

	truncated, err := encoding.Hex.Decode("0xf74d7dd0")
	require.NoError(t, err)
	_, ok = errors.AsType[*UpgradeTargetNotApprovedError](DecodeError(truncated))
	require.False(t, ok)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0xf74d"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	var rpcErr *rpc.ResponseError
	for _, tc := range []struct {
		data string
		want error
	}{
		{`"0xf74d7dd0000000000000000000000000115eb53f0c60696633855f90b138178fb40b2b2c"`, ErrUpgradeTargetNotApproved},
		{`"0xca3316870000000000000000000000000822d199699f0a9d378617817a1439663234a1260000000000000000000000000822d199699f0a9d378617817a1439663234a126"`, verifiablefactory.ErrInvalidUpgradeTarget},
		{`"0x4b27a13300000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000beef"`, enhancedaccesscontrol.ErrUnauthorizedAccountRoles},
		{`"0x4c9c8ce3000000000000000000000000000000000000000000000000000000000000dead"`, erc1967.ErrInvalidImplementation},
		{`"0x12345678"`, ErrUnknown},
	} {
		mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(tc.data)}))
		require.ErrorIs(t, mapped, tc.want, tc.data)
		require.ErrorAs(t, mapped, &rpcErr, tc.data)
		require.ErrorContains(t, mapped, "rpc: eth_call: ", tc.data)
	}
}
