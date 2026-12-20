package v3

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// AddressID returns the provider key for name: its ASCII bytes padded right to 32, as Solidity's bytes32("POOL").
func AddressID(name string) (*types.Hash, error) {
	if len(name) > types.HashLength {
		return nil, fmt.Errorf("%w: id %q is longer than %d bytes", bind.ErrInvalidRequest, name, types.HashLength)
	}
	return types.NewHashFromBytes(ops.PadRight([]byte(name), types.HashLength)), nil
}

// AddressesProviderRequest is the input of PoolAddressesProvider's parameterless getters on Contract.
type AddressesProviderRequest struct {
	Contract *types.Address
}

func NewAddressesProviderRequest(contract *types.Address) *AddressesProviderRequest {
	return &AddressesProviderRequest{
		Contract: contract,
	}
}

func (r *AddressesProviderRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetAddressRequest is getAddress(id)'s input on Contract, where ID is the bytes32 key AddressID builds.
type GetAddressRequest struct {
	Contract *types.Address
	ID       *types.Hash
}

func NewGetAddressRequest(contract *types.Address, id *types.Hash) *GetAddressRequest {
	return &GetAddressRequest{
		Contract: contract,
		ID:       id,
	}
}

func (r *GetAddressRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.ID == nil {
		return fmt.Errorf("%w: id is nil", bind.ErrInvalidRequest)
	}

	return nil
}
