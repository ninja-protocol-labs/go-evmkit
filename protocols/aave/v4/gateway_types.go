package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// GatewayRequest is the input of a NativeTokenGateway's parameterless getters on Contract.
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

// PositionManagerRequest is the input of a position manager's parameterless getters on Contract.
type PositionManagerRequest struct {
	Contract *types.Address
}

func NewPositionManagerRequest(contract *types.Address) *PositionManagerRequest {
	return &PositionManagerRequest{
		Contract: contract,
	}
}

func (r *PositionManagerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetSelfAsUserPositionManagerWithSigRequest is setSelfAsUserPositionManagerWithSig's input on a position manager Contract.
// Signature is OnBehalfOf's signature over a SetUserPositionManagersIntent with one update naming Contract, under the Spoke's NewSpokeDomain.
type SetSelfAsUserPositionManagerWithSigRequest struct {
	Contract   *types.Address
	Spoke      *types.Address
	OnBehalfOf *types.Address
	Approve    bool
	Nonce      *big.Int
	Deadline   *big.Int
	Signature  []byte
}

func NewSetSelfAsUserPositionManagerWithSigRequest(contract, spoke, onBehalfOf *types.Address, approve bool, nonce, deadline *big.Int, signature []byte) *SetSelfAsUserPositionManagerWithSigRequest {
	return &SetSelfAsUserPositionManagerWithSigRequest{
		Contract:   contract,
		Spoke:      spoke,
		OnBehalfOf: onBehalfOf,
		Approve:    approve,
		Nonce:      nonce,
		Deadline:   deadline,
		Signature:  signature,
	}
}

func (r *SetSelfAsUserPositionManagerWithSigRequest) Validate() error {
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

	if r.OnBehalfOf == nil {
		return fmt.Errorf("%w: onBehalfOf is nil", bind.ErrInvalidRequest)
	}

	if r.OnBehalfOf.IsZero() {
		return fmt.Errorf("%w: onBehalfOf is the zero address", bind.ErrInvalidRequest)
	}

	if r.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// IsSpokeRegisteredRequest is isSpokeRegistered(spoke)'s input on a gateway or position manager Contract.
type IsSpokeRegisteredRequest struct {
	Contract *types.Address
	Spoke    *types.Address
}

func NewIsSpokeRegisteredRequest(contract, spoke *types.Address) *IsSpokeRegisteredRequest {
	return &IsSpokeRegisteredRequest{
		Contract: contract,
		Spoke:    spoke,
	}
}

func (r *IsSpokeRegisteredRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SupplyNativeRequest is supplyNative(spoke, reserveId, amount)'s input on the gateway Contract.
type SupplyNativeRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewSupplyNativeRequest(contract, spoke *types.Address, reserveID, amount *big.Int) *SupplyNativeRequest {
	return &SupplyNativeRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

func (r *SupplyNativeRequest) Validate() error {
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

	return nil
}

// SupplyAsCollateralNativeRequest is supplyAsCollateralNative(spoke, reserveId, amount)'s input on the gateway Contract.
type SupplyAsCollateralNativeRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewSupplyAsCollateralNativeRequest(contract, spoke *types.Address, reserveID, amount *big.Int) *SupplyAsCollateralNativeRequest {
	return &SupplyAsCollateralNativeRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

func (r *SupplyAsCollateralNativeRequest) Validate() error {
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

	return nil
}

// WithdrawNativeRequest is withdrawNative(spoke, reserveId, amount)'s input on the gateway Contract.
type WithdrawNativeRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewWithdrawNativeRequest(contract, spoke *types.Address, reserveID, amount *big.Int) *WithdrawNativeRequest {
	return &WithdrawNativeRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

func (r *WithdrawNativeRequest) Validate() error {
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

	return nil
}

// BorrowNativeRequest is borrowNative(spoke, reserveId, amount)'s input on the gateway Contract.
type BorrowNativeRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewBorrowNativeRequest(contract, spoke *types.Address, reserveID, amount *big.Int) *BorrowNativeRequest {
	return &BorrowNativeRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

func (r *BorrowNativeRequest) Validate() error {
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

	return nil
}

// RepayNativeRequest is repayNative(spoke, reserveId, amount)'s input on the gateway Contract.
type RepayNativeRequest struct {
	Contract  *types.Address
	Spoke     *types.Address
	ReserveID *big.Int
	Amount    *big.Int
}

func NewRepayNativeRequest(contract, spoke *types.Address, reserveID, amount *big.Int) *RepayNativeRequest {
	return &RepayNativeRequest{
		Contract:  contract,
		Spoke:     spoke,
		ReserveID: reserveID,
		Amount:    amount,
	}
}

func (r *RepayNativeRequest) Validate() error {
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

	return nil
}
