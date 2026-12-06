package migrationhelper

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/unlockedmigrationcontroller"
)

func TestConstructors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	md := unlockedmigrationcontroller.NewMigrationData("test", addr, addr, addr)
	groups := [][]*unlockedmigrationcontroller.MigrationData{{md}}
	children := NewLockedChildren("parent.eth", groups)

	require.Equal(t, &LockedChildren{ParentName: "parent.eth", Groups: groups}, children)
	require.Equal(t, &MigrateRequest{Contract: contract, Unwrapped: []*unlockedmigrationcontroller.MigrationData{md}, UnlockedGroups: groups, LockedGroups: groups, LockedChildren: []*LockedChildren{children}}, NewMigrateRequest(contract, []*unlockedmigrationcontroller.MigrationData{md}, groups, groups, []*LockedChildren{children}))
	require.Equal(t, &ParentNotMigratedError{Name: []byte{1}}, NewParentNotMigratedError([]byte{1}))
	require.Equal(t, &NotApprovedOperatorError{NFT: contract, Owner: addr}, NewNotApprovedOperatorError(contract, addr))
	require.ErrorIs(t, NewParentNotMigratedError([]byte{1}), ErrParentNotMigrated)
	require.ErrorIs(t, NewNotApprovedOperatorError(contract, addr), ErrNotApprovedOperator)
}

func TestValidate(t *testing.T) {
	contract := types.MustNewAddressFromHex("0xa8f86ee5cdd28703bd876f3a8c10b1de70f36899")
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	md := unlockedmigrationcontroller.NewMigrationData("test", addr, addr, addr)
	unnamed := &unlockedmigrationcontroller.MigrationData{Owner: addr, Subregistry: addr, Resolver: addr}
	ok := [][]*unlockedmigrationcontroller.MigrationData{{md}}

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"LockedChildren nil", (*LockedChildren)(nil), "invalid request: locked children are nil"},
		{"LockedChildren parent", NewLockedChildren("", ok), "invalid request: parent name is empty"},
		{"LockedChildren empty group", NewLockedChildren("parent.eth", [][]*unlockedmigrationcontroller.MigrationData{{}}), "[0]: invalid request: group is empty"},
		{"LockedChildren bad entry", NewLockedChildren("parent.eth", [][]*unlockedmigrationcontroller.MigrationData{{md, nil}}), "[0][1]: invalid request: migration data is nil"},
		{"MigrateRequest nil", (*MigrateRequest)(nil), "invalid request: request is nil"},
		{"MigrateRequest contract", NewMigrateRequest(nil, []*unlockedmigrationcontroller.MigrationData{md}, nil, nil, nil), "invalid request: contract is nil"},
		{"MigrateRequest empty", NewMigrateRequest(contract, nil, nil, nil, nil), "invalid request: nothing to migrate"},
		{"MigrateRequest unwrapped", NewMigrateRequest(contract, []*unlockedmigrationcontroller.MigrationData{md, unnamed}, nil, nil, nil), "unwrapped[1]: invalid request: label is empty"},
		{"MigrateRequest unlocked", NewMigrateRequest(contract, nil, [][]*unlockedmigrationcontroller.MigrationData{{md}, {}}, nil, nil), "unlockedGroups[1]: invalid request: group is empty"},
		{"MigrateRequest locked", NewMigrateRequest(contract, nil, nil, [][]*unlockedmigrationcontroller.MigrationData{{unnamed}}, nil), "lockedGroups[0][0]: invalid request: label is empty"},
		{"MigrateRequest children", NewMigrateRequest(contract, nil, nil, nil, []*LockedChildren{NewLockedChildren("parent.eth", ok), nil}), "lockedChildren[1]: invalid request: locked children are nil"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}

	require.NoError(t, NewLockedChildren("parent.eth", ok).Validate())
	require.NoError(t, NewMigrateRequest(contract, nil, nil, ok, nil).Validate())
	require.NoError(t, NewMigrateRequest(contract, []*unlockedmigrationcontroller.MigrationData{md}, ok, ok, []*LockedChildren{NewLockedChildren("parent.eth", ok)}).Validate())
}

func TestErrorMessages(t *testing.T) {
	nft := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	owner := types.MustNewAddressFromHex("0x179A862703a4adfb29896552DF9e307980D19285")

	require.EqualError(t, NewParentNotMigratedError([]byte("\x03eth\x00")), "parent not migrated: eth")
	require.EqualError(t, NewParentNotMigratedError([]byte{0x05, 'a'}), "parent not migrated: 0x0561")
	require.EqualError(t, NewParentNotMigratedError(nil), "parent not migrated: 0x")
	require.EqualError(t, NewNotApprovedOperatorError(nft, owner), "not approved operator: owner 0x179A862703a4adfb29896552DF9e307980D19285 on 0x0635513f179D50A207757E05759CbD106d7dFcE8")
}
