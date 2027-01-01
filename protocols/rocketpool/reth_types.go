package rocketpool

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// RethAmountRequest is getEthValue(rethAmount)'s input on Contract.
type RethAmountRequest struct {
	Contract   *types.Address
	RethAmount *big.Int
}

func NewRethAmountRequest(contract *types.Address, rethAmount *big.Int) *RethAmountRequest {
	return &RethAmountRequest{
		Contract:   contract,
		RethAmount: rethAmount,
	}
}

func (r *RethAmountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RethAmount == nil {
		return fmt.Errorf("%w: rethAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RethAmount, 256) {
		return fmt.Errorf("%w: rethAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// EthAmountRequest is getRethValue(ethAmount)'s input on Contract.
type EthAmountRequest struct {
	Contract  *types.Address
	EthAmount *big.Int
}

func NewEthAmountRequest(contract *types.Address, ethAmount *big.Int) *EthAmountRequest {
	return &EthAmountRequest{
		Contract:  contract,
		EthAmount: ethAmount,
	}
}

func (r *EthAmountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.EthAmount == nil {
		return fmt.Errorf("%w: ethAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.EthAmount, 256) {
		return fmt.Errorf("%w: ethAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// BurnRequest is burn(rethAmount)'s input on Contract.
type BurnRequest struct {
	Contract   *types.Address
	RethAmount *big.Int
}

func NewBurnRequest(contract *types.Address, rethAmount *big.Int) *BurnRequest {
	return &BurnRequest{
		Contract:   contract,
		RethAmount: rethAmount,
	}
}

func (r *BurnRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.RethAmount == nil {
		return fmt.Errorf("%w: rethAmount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RethAmount, 256) {
		return fmt.Errorf("%w: rethAmount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// TokensMintedEvent is a decoded TokensMinted log: To received Amount rETH for EthAmount wei after the deposit fee, at Time.
type TokensMintedEvent struct {
	Contract  *types.Address
	To        *types.Address
	Amount    *big.Int
	EthAmount *big.Int
	Time      *big.Int
}

func NewTokensMintedEvent(contract, to *types.Address, amount, ethAmount, time *big.Int) *TokensMintedEvent {
	return &TokensMintedEvent{
		Contract:  contract,
		To:        to,
		Amount:    amount,
		EthAmount: ethAmount,
		Time:      time,
	}
}

// TokensBurnedEvent is a decoded TokensBurned log: From burned Amount rETH for EthAmount wei at Time.
type TokensBurnedEvent struct {
	Contract  *types.Address
	From      *types.Address
	Amount    *big.Int
	EthAmount *big.Int
	Time      *big.Int
}

func NewTokensBurnedEvent(contract, from *types.Address, amount, ethAmount, time *big.Int) *TokensBurnedEvent {
	return &TokensBurnedEvent{
		Contract:  contract,
		From:      from,
		Amount:    amount,
		EthAmount: ethAmount,
		Time:      time,
	}
}
