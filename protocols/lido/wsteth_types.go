package lido

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// WstETHRequest is the input of the WstETH getters without arguments on Contract.
type WstETHRequest struct {
	Contract *types.Address
}

func NewWstETHRequest(contract *types.Address) *WstETHRequest {
	return &WstETHRequest{
		Contract: contract,
	}
}

func (r *WstETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// WrapRequest is wrap(stETHAmount)'s input on Contract, shared by Wrap, CallWrap and GetWstETHByStETH, where a zero Amount reverts with ErrZeroAmount.
type WrapRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewWrapRequest(contract *types.Address, amount *big.Int) *WrapRequest {
	return &WrapRequest{
		Contract: contract,
		Amount:   amount,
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

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnwrapRequest is unwrap(wstETHAmount)'s input on Contract, shared by Unwrap, CallUnwrap and GetStETHByWstETH, where a zero Amount reverts with ErrZeroAmount.
type UnwrapRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewUnwrapRequest(contract *types.Address, amount *big.Int) *UnwrapRequest {
	return &UnwrapRequest{
		Contract: contract,
		Amount:   amount,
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

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}
