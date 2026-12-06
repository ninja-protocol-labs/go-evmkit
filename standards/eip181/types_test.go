package eip181

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	node := types.MustNewHashFromHex("0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a")

	require.Equal(t, &ClaimRequest{Contract: contract, Owner: account}, NewClaimRequest(contract, account))
	require.Equal(t, &ClaimWithResolverRequest{Contract: contract, Owner: account, Resolver: resolver}, NewClaimWithResolverRequest(contract, account, resolver))
	require.Equal(t, &SetNameRequest{Contract: contract, Name: "vitalik.eth"}, NewSetNameRequest(contract, "vitalik.eth"))
	require.Equal(t, &NodeRequest{Contract: contract, Addr: account}, NewNodeRequest(contract, account))
	require.Equal(t, &NameRequest{Contract: contract, Node: node}, NewNameRequest(contract, node))
}

func TestRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	node := types.MustNewHashFromHex("0x7aef81fbd30c83431369026d62ee533af8b69f246b63d75b40fe223346e6fa9a")

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"claim nil request", (*ClaimRequest)(nil), "invalid request: request is nil"},
		{"claim nil contract", NewClaimRequest(nil, zero), "invalid request: contract is nil"},
		{"claim nil owner", NewClaimRequest(contract, nil), "invalid request: owner is nil"},
		{"claim zero owner", NewClaimRequest(contract, zero), ""},
		{"claimWithResolver nil request", (*ClaimWithResolverRequest)(nil), "invalid request: request is nil"},
		{"claimWithResolver nil contract", NewClaimWithResolverRequest(nil, zero, zero), "invalid request: contract is nil"},
		{"claimWithResolver nil owner", NewClaimWithResolverRequest(contract, nil, zero), "invalid request: owner is nil"},
		{"claimWithResolver nil resolver", NewClaimWithResolverRequest(contract, zero, nil), "invalid request: resolver is nil"},
		{"claimWithResolver zero resolver keeps it", NewClaimWithResolverRequest(contract, zero, zero), ""},
		{"setName nil request", (*SetNameRequest)(nil), "invalid request: request is nil"},
		{"setName nil contract", NewSetNameRequest(nil, "vitalik.eth"), "invalid request: contract is nil"},
		{"setName empty clears", NewSetNameRequest(contract, ""), ""},
		{"node nil request", (*NodeRequest)(nil), "invalid request: request is nil"},
		{"node nil contract", NewNodeRequest(nil, zero), "invalid request: contract is nil"},
		{"node nil addr", NewNodeRequest(contract, nil), "invalid request: addr is nil"},
		{"node zero addr", NewNodeRequest(contract, zero), ""},
		{"name nil request", (*NameRequest)(nil), "invalid request: request is nil"},
		{"name nil contract", NewNameRequest(nil, node), "invalid request: contract is nil"},
		{"name nil node", NewNameRequest(contract, nil), "invalid request: node is nil"},
		{"name valid", NewNameRequest(contract, node), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}
