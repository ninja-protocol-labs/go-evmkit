package enhancedaccesscontrol

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	resource := big.NewInt(7)
	role := big.NewInt(0x1000000)

	require.Equal(t, &ContractRequest{Contract: contract}, NewContractRequest(contract))
	require.Equal(t, &ResourceRequest{Contract: contract, Resource: resource}, NewResourceRequest(contract, resource))
	require.Equal(t, &AccountRequest{Contract: contract, Resource: resource, Account: account}, NewAccountRequest(contract, resource, account))
	require.Equal(t, &AssigneeRequest{Contract: contract, Resource: resource, RoleBitmap: role}, NewAssigneeRequest(contract, resource, role))
	require.Equal(t, &RolesRequest{Contract: contract, Resource: resource, RoleBitmap: role, Account: account}, NewRolesRequest(contract, resource, role, account))
	require.Equal(t, &RootRolesRequest{Contract: contract, RoleBitmap: role, Account: account}, NewRootRolesRequest(contract, role, account))
}

func TestResultAndEventConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	require.Equal(t, &AssigneeCount{Counts: big.NewInt(1), Mask: big.NewInt(15)}, NewAssigneeCount(big.NewInt(1), big.NewInt(15)))
	require.Equal(t, &RolesChangedEvent{Contract: contract, Resource: big.NewInt(7), Account: account, OldRoleBitmap: big.NewInt(1), NewRoleBitmap: big.NewInt(17)}, NewRolesChangedEvent(contract, big.NewInt(7), account, big.NewInt(1), big.NewInt(17)))
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	resource := big.NewInt(7)
	role := big.NewInt(0x1000000)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"contract ok", NewContractRequest(contract), ""},
		{"contract nil request", (*ContractRequest)(nil), "invalid request: request is nil"},
		{"contract nil contract", NewContractRequest(nil), "invalid request: contract is nil"},

		{"resource ok", NewResourceRequest(contract, big.NewInt(0)), ""},
		{"resource nil request", (*ResourceRequest)(nil), "invalid request: request is nil"},
		{"resource nil contract", NewResourceRequest(nil, resource), "invalid request: contract is nil"},
		{"resource nil resource", NewResourceRequest(contract, nil), "invalid request: resource is nil"},

		{"account ok", NewAccountRequest(contract, resource, account), ""},
		{"account nil request", (*AccountRequest)(nil), "invalid request: request is nil"},
		{"account nil contract", NewAccountRequest(nil, resource, account), "invalid request: contract is nil"},
		{"account nil resource", NewAccountRequest(contract, nil, account), "invalid request: resource is nil"},
		{"account nil account", NewAccountRequest(contract, resource, nil), "invalid request: account is nil"},

		{"assignee ok", NewAssigneeRequest(contract, resource, big.NewInt(0)), ""},
		{"assignee nil request", (*AssigneeRequest)(nil), "invalid request: request is nil"},
		{"assignee nil contract", NewAssigneeRequest(nil, resource, role), "invalid request: contract is nil"},
		{"assignee nil resource", NewAssigneeRequest(contract, nil, role), "invalid request: resource is nil"},
		{"assignee nil role bitmap", NewAssigneeRequest(contract, resource, nil), "invalid request: role bitmap is nil"},

		{"roles ok", NewRolesRequest(contract, resource, role, account), ""},
		{"roles nil request", (*RolesRequest)(nil), "invalid request: request is nil"},
		{"roles nil contract", NewRolesRequest(nil, resource, role, account), "invalid request: contract is nil"},
		{"roles nil resource", NewRolesRequest(contract, nil, role, account), "invalid request: resource is nil"},
		{"roles nil role bitmap", NewRolesRequest(contract, resource, nil, account), "invalid request: role bitmap is nil"},
		{"roles nil account", NewRolesRequest(contract, resource, role, nil), "invalid request: account is nil"},

		{"root roles ok", NewRootRolesRequest(contract, role, account), ""},
		{"root roles nil request", (*RootRolesRequest)(nil), "invalid request: request is nil"},
		{"root roles nil contract", NewRootRolesRequest(nil, role, account), "invalid request: contract is nil"},
		{"root roles nil role bitmap", NewRootRolesRequest(contract, nil, account), "invalid request: role bitmap is nil"},
		{"root roles nil account", NewRootRolesRequest(contract, role, nil), "invalid request: account is nil"},
	}
	for _, tc := range tests {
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

func TestTypedErrors(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	cannotGrant := NewAccountRolesError(ErrCannotGrantRoles, big.NewInt(7), big.NewInt(0x1000000), account)
	require.Equal(t, &AccountRolesError{Err: ErrCannotGrantRoles, Resource: big.NewInt(7), RoleBitmap: big.NewInt(0x1000000), Account: account}, cannotGrant)
	require.EqualError(t, cannotGrant, "cannot grant roles: resource 7, roles 0x1000000, account 0x1111111111111111111111111111111111111111")
	require.ErrorIs(t, cannotGrant, ErrCannotGrantRoles)
	require.NotErrorIs(t, cannotGrant, ErrCannotRevokeRoles)
	require.NotErrorIs(t, cannotGrant, ErrUnauthorizedAccountRoles)

	maxAssignees := NewAssigneesError(ErrMaxAssignees, big.NewInt(0), big.NewInt(1))
	require.Equal(t, &AssigneesError{Err: ErrMaxAssignees, Resource: big.NewInt(0), Role: big.NewInt(1)}, maxAssignees)
	require.EqualError(t, maxAssignees, "max assignees: resource 0, roles 0x1")
	require.ErrorIs(t, maxAssignees, ErrMaxAssignees)
	require.NotErrorIs(t, maxAssignees, ErrMinAssignees)

	bitmap := NewInvalidRoleBitmapError(big.NewInt(2))
	require.Equal(t, &InvalidRoleBitmapError{RoleBitmap: big.NewInt(2)}, bitmap)
	require.EqualError(t, bitmap, "invalid role bitmap: 0x2")
	require.ErrorIs(t, bitmap, ErrInvalidRoleBitmap)

	wrapped := errors.Join(errors.New("outer"), cannotGrant)
	got, ok := errors.AsType[*AccountRolesError](wrapped)
	require.True(t, ok)
	require.True(t, got.Account.Equal(account))
}

func TestRequestsRejectOutOfRangeValues(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xD4eBcbBdF463C9c45784603Db0dDD499BC44A8B4")
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	one := big.NewInt(1)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, v := range []*big.Int{big.NewInt(-1), over} {
		for _, tc := range []struct {
			r   interface{ Validate() error }
			msg string
		}{
			{NewResourceRequest(contract, v), "resource"},
			{NewAccountRequest(contract, v, account), "resource"},
			{NewAssigneeRequest(contract, v, one), "resource"},
			{NewAssigneeRequest(contract, one, v), "role bitmap"},
			{NewRolesRequest(contract, v, one, account), "resource"},
			{NewRolesRequest(contract, one, v, account), "role bitmap"},
			{NewRootRolesRequest(contract, v, account), "role bitmap"},
		} {
			err := tc.r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", tc.r, v)
			require.EqualError(t, err, "invalid request: "+tc.msg+" is out of uint256 range", "%T %s", tc.r, v)
		}
	}
	for _, r := range []interface{ Validate() error }{
		NewResourceRequest(contract, top),
		NewAccountRequest(contract, top, account),
		NewAssigneeRequest(contract, top, top),
		NewRolesRequest(contract, top, top, account),
		NewRootRolesRequest(contract, top, account),
	} {
		require.NoError(t, r.Validate(), "%T", r)
	}
}
