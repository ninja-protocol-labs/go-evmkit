package erc5313

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// OwnerRequest is owner()'s input on Contract.
type OwnerRequest struct {
	Contract *types.Address
}

func NewOwnerRequest(contract *types.Address) *OwnerRequest {
	return &OwnerRequest{
		Contract: contract,
	}
}

func (r *OwnerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}
