package userregistry

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedresolver"
)

func TestConstructors(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	impl := types.MustNewAddressFromHex("0x0822d199699f0a9d378617817a1439663234a126")
	grants := []permissionedresolver.Grant{*permissionedresolver.NewGrant(impl, big.NewInt(1))}

	require.Equal(t, &InitializeRequest{Contract: proxy, Grants: grants}, NewInitializeRequest(proxy, grants))
	require.Equal(t, &UpgradeFromRequest{Contract: impl, Previous: proxy}, NewUpgradeFromRequest(impl, proxy))
	require.Equal(t, &UpgradeTargetNotApprovedError{Implementation: impl}, NewUpgradeTargetNotApprovedError(impl))
	require.ErrorIs(t, NewUpgradeTargetNotApprovedError(impl), ErrUpgradeTargetNotApproved)
	require.EqualError(t, NewUpgradeTargetNotApprovedError(impl), "upgrade target not approved: 0x0822d199699f0a9D378617817a1439663234a126")
}

func TestValidate(t *testing.T) {
	proxy := types.MustNewAddressFromHex("0x9005b27eea42c0fe651f00f0915f50bc463c1aed")
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"InitializeRequest nil", (*InitializeRequest)(nil), "invalid request: request is nil"},
		{"InitializeRequest contract", NewInitializeRequest(nil, nil), "invalid request: contract is nil"},
		{"InitializeRequest account", NewInitializeRequest(proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(addr, big.NewInt(1)), {RoleBitmap: big.NewInt(1)}}), "invalid request: grants[1] account is nil"},
		{"InitializeRequest bitmap", NewInitializeRequest(proxy, []permissionedresolver.Grant{{Account: addr}}), "invalid request: grants[0] role bitmap is nil"},
		{"UpgradeFromRequest nil", (*UpgradeFromRequest)(nil), "invalid request: request is nil"},
		{"UpgradeFromRequest contract", NewUpgradeFromRequest(nil, addr), "invalid request: contract is nil"},
		{"UpgradeFromRequest previous", NewUpgradeFromRequest(addr, nil), "invalid request: previous is nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}

	require.NoError(t, NewInitializeRequest(proxy, nil).Validate())
	require.NoError(t, NewInitializeRequest(proxy, []permissionedresolver.Grant{*permissionedresolver.NewGrant(addr, big.NewInt(1))}).Validate())
	require.NoError(t, NewUpgradeFromRequest(addr, addr).Validate())
}
