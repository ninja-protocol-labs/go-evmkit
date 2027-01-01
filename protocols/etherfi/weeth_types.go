package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// WrapRequest is wrap(eETHAmount)'s input on Contract, pulling EETHAmount eETH from the sender.
type WrapRequest struct {
	Contract   *types.Address
	EETHAmount *big.Int
}

func NewWrapRequest(contract *types.Address, eETHAmount *big.Int) *WrapRequest {
	return &WrapRequest{
		Contract:   contract,
		EETHAmount: eETHAmount,
	}
}

func (r *WrapRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.EETHAmount == nil {
		return fmt.Errorf("%w: eETHAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.EETHAmount, 256) {
		return fmt.Errorf("%w: eETHAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// WrapWithPermitRequest is wrapWithPermit(eETHAmount, permit)'s input on Contract, whose Permit lets weETH pull the sender's eETH.
type WrapWithPermitRequest struct {
	Contract   *types.Address
	EETHAmount *big.Int
	Permit     *PermitInput
}

func NewWrapWithPermitRequest(contract *types.Address, eETHAmount *big.Int, permit *PermitInput) *WrapWithPermitRequest {
	return &WrapWithPermitRequest{
		Contract:   contract,
		EETHAmount: eETHAmount,
		Permit:     permit,
	}
}

func (r *WrapWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.EETHAmount == nil {
		return fmt.Errorf("%w: eETHAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.EETHAmount, 256) {
		return fmt.Errorf("%w: eETHAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if err := r.Permit.Validate(); err != nil {
		return err
	}

	return nil
}

// UnwrapRequest is unwrap(weETHAmount)'s input on Contract, burning WeETHAmount weETH of the sender.
type UnwrapRequest struct {
	Contract    *types.Address
	WeETHAmount *big.Int
}

func NewUnwrapRequest(contract *types.Address, weETHAmount *big.Int) *UnwrapRequest {
	return &UnwrapRequest{
		Contract:    contract,
		WeETHAmount: weETHAmount,
	}
}

func (r *UnwrapRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.WeETHAmount == nil {
		return fmt.Errorf("%w: weETHAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.WeETHAmount, 256) {
		return fmt.Errorf("%w: weETHAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}
