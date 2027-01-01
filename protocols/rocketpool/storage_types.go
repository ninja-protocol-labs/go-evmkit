package rocketpool

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// GetAddressRequest is getAddress(key)'s input on Contract, with the key from ContractAddressKey for a contract name.
type GetAddressRequest struct {
	Contract *types.Address
	Key      [32]byte
}

func NewGetAddressRequest(contract *types.Address, key [32]byte) *GetAddressRequest {
	return &GetAddressRequest{
		Contract: contract,
		Key:      key,
	}
}

func (r *GetAddressRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}
