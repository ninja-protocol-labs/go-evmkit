package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// GatewayRequest is the input of the WrappedTokenGatewayV3 getters on Contract.
type GatewayRequest struct {
	Contract *types.Address
}

func NewGatewayRequest(contract *types.Address) *GatewayRequest {
	return &GatewayRequest{
		Contract: contract,
	}
}

func (r *GatewayRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositETHRequest is depositETH's input on the gateway Contract, sending Amount as msg.value to supply WETH for OnBehalfOf.
// Current gateways ignore Pool and use the POOL() they were deployed with, so compare it with the gateway's Pool getter before sending.
type DepositETHRequest struct {
	Contract     *types.Address
	Pool         *types.Address
	OnBehalfOf   *types.Address
	Amount       *big.Int
	ReferralCode uint16
}

func NewDepositETHRequest(contract, pool, onBehalfOf *types.Address, amount *big.Int, referralCode uint16) *DepositETHRequest {
	return &DepositETHRequest{
		Contract:     contract,
		Pool:         pool,
		OnBehalfOf:   onBehalfOf,
		Amount:       amount,
		ReferralCode: referralCode,
	}
}

func (r *DepositETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Pool == nil {
		return fmt.Errorf("%w: pool is nil", bind.ErrInvalidRequest)
	}

	if r.Pool.IsZero() {
		return fmt.Errorf("%w: pool is the zero address", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if ops.BigIsNegative(r.Amount) {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawETHRequest is withdrawETH's input on the gateway Contract, where MaxAmount withdraws the whole aWETH balance.
// Pool is ignored by current gateways in favor of their deployed POOL() (see DepositETHRequest).
type WithdrawETHRequest struct {
	Contract *types.Address
	Pool     *types.Address
	Amount   *big.Int
	To       *types.Address
}

func NewWithdrawETHRequest(contract, pool *types.Address, amount *big.Int, to *types.Address) *WithdrawETHRequest {
	return &WithdrawETHRequest{
		Contract: contract,
		Pool:     pool,
		Amount:   amount,
		To:       to,
	}
}

func (r *WithdrawETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Pool == nil {
		return fmt.Errorf("%w: pool is nil", bind.ErrInvalidRequest)
	}

	if r.Pool.IsZero() {
		return fmt.Errorf("%w: pool is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if ops.BigIsNegative(r.Amount) {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.To.IsZero() {
		return fmt.Errorf("%w: to is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RepayETHRequest is repayETH's input on the gateway Contract, where Amount caps the repayment and MaxAmount repays the whole variable debt.
// Pool is ignored by current gateways in favor of their deployed POOL() (see DepositETHRequest).
type RepayETHRequest struct {
	Contract   *types.Address
	Pool       *types.Address
	Amount     *big.Int
	OnBehalfOf *types.Address
}

func NewRepayETHRequest(contract, pool *types.Address, amount *big.Int, onBehalfOf *types.Address) *RepayETHRequest {
	return &RepayETHRequest{
		Contract:   contract,
		Pool:       pool,
		Amount:     amount,
		OnBehalfOf: onBehalfOf,
	}
}

func (r *RepayETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Pool == nil {
		return fmt.Errorf("%w: pool is nil", bind.ErrInvalidRequest)
	}

	if r.Pool.IsZero() {
		return fmt.Errorf("%w: pool is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if ops.BigIsNegative(r.Amount) {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BorrowETHRequest is borrowETH's input on the gateway Contract, borrowing at the variable rate against the signer's delegation.
// Pool is ignored by current gateways in favor of their deployed POOL() (see DepositETHRequest).
type BorrowETHRequest struct {
	Contract     *types.Address
	Pool         *types.Address
	Amount       *big.Int
	ReferralCode uint16
}

func NewBorrowETHRequest(contract, pool *types.Address, amount *big.Int, referralCode uint16) *BorrowETHRequest {
	return &BorrowETHRequest{
		Contract:     contract,
		Pool:         pool,
		Amount:       amount,
		ReferralCode: referralCode,
	}
}

func (r *BorrowETHRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Pool == nil {
		return fmt.Errorf("%w: pool is nil", bind.ErrInvalidRequest)
	}

	if r.Pool.IsZero() {
		return fmt.Errorf("%w: pool is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if ops.BigIsNegative(r.Amount) {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawETHWithPermitRequest is withdrawETHWithPermit's input on the gateway Contract, where Signature is an aWETH permit for Amount to the gateway.
// Pool is ignored by current gateways in favor of their deployed POOL() (see DepositETHRequest).
type WithdrawETHWithPermitRequest struct {
	Contract  *types.Address
	Pool      *types.Address
	Amount    *big.Int
	To        *types.Address
	Deadline  *big.Int
	Signature *types.Signature
}

func NewWithdrawETHWithPermitRequest(contract, pool *types.Address, amount *big.Int, to *types.Address, deadline *big.Int, signature *types.Signature) *WithdrawETHWithPermitRequest {
	return &WithdrawETHWithPermitRequest{
		Contract:  contract,
		Pool:      pool,
		Amount:    amount,
		To:        to,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *WithdrawETHWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Pool == nil {
		return fmt.Errorf("%w: pool is nil", bind.ErrInvalidRequest)
	}

	if r.Pool.IsZero() {
		return fmt.Errorf("%w: pool is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if ops.BigIsNegative(r.Amount) {
		return fmt.Errorf("%w: amount is negative", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(r.Amount) {
		return fmt.Errorf("%w: %w: amount is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount exceeds uint256", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if r.To.IsZero() {
		return fmt.Errorf("%w: to is the zero address", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}
