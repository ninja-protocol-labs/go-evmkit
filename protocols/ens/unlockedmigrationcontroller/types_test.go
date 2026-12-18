package unlockedmigrationcontroller

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestConstructors(t *testing.T) {
	token := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	md := NewMigrationData("test", addr, addr, addr)

	require.Equal(t, &MigrationData{Label: "test", Owner: addr, Subregistry: addr, Resolver: addr}, md)
	require.Equal(t, &ContractRequest{Contract: controller}, NewContractRequest(controller))
	require.Equal(t, &NamerRequest{Contract: controller, Namer: addr}, NewNamerRequest(controller, addr))
	require.Equal(t, &MigrateRequest{Token: token, Controller: controller, From: addr, Data: md}, NewMigrateRequest(token, controller, addr, md))
	require.Equal(t, &MigrateBatchRequest{Token: token, Controller: controller, From: addr, Data: []MigrationData{*md}}, NewMigrateBatchRequest(token, controller, addr, []MigrationData{*md}))
	require.Equal(t, &TokenError{Err: ErrNameIsLocked, TokenID: big.NewInt(7)}, NewTokenError(ErrNameIsLocked, big.NewInt(7)))
	require.Equal(t, &UnauthorizedCallerError{Caller: addr}, NewUnauthorizedCallerError(addr))
}

func TestValidate(t *testing.T) {
	token := types.MustNewAddressFromHex("0x0635513f179D50A207757E05759CbD106d7dFcE8")
	controller := types.MustNewAddressFromHex("0x2a35b94df22cc7354570be2284655e2cdc0e64a2")
	addr := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	md := NewMigrationData("test", addr, addr, addr)

	tests := []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"MigrationData nil", (*MigrationData)(nil), "migration data is nil"},
		{"MigrationData label", &MigrationData{Owner: addr, Subregistry: addr, Resolver: addr}, "label is empty"},
		{"MigrationData owner", &MigrationData{Label: "test", Subregistry: addr, Resolver: addr}, "owner is nil or zero"},
		{"MigrationData zero owner", NewMigrationData("test", types.ZeroAddress(), addr, addr), "owner is nil or zero"},
		{"MigrationData subregistry", &MigrationData{Label: "test", Owner: addr, Resolver: addr}, "subregistry is nil"},
		{"MigrationData resolver", &MigrationData{Label: "test", Owner: addr, Subregistry: addr}, "resolver is nil"},
		{"ContractRequest nil", (*ContractRequest)(nil), "request is nil"},
		{"ContractRequest contract", &ContractRequest{}, "contract is nil"},
		{"NamerRequest nil", (*NamerRequest)(nil), "request is nil"},
		{"NamerRequest contract", &NamerRequest{Namer: addr}, "contract is nil"},
		{"NamerRequest namer", &NamerRequest{Contract: controller}, "namer is nil"},
		{"MigrateRequest nil", (*MigrateRequest)(nil), "request is nil"},
		{"MigrateRequest token", &MigrateRequest{Controller: controller, From: addr, Data: md}, "token is nil"},
		{"MigrateRequest controller", &MigrateRequest{Token: token, From: addr, Data: md}, "controller is nil"},
		{"MigrateRequest from", &MigrateRequest{Token: token, Controller: controller, Data: md}, "from is nil"},
		{"MigrateRequest data", &MigrateRequest{Token: token, Controller: controller, From: addr}, "migration data is nil"},
		{"MigrateBatchRequest nil", (*MigrateBatchRequest)(nil), "request is nil"},
		{"MigrateBatchRequest token", &MigrateBatchRequest{Controller: controller, From: addr, Data: []MigrationData{*md}}, "token is nil"},
		{"MigrateBatchRequest controller", &MigrateBatchRequest{Token: token, From: addr, Data: []MigrationData{*md}}, "controller is nil"},
		{"MigrateBatchRequest from", &MigrateBatchRequest{Token: token, Controller: controller, Data: []MigrationData{*md}}, "from is nil"},
		{"MigrateBatchRequest empty", &MigrateBatchRequest{Token: token, Controller: controller, From: addr}, "data is empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, "invalid request: "+tc.want)
		})
	}

	err := NewMigrateBatchRequest(token, controller, addr, []MigrationData{*md, {Owner: addr, Subregistry: addr, Resolver: addr}}).Validate()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "data[1]: invalid request: label is empty")

	require.NoError(t, md.Validate())
	require.NoError(t, NewMigrationData("test", addr, types.ZeroAddress(), types.ZeroAddress()).Validate())
	require.NoError(t, NewMigrateRequest(token, controller, addr, md).Validate())
	require.NoError(t, NewMigrateBatchRequest(token, controller, addr, []MigrationData{*md, *md}).Validate())
}
