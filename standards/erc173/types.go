package erc173

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// TransferOwnershipRequest is transferOwnership(newOwner) on Contract, where a zero NewOwner renounces and a nil one is invalid.
type TransferOwnershipRequest struct {
	Contract *types.Address
	NewOwner *types.Address
}

func NewTransferOwnershipRequest(contract, newOwner *types.Address) *TransferOwnershipRequest {
	return &TransferOwnershipRequest{
		Contract: contract,
		NewOwner: newOwner,
	}
}

func (r *TransferOwnershipRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.NewOwner == nil {
		return fmt.Errorf("%w: newOwner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// OwnershipTransferredEvent is IERC173's OwnershipTransferred: Contract's owner changed from PreviousOwner to NewOwner.
type OwnershipTransferredEvent struct {
	Contract      *types.Address
	PreviousOwner *types.Address
	NewOwner      *types.Address
}

func NewOwnershipTransferredEvent(contract, previousOwner, newOwner *types.Address) *OwnershipTransferredEvent {
	return &OwnershipTransferredEvent{
		Contract:      contract,
		PreviousOwner: previousOwner,
		NewOwner:      newOwner,
	}
}

// IsInitial reports whether this is the first assignment, emitted at creation from the zero address.
func (e *OwnershipTransferredEvent) IsInitial() bool {
	return e != nil && e.PreviousOwner.IsZero()
}

// IsRenounce reports whether ownership was given up (NewOwner is the zero address).
func (e *OwnershipTransferredEvent) IsRenounce() bool {
	return e != nil && e.NewOwner.IsZero()
}
