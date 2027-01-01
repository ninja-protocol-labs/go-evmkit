package rocketpool

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// RocketPoolRequest is the input of the Rocket Pool getters without arguments on Contract.
type RocketPoolRequest struct {
	Contract *types.Address
}

func NewRocketPoolRequest(contract *types.Address) *RocketPoolRequest {
	return &RocketPoolRequest{
		Contract: contract,
	}
}

func (r *RocketPoolRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}
