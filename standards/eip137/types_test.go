package eip137

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	account := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	node := types.MustNewHashFromHex("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f")
	label := types.MustNewHashFromHex("0x41b1a0649752af1b28b3dc29a1556eee781e4a4c3a1f7f53f90fa834de098c4d")

	require.Equal(t, &NodeRequest{Contract: contract, Node: node}, NewNodeRequest(contract, node))
	require.Equal(t, &SetOwnerRequest{Contract: contract, Node: node, Owner: account}, NewSetOwnerRequest(contract, node, account))
	require.Equal(t, &SetSubnodeOwnerRequest{Contract: contract, Node: node, Label: label, Owner: account}, NewSetSubnodeOwnerRequest(contract, node, label, account))
	require.Equal(t, &SetResolverRequest{Contract: contract, Node: node, Resolver: account}, NewSetResolverRequest(contract, node, account))
	require.Equal(t, &SetTTLRequest{Contract: contract, Node: node, TTL: 3600}, NewSetTTLRequest(contract, node, 3600))
	require.Equal(t, &ResolveAddrRequest{Registry: contract, Node: node}, NewResolveAddrRequest(contract, node))

	require.Equal(t, &NewOwnerEvent{Contract: contract, Node: node, Label: label, Owner: account}, NewNewOwnerEvent(contract, node, label, account))
	require.Equal(t, &TransferEvent{Contract: contract, Node: node, Owner: account}, NewTransferEvent(contract, node, account))
	require.Equal(t, &NewResolverEvent{Contract: contract, Node: node, Resolver: account}, NewNewResolverEvent(contract, node, account))
	require.Equal(t, &NewTTLEvent{Contract: contract, Node: node, TTL: 60}, NewNewTTLEvent(contract, node, 60))
	require.Equal(t, &AddrChangedEvent{Contract: contract, Node: node, Addr: account}, NewAddrChangedEvent(contract, node, account))

	require.Equal(t, "0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f", NewNewOwnerEvent(contract, Namehash("eth"), label, account).Subnode().String())
}

func TestRequestsValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	node := types.MustNewHashFromHex("0xde9b09fd7c5f901e23a3f19fecc54828e9c848539801e86591bd9801b019f84f")
	root := types.MustNewHashFromHex("0x0000000000000000000000000000000000000000000000000000000000000000")
	label := types.MustNewHashFromHex("0x41b1a0649752af1b28b3dc29a1556eee781e4a4c3a1f7f53f90fa834de098c4d")

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"node nil request", (*NodeRequest)(nil), "invalid request: request is nil"},
		{"node nil contract", NewNodeRequest(nil, node), "invalid request: contract is nil"},
		{"node nil node", NewNodeRequest(contract, nil), "invalid request: node is nil"},
		{"node root", NewNodeRequest(contract, root), ""},
		{"setOwner nil request", (*SetOwnerRequest)(nil), "invalid request: request is nil"},
		{"setOwner nil contract", NewSetOwnerRequest(nil, node, zero), "invalid request: contract is nil"},
		{"setOwner nil node", NewSetOwnerRequest(contract, nil, zero), "invalid request: node is nil"},
		{"setOwner nil owner", NewSetOwnerRequest(contract, node, nil), "invalid request: owner is nil"},
		{"setOwner zero owner", NewSetOwnerRequest(contract, node, zero), ""},
		{"setSubnodeOwner nil request", (*SetSubnodeOwnerRequest)(nil), "invalid request: request is nil"},
		{"setSubnodeOwner nil contract", NewSetSubnodeOwnerRequest(nil, node, label, zero), "invalid request: contract is nil"},
		{"setSubnodeOwner nil node", NewSetSubnodeOwnerRequest(contract, nil, label, zero), "invalid request: node is nil"},
		{"setSubnodeOwner nil label", NewSetSubnodeOwnerRequest(contract, node, nil, zero), "invalid request: label is nil"},
		{"setSubnodeOwner nil owner", NewSetSubnodeOwnerRequest(contract, node, label, nil), "invalid request: owner is nil"},
		{"setSubnodeOwner root", NewSetSubnodeOwnerRequest(contract, root, label, zero), ""},
		{"setResolver nil request", (*SetResolverRequest)(nil), "invalid request: request is nil"},
		{"setResolver nil contract", NewSetResolverRequest(nil, node, zero), "invalid request: contract is nil"},
		{"setResolver nil node", NewSetResolverRequest(contract, nil, zero), "invalid request: node is nil"},
		{"setResolver nil resolver", NewSetResolverRequest(contract, node, nil), "invalid request: resolver is nil"},
		{"setResolver zero clears", NewSetResolverRequest(contract, node, zero), ""},
		{"setTTL nil request", (*SetTTLRequest)(nil), "invalid request: request is nil"},
		{"setTTL nil contract", NewSetTTLRequest(nil, node, 0), "invalid request: contract is nil"},
		{"setTTL nil node", NewSetTTLRequest(contract, nil, 0), "invalid request: node is nil"},
		{"setTTL max", NewSetTTLRequest(contract, node, ^uint64(0)), ""},
		{"resolveAddr nil request", (*ResolveAddrRequest)(nil), "invalid request: request is nil"},
		{"resolveAddr nil registry", NewResolveAddrRequest(nil, node), "invalid request: registry is nil"},
		{"resolveAddr nil node", NewResolveAddrRequest(contract, nil), "invalid request: node is nil"},
		{"resolveAddr valid", NewResolveAddrRequest(contract, node), ""},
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
