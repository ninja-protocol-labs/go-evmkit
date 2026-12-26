package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// SupplyOnBehalfOfRequest is supplyOnBehalfOf(spoke, reserveId, amount, onBehalfOf)'s input on the Giver Contract, which OnBehalfOf must have approved on Spoke.
type SupplyOnBehalfOfRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewSupplyOnBehalfOfRequest(contract, spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *SupplyOnBehalfOfRequest {
	return &SupplyOnBehalfOfRequest{
		Contract:   contract,
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *SupplyOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RepayOnBehalfOfRequest is repayOnBehalfOf(spoke, reserveId, amount, onBehalfOf)'s input on the Giver Contract, where Amount above the debt repays it all and MaxAmount is refused.
type RepayOnBehalfOfRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	ReserveID  *big.Int
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewRepayOnBehalfOfRequest(contract, spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) *RepayOnBehalfOfRequest {
	return &RepayOnBehalfOfRequest{
		Contract:   contract,
		Spoke:      spoke,
		ReserveID:  reserveID,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *RepayOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke.IsZero() {
		return fmt.Errorf("%w: spoke is the zero address", bind.ErrInvalidRequest)
	}

	if r.ReserveID == nil {
		return fmt.Errorf("%w: reserveId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserveId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if r.Amount.Cmp(MaxAmount()) == 0 {
		return fmt.Errorf("%w: %w: amount is type(uint256).max", bind.ErrInvalidRequest, ErrRepayOnBehalfMaxUintNotAllowed)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SupplyOnBehalfOfEvent is a SupplyOnBehalfOf log, where Caller paid into OnBehalfOf's supply, with Contract the Giver that emitted it.
type SupplyOnBehalfOfEvent struct {
	Contract       *types.Address
	Spoke          *types.Address
	Caller         *types.Address
	OnBehalfOf     *types.Address
	ReserveID      *big.Int
	SuppliedShares *big.Int
	SuppliedAmount *big.Int
}

func NewSupplyOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address, reserveID, suppliedShares, suppliedAmount *big.Int) *SupplyOnBehalfOfEvent {
	return &SupplyOnBehalfOfEvent{
		Contract:       contract,
		Spoke:          spoke,
		Caller:         caller,
		OnBehalfOf:     onBehalfOf,
		ReserveID:      reserveID,
		SuppliedShares: suppliedShares,
		SuppliedAmount: suppliedAmount,
	}
}

// RepayOnBehalfOfEvent is a RepayOnBehalfOf log, where Caller paid OnBehalfOf's debt, with Contract the Giver that emitted it.
type RepayOnBehalfOfEvent struct {
	Contract     *types.Address
	Spoke        *types.Address
	Caller       *types.Address
	OnBehalfOf   *types.Address
	ReserveID    *big.Int
	RepaidShares *big.Int
	RepaidAmount *big.Int
}

func NewRepayOnBehalfOfEvent(contract, spoke, caller, onBehalfOf *types.Address, reserveID, repaidShares, repaidAmount *big.Int) *RepayOnBehalfOfEvent {
	return &RepayOnBehalfOfEvent{
		Contract:     contract,
		Spoke:        spoke,
		Caller:       caller,
		OnBehalfOf:   onBehalfOf,
		ReserveID:    reserveID,
		RepaidShares: repaidShares,
		RepaidAmount: repaidAmount,
	}
}
