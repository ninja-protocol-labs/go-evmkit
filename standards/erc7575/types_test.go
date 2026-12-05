package erc7575

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestShareRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	require.Equal(t, &ShareRequest{Contract: contract}, NewShareRequest(contract))
	require.NoError(t, NewShareRequest(contract).Validate())

	var nilReq *ShareRequest
	require.ErrorIs(t, nilReq.Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, NewShareRequest(nil).Validate(), "invalid request: contract is nil")
}

func TestVaultRequest(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	asset := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	require.Equal(t, &VaultRequest{Contract: contract, Asset: asset}, NewVaultRequest(contract, asset))
	require.NoError(t, NewVaultRequest(contract, asset).Validate())

	var nilReq *VaultRequest
	require.ErrorIs(t, nilReq.Validate(), bind.ErrInvalidRequest)
	require.EqualError(t, NewVaultRequest(nil, asset).Validate(), "invalid request: contract is nil")
	require.EqualError(t, NewVaultRequest(contract, nil).Validate(), "invalid request: asset is nil")
}

func TestNewVaultUpdateEvent(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	asset := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	vault := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	require.Equal(t, &VaultUpdateEvent{Contract: contract, Asset: asset, Vault: vault}, NewVaultUpdateEvent(contract, asset, vault))
}
