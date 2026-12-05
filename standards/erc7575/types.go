package erc7575

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ShareRequest is share()'s input on the vault at Contract.
type ShareRequest struct {
	Contract *types.Address
}

func NewShareRequest(contract *types.Address) *ShareRequest {
	return &ShareRequest{
		Contract: contract,
	}
}

func (r *ShareRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultRequest is vault(asset)'s input on the share token at Contract.
type VaultRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewVaultRequest(contract, asset *types.Address) *VaultRequest {
	return &VaultRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *VaultRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VaultUpdateEvent is the share token's VaultUpdate event: VaultUpdate(address indexed asset, address vault).
type VaultUpdateEvent struct {
	Contract *types.Address
	Asset    *types.Address
	Vault    *types.Address
}

func NewVaultUpdateEvent(contract, asset, vault *types.Address) *VaultUpdateEvent {
	return &VaultUpdateEvent{
		Contract: contract,
		Asset:    asset,
		Vault:    vault,
	}
}
