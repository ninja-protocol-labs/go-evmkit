package reverseregistrar

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	owner := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0xE99638b40E4Fff0129D56f03b55b6bbC4BBE49b5")
	node := types.MustNewHashFromHex("0x1802dc3e5132e3131acfb8c740df4a742816f38ae7920e1971ffbaa4c00d3058")

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &ControllerRequest{Contract: contract, Controller: owner}, NewControllerRequest(contract, owner))
	require.Equal(t, &ClaimForAddrRequest{Contract: contract, Addr: addr, Owner: owner, Resolver: resolver}, NewClaimForAddrRequest(contract, addr, owner, resolver))
	require.Equal(t, &SetNameForAddrRequest{Contract: contract, Addr: addr, Owner: owner, Resolver: resolver, Name: "evmkit.eth"}, NewSetNameForAddrRequest(contract, addr, owner, resolver, "evmkit.eth"))
	require.Equal(t, &SetDefaultResolverRequest{Contract: contract, Resolver: resolver}, NewSetDefaultResolverRequest(contract, resolver))
	require.Equal(t, &SetControllerRequest{Contract: contract, Controller: owner, Enabled: true}, NewSetControllerRequest(contract, owner, true))
	require.Equal(t, &ReverseClaimedEvent{Contract: contract, Addr: addr, Node: node}, NewReverseClaimedEvent(contract, addr, node))
	require.Equal(t, &DefaultResolverChangedEvent{Contract: contract, Resolver: resolver}, NewDefaultResolverChangedEvent(contract, resolver))
	require.Equal(t, &ControllerChangedEvent{Contract: contract, Controller: owner, Enabled: true}, NewControllerChangedEvent(contract, owner, true))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xA0a1AbcDAe1a2a4A2EF8e9113Ff0e02DD81DC0C6")
	addr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"ContractRequest nil", (*ContractRequest)(nil), "request is nil"},
		{"ContractRequest contract", &ContractRequest{}, "contract is nil"},
		{"ControllerRequest nil", (*ControllerRequest)(nil), "request is nil"},
		{"ControllerRequest contract", &ControllerRequest{Controller: addr}, "contract is nil"},
		{"ControllerRequest controller", &ControllerRequest{Contract: contract}, "controller is nil"},
		{"ClaimForAddrRequest nil", (*ClaimForAddrRequest)(nil), "request is nil"},
		{"ClaimForAddrRequest contract", &ClaimForAddrRequest{Addr: addr, Owner: addr, Resolver: addr}, "contract is nil"},
		{"ClaimForAddrRequest addr", &ClaimForAddrRequest{Contract: contract, Owner: addr, Resolver: addr}, "addr is nil"},
		{"ClaimForAddrRequest owner", &ClaimForAddrRequest{Contract: contract, Addr: addr, Resolver: addr}, "owner is nil"},
		{"ClaimForAddrRequest resolver", &ClaimForAddrRequest{Contract: contract, Addr: addr, Owner: addr}, "resolver is nil"},
		{"SetNameForAddrRequest nil", (*SetNameForAddrRequest)(nil), "request is nil"},
		{"SetNameForAddrRequest contract", &SetNameForAddrRequest{Addr: addr, Owner: addr, Resolver: addr}, "contract is nil"},
		{"SetNameForAddrRequest addr", &SetNameForAddrRequest{Contract: contract, Owner: addr, Resolver: addr}, "addr is nil"},
		{"SetNameForAddrRequest owner", &SetNameForAddrRequest{Contract: contract, Addr: addr, Resolver: addr}, "owner is nil"},
		{"SetNameForAddrRequest resolver", &SetNameForAddrRequest{Contract: contract, Addr: addr, Owner: addr}, "resolver is nil"},
		{"SetDefaultResolverRequest nil", (*SetDefaultResolverRequest)(nil), "request is nil"},
		{"SetDefaultResolverRequest contract", &SetDefaultResolverRequest{Resolver: addr}, "contract is nil"},
		{"SetDefaultResolverRequest resolver", &SetDefaultResolverRequest{Contract: contract}, "resolver is nil"},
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
	require.NoError(t, NewControllerRequest(contract, addr).Validate())
	require.NoError(t, NewClaimForAddrRequest(contract, addr, addr, addr).Validate())
	require.NoError(t, NewSetNameForAddrRequest(contract, addr, addr, addr, "").Validate())
	require.NoError(t, NewSetDefaultResolverRequest(contract, addr).Validate())
	require.NoError(t, NewSetControllerRequest(contract, addr, false).Validate())
}
