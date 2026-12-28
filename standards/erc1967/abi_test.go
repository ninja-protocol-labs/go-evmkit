package erc1967

import (
	"encoding/json/v2"
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSlotsAreKeccakMinusOne(t *testing.T) {
	for _, tc := range []struct {
		name string
		slot [32]byte
	}{
		{"eip1967.proxy.implementation", ImplementationSlot()},
		{"eip1967.proxy.admin", AdminSlot()},
		{"eip1967.proxy.beacon", BeaconSlot()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := new(big.Int).SetBytes(core.Keccak256([]byte(tc.name)).Bytes())
			var want [32]byte
			n.Sub(n, big.NewInt(1)).FillBytes(want[:])
			require.Equal(t, want, tc.slot)
		})
	}
}

func TestSelectors(t *testing.T) {
	require.Equal(t, "0x5c60da1b", implementationFn.Selector().String())
	require.Equal(t, "0x52d1902d", proxiableUUIDFn.Selector().String())
	require.Equal(t, implementationFn.SelectorBytes(), EncodeImplementation())
	require.Equal(t, proxiableUUIDFn.SelectorBytes(), EncodeProxiableUUID())
}

func TestDecodeSlotAddress(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	padded := append(make([]byte, 12), addr.Bytes()...)

	got, err := DecodeSlotAddress(padded)
	require.NoError(t, err)
	require.True(t, got.Equal(addr))

	got, err = DecodeSlotAddress(addr.Bytes())
	require.NoError(t, err)
	require.True(t, got.Equal(addr))

	got, err = DecodeSlotAddress(make([]byte, 32))
	require.NoError(t, err)
	require.Nil(t, got)

	got, err = DecodeSlotAddress(nil)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestDecodeSlotAddressRejectsNonAddress(t *testing.T) {
	dirty := make([]byte, 32)
	dirty[0] = 0x01
	for _, word := range [][]byte{dirty, make([]byte, 33)} {
		got, err := DecodeSlotAddress(word)
		require.ErrorIs(t, err, ErrInvalidSlotValue)
		require.Nil(t, got)
	}
}

func TestDecodeImplementation(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	data, err := implementationFn.EncodeReturn(addr)
	require.NoError(t, err)

	got, err := DecodeImplementation(data)
	require.NoError(t, err)
	require.True(t, got.Equal(addr))

	_, err = DecodeImplementation(nil)
	require.ErrorContains(t, err, "erc1967: decodeImplementation: ")
}

func TestDecodeProxiableUUID(t *testing.T) {
	data, err := proxiableUUIDFn.EncodeReturn(implementationSlot[:])
	require.NoError(t, err)

	got, err := DecodeProxiableUUID(data)
	require.NoError(t, err)
	require.Equal(t, implementationSlot[:], got.Bytes())

	_, err = DecodeProxiableUUID(nil)
	require.ErrorContains(t, err, "erc1967: decodeProxiableUUID: ")
}

func TestMapRevertError(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	for _, tc := range []struct {
		name string
		err  *abi.Error
		args []any
		want error
	}{
		{"invalid implementation", errERC1967InvalidImplementation, []any{addr}, ErrInvalidImplementation},
		{"invalid admin", errERC1967InvalidAdmin, []any{addr}, ErrInvalidAdmin},
		{"invalid beacon", errERC1967InvalidBeacon, []any{addr}, ErrInvalidBeacon},
		{"non payable", errERC1967NonPayable, nil, ErrNonPayable},
		{"uups unauthorized call context", errUUPSUnauthorizedCallContext, nil, ErrUUPSUnauthorizedCallContext},
		{"uups unsupported uuid", errUUPSUnsupportedProxiableUUID, []any{adminSlot[:]}, ErrUUPSUnsupportedProxiableUUID},
		{"proxy denied admin access", errProxyDeniedAdminAccess, nil, ErrProxyDeniedAdminAccess},
		{"ownable unauthorized", errOwnableUnauthorizedAccount, []any{addr}, ErrOwnableUnauthorizedAccount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args, err := abi.Pack(tc.err.Inputs(), tc.args...)
			require.NoError(t, err)
			sel := tc.err.Selector()
			data := append(sel[:], args...)
			raw, err := json.Marshal(encoding.Hex.EncodePrefixed(data))
			require.NoError(t, err)
			original := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}

			mapped := MapRevertError(original)
			require.ErrorIs(t, mapped, tc.want)
			rpcErr, ok := errors.AsType[*rpc.ResponseError](mapped)
			require.True(t, ok)
			require.Same(t, original, rpcErr)
		})
	}
}

