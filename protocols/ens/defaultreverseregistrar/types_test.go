package defaultreverseregistrar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	controller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	signature := make([]byte, 65)

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &AddrRequest{Contract: contract, Addr: addr}, NewAddrRequest(contract, addr))
	require.Equal(t, &ControllerRequest{Contract: contract, Controller: controller}, NewControllerRequest(contract, controller))
	require.Equal(t, &SetNameRequest{Contract: contract, Name: "evmkit.eth"}, NewSetNameRequest(contract, "evmkit.eth"))
	require.Equal(t, &SetNameForAddrRequest{Contract: contract, Addr: addr, Name: "evmkit.eth"}, NewSetNameForAddrRequest(contract, addr, "evmkit.eth"))
	require.Equal(t, &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, SignatureExpiry: 1700000000, Name: "evmkit.eth", Signature: signature}, NewSetNameForAddrWithSignatureRequest(contract, addr, 1700000000, "evmkit.eth", signature))
	require.Equal(t, &SetControllerRequest{Contract: contract, Controller: controller, Enabled: true}, NewSetControllerRequest(contract, controller, true))
	require.Equal(t, &NameForAddrChangedEvent{Contract: contract, Addr: addr, Name: "evmkit.eth"}, NewNameForAddrChangedEvent(contract, addr, "evmkit.eth"))
	require.Equal(t, &ControllerChangedEvent{Contract: contract, Controller: controller, Enabled: true}, NewControllerChangedEvent(contract, controller, true))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x4F382928805ba0e23B30cFB75fC9E848e82DFD47")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	signature := make([]byte, 65)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"ContractRequest nil", (*ContractRequest)(nil), "request is nil"},
		{"ContractRequest contract", &ContractRequest{}, "contract is nil"},
		{"AddrRequest nil", (*AddrRequest)(nil), "request is nil"},
		{"AddrRequest contract", &AddrRequest{Addr: addr}, "contract is nil"},
		{"AddrRequest addr", &AddrRequest{Contract: contract}, "addr is nil"},
		{"ControllerRequest nil", (*ControllerRequest)(nil), "request is nil"},
		{"ControllerRequest contract", &ControllerRequest{Controller: addr}, "contract is nil"},
		{"ControllerRequest controller", &ControllerRequest{Contract: contract}, "controller is nil"},
		{"SetNameRequest nil", (*SetNameRequest)(nil), "request is nil"},
		{"SetNameRequest contract", &SetNameRequest{Name: "x"}, "contract is nil"},
		{"SetNameForAddrRequest nil", (*SetNameForAddrRequest)(nil), "request is nil"},
		{"SetNameForAddrRequest contract", &SetNameForAddrRequest{Addr: addr}, "contract is nil"},
		{"SetNameForAddrRequest addr", &SetNameForAddrRequest{Contract: contract}, "addr is nil"},
		{"SetNameForAddrWithSignatureRequest nil", (*SetNameForAddrWithSignatureRequest)(nil), "request is nil"},
		{"SetNameForAddrWithSignatureRequest contract", &SetNameForAddrWithSignatureRequest{Addr: addr, Signature: signature}, "contract is nil"},
		{"SetNameForAddrWithSignatureRequest addr", &SetNameForAddrWithSignatureRequest{Contract: contract, Signature: signature}, "addr is nil"},
		{"SetNameForAddrWithSignatureRequest empty signature", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr}, "signature is shorter than 32 bytes"},
		{"SetNameForAddrWithSignatureRequest short signature", &SetNameForAddrWithSignatureRequest{Contract: contract, Addr: addr, Signature: make([]byte, 31)}, "signature is shorter than 32 bytes"},
		{"SetControllerRequest nil", (*SetControllerRequest)(nil), "request is nil"},
		{"SetControllerRequest contract", &SetControllerRequest{Controller: addr}, "contract is nil"},
		{"SetControllerRequest controller", &SetControllerRequest{Contract: contract}, "controller is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "invalid request: "+tc.want)
		})
	}

	require.NoError(t, NewContractRequest(contract).Validate())
	require.NoError(t, NewAddrRequest(contract, addr).Validate())
	require.NoError(t, NewControllerRequest(contract, addr).Validate())
	require.NoError(t, NewSetNameRequest(contract, "").Validate())
	require.NoError(t, NewSetNameForAddrRequest(contract, addr, "").Validate())
	require.NoError(t, NewSetNameForAddrWithSignatureRequest(contract, addr, 0, "", make([]byte, 32)).Validate())
	require.NoError(t, NewSetControllerRequest(contract, addr, false).Validate())
}
