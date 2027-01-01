package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// EtherFiRequest is the input of the ether.fi getters without arguments on Contract.
type EtherFiRequest struct {
	Contract *types.Address
}

func NewEtherFiRequest(contract *types.Address) *EtherFiRequest {
	return &EtherFiRequest{
		Contract: contract,
	}
}

func (r *EtherFiRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AccountRequest is the input of the ether.fi getters taking an account on Contract, such as shares(account) and getTotalEtherClaimOf(account).
type AccountRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewAccountRequest(contract, account *types.Address) *AccountRequest {
	return &AccountRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *AccountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AmountRequest is the input of the ether.fi conversions taking one amount on Contract, such as amountForShare(amount) and getEETHByWeETH(amount).
type AmountRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewAmountRequest(contract *types.Address, amount *big.Int) *AmountRequest {
	return &AmountRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *AmountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestIDRequest is the input of the WithdrawRequestNFT getters taking a request ID on Contract.
type RequestIDRequest struct {
	Contract  *types.Address
	RequestID *big.Int
}

func NewRequestIDRequest(contract *types.Address, requestID *big.Int) *RequestIDRequest {
	return &RequestIDRequest{
		Contract:  contract,
		RequestID: requestID,
	}
}

func (r *RequestIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.RequestID == nil {
		return fmt.Errorf("%w: requestId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestID, 256) {
		return fmt.Errorf("%w: requestId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// PermitInput mirrors ether.fi's PermitInput: the EIP-2612 eETH permit the pool or weETH submits for the sender before pulling its eETH, skipped silently if it fails.
type PermitInput struct {
	Value     *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewPermitInput(value, deadline *big.Int, signature *types.Signature) *PermitInput {
	return &PermitInput{
		Value:     value,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (p *PermitInput) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: permit is nil", bind.ErrInvalidRequest)
	}

	if p.Value == nil {
		return fmt.Errorf("%w: permit value is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Value, 256) {
		return fmt.Errorf("%w: permit value is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: permit deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: permit deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Signature == nil || p.Signature.IsZero() {
		return fmt.Errorf("%w: permit signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}