func TestMapRevertErrorUnknownAndTransport(t *testing.T) {
	raw, err := json.Marshal("0xdeadbeef")
	require.NoError(t, err)
	require.ErrorIs(t, MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}), ErrUnknown)
	require.ErrorIs(t, MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted"}), ErrUnknown)

	transport := errors.New("rpc: send http request: connection refused")
	require.Same(t, transport, MapRevertError(transport))
	params := &rpc.ResponseError{Code: -32602, Message: "invalid params", Data: raw}
	require.Same(t, params, MapRevertError(params))
	require.NoError(t, MapRevertError(nil))
	var typedNil *rpc.ResponseError
	require.NoError(t, MapRevertError(typedNil))
}

func TestUpgradeSelectors(t *testing.T) {
	require.Equal(t, "0x4f1ef286", upgradeToAndCallFn.Selector().String())
	require.Equal(t, "0x3659cfe6", beaconUpgradeToFn.Selector().String())
	require.Equal(t, "0x9623609d", proxyAdminUpgradeFn.Selector().String())
	require.Equal(t, "0xad3cb1cc", upgradeInterfaceVersionFn.Selector().String())
	require.Equal(t, upgradeInterfaceVersionFn.SelectorBytes(), EncodeUpgradeInterfaceVersion())
}

func TestEncodeUpgrades(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	data, err := EncodeUpgradeToAndCall(implementation, nil)
	require.NoError(t, err)
	out, err := upgradeToAndCallFn.DecodeCall(data)
	require.NoError(t, err)
	require.True(t, out[0].(*types.Address).Equal(implementation))
	require.Empty(t, out[1])

	data, err = EncodeUpgradeToAndCall(implementation, []byte{0xab})
	require.NoError(t, err)
	out, err = upgradeToAndCallFn.DecodeCall(data)
	require.NoError(t, err)
	require.Equal(t, []byte{0xab}, out[1])

	data, err = EncodeBeaconUpgradeTo(implementation)
	require.NoError(t, err)
	out, err = beaconUpgradeToFn.DecodeCall(data)
	require.NoError(t, err)
	require.True(t, out[0].(*types.Address).Equal(implementation))

	data, err = EncodeProxyAdminUpgradeAndCall(proxy, implementation, nil)
	require.NoError(t, err)
	out, err = proxyAdminUpgradeFn.DecodeCall(data)
	require.NoError(t, err)
	require.True(t, out[0].(*types.Address).Equal(proxy))
	require.True(t, out[1].(*types.Address).Equal(implementation))
	require.Empty(t, out[2])

	_, err = EncodeUpgradeToAndCall(nil, nil)
	require.ErrorContains(t, err, "erc1967: encodeUpgradeToAndCall: ")
	_, err = EncodeBeaconUpgradeTo(nil)
	require.ErrorContains(t, err, "erc1967: encodeBeaconUpgradeTo: ")
	_, err = EncodeProxyAdminUpgradeAndCall(nil, implementation, nil)
	require.ErrorContains(t, err, "erc1967: encodeProxyAdminUpgradeAndCall: ")
}

func TestDecodeUpgradeInterfaceVersion(t *testing.T) {
	data, err := upgradeInterfaceVersionFn.EncodeReturn("5.0.0")
	require.NoError(t, err)

	got, err := DecodeUpgradeInterfaceVersion(data)
	require.NoError(t, err)
	require.Equal(t, "5.0.0", got)

	_, err = DecodeUpgradeInterfaceVersion(nil)
	require.ErrorContains(t, err, "erc1967: decodeUpgradeInterfaceVersion: ")
}

func TestConstantsReturnCopies(t *testing.T) {
	implementationSlotCopy := ImplementationSlot()
	implementationSlotCopy[0] ^= 0xff
	require.NotEqual(t, implementationSlotCopy, ImplementationSlot())
	adminSlotCopy := AdminSlot()
	adminSlotCopy[0] ^= 0xff
	require.NotEqual(t, adminSlotCopy, AdminSlot())
	beaconSlotCopy := BeaconSlot()
	beaconSlotCopy[0] ^= 0xff
	require.NotEqual(t, beaconSlotCopy, BeaconSlot())
}
