package stakehub

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakeCreditRequest targets a StakeCredit view that takes no arguments.
type StakeCreditRequest struct {
	Contract *types.Address
}

func NewStakeCreditRequest(contract *types.Address) *StakeCreditRequest {
	return &StakeCreditRequest{
		Contract: contract,
	}
}

func (r *StakeCreditRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegatorRequest targets a StakeCredit view keyed by a delegator.
type DelegatorRequest struct {
	Contract  *types.Address
	Delegator *types.Address
}

func NewDelegatorRequest(contract, delegator *types.Address) *DelegatorRequest {
	return &DelegatorRequest{
		Contract:  contract,
		Delegator: delegator,
	}
}

func (r *DelegatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SharesRequest converts Shares of a StakeCredit to BNB.
type SharesRequest struct {
	Contract *types.Address
	Shares   *big.Int
}

func NewSharesRequest(contract *types.Address, shares *big.Int) *SharesRequest {
	return &SharesRequest{
		Contract: contract,
		Shares:   shares,
	}
}

func (r *SharesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// PooledBNBRequest converts a BNB Amount to StakeCredit shares.
type PooledBNBRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewPooledBNBRequest(contract *types.Address, amount *big.Int) *PooledBNBRequest {
	return &PooledBNBRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *PooledBNBRequest) Validate() error {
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

// LockedBNBsRequest sums the BNB of the first Number unbond requests of Delegator, where zero means all.
type LockedBNBsRequest struct {
	Contract  *types.Address
	Delegator *types.Address
	Number    *big.Int
}

func NewLockedBNBsRequest(contract, delegator *types.Address, number *big.Int) *LockedBNBsRequest {
	return &LockedBNBsRequest{
		Contract:  contract,
		Delegator: delegator,
		Number:    number,
	}
}

func (r *LockedBNBsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Number == nil {
		return fmt.Errorf("%w: number is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Number, 256) {
		return fmt.Errorf("%w: number is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnbondRequestAtRequest reads the unbond request at Index in Delegator's queue, oldest first.
type UnbondRequestAtRequest struct {
	Contract  *types.Address
	Delegator *types.Address
	Index     *big.Int
}

func NewUnbondRequestAtRequest(contract, delegator *types.Address, index *big.Int) *UnbondRequestAtRequest {
	return &UnbondRequestAtRequest{
		Contract:  contract,
		Delegator: delegator,
		Index:     index,
	}
}

func (r *UnbondRequestAtRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RecordRequest reads a StakeCredit record at Index, the day number block.timestamp / BREATHE_BLOCK_INTERVAL.
type RecordRequest struct {
	Contract *types.Address
	Index    *big.Int
}

func NewRecordRequest(contract *types.Address, index *big.Int) *RecordRequest {
	return &RecordRequest{
		Contract: contract,
		Index:    index,
	}
}

func (r *RecordRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnbondRequest mirrors StakeCredit.UnbondRequest: Shares burned for BNBAmount, claimable from UnlockTime.
type UnbondRequest struct {
	Shares     *big.Int
	BNBAmount  *big.Int
	UnlockTime *big.Int
}

func NewUnbondRequest(shares, bnbAmount, unlockTime *big.Int) *UnbondRequest {
	return &UnbondRequest{
		Shares:     shares,
		BNBAmount:  bnbAmount,
		UnlockTime: unlockTime,
	}
}
