package erc1967

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &GetImplementationRequest{Proxy: addr}, NewGetImplementationRequest(addr))
	require.Equal(t, &GetAdminRequest{Proxy: addr}, NewGetAdminRequest(addr))
	require.Equal(t, &GetBeaconRequest{Proxy: addr}, NewGetBeaconRequest(addr))
	require.Equal(t, &BeaconImplementationRequest{Beacon: addr}, NewBeaconImplementationRequest(addr))
	require.Equal(t, &ProxiableUUIDRequest{Contract: addr}, NewProxiableUUIDRequest(addr))
}

func TestRequestValidate(t *testing.T) {
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	var nilImplementation *GetImplementationRequest
	var nilAdmin *GetAdminRequest
	var nilBeacon *GetBeaconRequest
	var nilBeaconImplementation *BeaconImplementationRequest
	var nilProxiableUUID *ProxiableUUIDRequest

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"implementation nil request", nilImplementation.Validate(), "invalid request: request is nil"},
		{"implementation nil proxy", NewGetImplementationRequest(nil).Validate(), "invalid request: proxy is nil"},
		{"implementation ok", NewGetImplementationRequest(addr).Validate(), ""},
		{"admin nil request", nilAdmin.Validate(), "invalid request: request is nil"},
		{"admin nil proxy", NewGetAdminRequest(nil).Validate(), "invalid request: proxy is nil"},
		{"admin ok", NewGetAdminRequest(addr).Validate(), ""},
		{"beacon nil request", nilBeacon.Validate(), "invalid request: request is nil"},
		{"beacon nil proxy", NewGetBeaconRequest(nil).Validate(), "invalid request: proxy is nil"},
		{"beacon ok", NewGetBeaconRequest(addr).Validate(), ""},
		{"beacon implementation nil request", nilBeaconImplementation.Validate(), "invalid request: request is nil"},
		{"beacon implementation nil beacon", NewBeaconImplementationRequest(nil).Validate(), "invalid request: beacon is nil"},
		{"beacon implementation ok", NewBeaconImplementationRequest(addr).Validate(), ""},
		{"proxiable uuid nil request", nilProxiableUUID.Validate(), "invalid request: request is nil"},
		{"proxiable uuid nil contract", NewProxiableUUIDRequest(nil).Validate(), "invalid request: contract is nil"},
		{"proxiable uuid ok", NewProxiableUUIDRequest(addr).Validate(), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				require.NoError(t, tc.err)
				return
			}
			require.ErrorIs(t, tc.err, bind.ErrInvalidRequest)
			require.EqualError(t, tc.err, tc.want)
		})
	}
}

func TestEventConstructors(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	require.Equal(t, &UpgradedEvent{Contract: a, Implementation: b}, NewUpgradedEvent(a, b))
	require.Equal(t, &AdminChangedEvent{Contract: a, PreviousAdmin: b, NewAdmin: c}, NewAdminChangedEvent(a, b, c))
	require.Equal(t, &BeaconUpgradedEvent{Contract: a, Beacon: b}, NewBeaconUpgradedEvent(a, b))
}

func TestUpgradeRequests(t *testing.T) {
	a := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	b := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	c := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	var nilVersion *UpgradeInterfaceVersionRequest
	var nilUpgrade *UpgradeToAndCallRequest
	var nilBeacon *UpgradeBeaconRequest
	var nilAdmin *ProxyAdminUpgradeAndCallRequest

	require.Equal(t, &UpgradeInterfaceVersionRequest{Contract: a}, NewUpgradeInterfaceVersionRequest(a))
	require.Equal(t, &UpgradeToAndCallRequest{Proxy: a, Implementation: b, Data: []byte{0x01}}, NewUpgradeToAndCallRequest(a, b, []byte{0x01}))
	require.Equal(t, &UpgradeBeaconRequest{Beacon: a, Implementation: b}, NewUpgradeBeaconRequest(a, b))
	require.Equal(t, &ProxyAdminUpgradeAndCallRequest{ProxyAdmin: a, Proxy: b, Implementation: c, Data: []byte{0x01}}, NewProxyAdminUpgradeAndCallRequest(a, b, c, []byte{0x01}))

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"version nil request", nilVersion.Validate(), "invalid request: request is nil"},
		{"version nil contract", NewUpgradeInterfaceVersionRequest(nil).Validate(), "invalid request: contract is nil"},
		{"version ok", NewUpgradeInterfaceVersionRequest(a).Validate(), ""},
		{"upgrade nil request", nilUpgrade.Validate(), "invalid request: request is nil"},
		{"upgrade nil proxy", NewUpgradeToAndCallRequest(nil, b, nil).Validate(), "invalid request: proxy is nil"},
		{"upgrade nil implementation", NewUpgradeToAndCallRequest(a, nil, nil).Validate(), "invalid request: implementation is nil"},
		{"upgrade ok without data", NewUpgradeToAndCallRequest(a, b, nil).Validate(), ""},
		{"beacon nil request", nilBeacon.Validate(), "invalid request: request is nil"},
		{"beacon nil beacon", NewUpgradeBeaconRequest(nil, b).Validate(), "invalid request: beacon is nil"},
		{"beacon nil implementation", NewUpgradeBeaconRequest(a, nil).Validate(), "invalid request: implementation is nil"},
		{"beacon ok", NewUpgradeBeaconRequest(a, b).Validate(), ""},
		{"admin nil request", nilAdmin.Validate(), "invalid request: request is nil"},
		{"admin nil proxyAdmin", NewProxyAdminUpgradeAndCallRequest(nil, b, c, nil).Validate(), "invalid request: proxyAdmin is nil"},
		{"admin nil proxy", NewProxyAdminUpgradeAndCallRequest(a, nil, c, nil).Validate(), "invalid request: proxy is nil"},
		{"admin nil implementation", NewProxyAdminUpgradeAndCallRequest(a, b, nil, nil).Validate(), "invalid request: implementation is nil"},
		{"admin ok", NewProxyAdminUpgradeAndCallRequest(a, b, c, nil).Validate(), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				require.NoError(t, tc.err)
				return
			}
			require.ErrorIs(t, tc.err, bind.ErrInvalidRequest)
			require.EqualError(t, tc.err, tc.want)
		})
	}
}
