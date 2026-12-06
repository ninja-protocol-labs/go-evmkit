package eip3668

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// CallRequest is an eth_call of Data on Contract that follows OffchainLookup reverts.
type CallRequest struct {
	Contract *types.Address
	Data     []byte
}

func NewCallRequest(contract *types.Address, data []byte) *CallRequest {
	return &CallRequest{
		Contract: contract,
		Data:     data,
	}
}

func (r *CallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CallResult is what the final call returned, the calldata that produced it (send it to make a transaction), and the lookups taken.
type CallResult struct {
	Return   []byte
	Calldata []byte
	Lookups  int
}
