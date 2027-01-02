package savax

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakedAvaxRequest targets a StakedAvax call that takes no arguments.
type StakedAvaxRequest struct {
	Contract *types.Address
}

func NewStakedAvaxRequest(contract *types.Address) *StakedAvaxRequest {
	return &StakedAvaxRequest{
		Contract: contract,
	}
}

func (r *StakedAvaxRequest) Validate() error {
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

// AvaxAmountRequest converts Amount AVAX wei to sAVAX shares at the current rate.
type AvaxAmountRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewAvaxAmountRequest(contract *types.Address, amount *big.Int) *AvaxAmountRequest {
	return &AvaxAmountRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *AvaxAmountRequest) Validate() error {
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

// SharesRequest names Shares of sAVAX, converted to AVAX or queued for unlock.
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

// UserRequest targets a StakedAvax view keyed by a user.
type UserRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewUserRequest(contract, user *types.Address) *UserRequest {
	return &UserRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *UserRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// UserIndexRequest reads the User's unlock request at Index, one of 0 through getUnlockRequestCount(user) - 1.
type UserIndexRequest struct {
	Contract *types.Address
	User     *types.Address
	Index    *big.Int
}

func NewUserIndexRequest(contract, user *types.Address, index *big.Int) *UserIndexRequest {
	return &UserIndexRequest{
		Contract: contract,
		User:     user,
		Index:    index,
	}
}

func (r *UserIndexRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawalRequestsRequest reads the User's unlock requests from index From up to but excluding To, which the contract clamps to the count.
type WithdrawalRequestsRequest struct {
	Contract *types.Address
	User     *types.Address
	From     *big.Int
	To       *big.Int
}

func NewWithdrawalRequestsRequest(contract, user *types.Address, from, to *big.Int) *WithdrawalRequestsRequest {
	return &WithdrawalRequestsRequest{
		Contract: contract,
		User:     user,
		From:     from,
		To:       to,
	}
}

func (r *WithdrawalRequestsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
	}

	if r.From == nil {
		return fmt.Errorf("%w: from is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.From, 256) {
		return fmt.Errorf("%w: from is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.To == nil {
		return fmt.Errorf("%w: to is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.To, 256) {
		return fmt.Errorf("%w: to is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// SubmitRequest is submit()'s input, staking Amount AVAX wei sent as msg.value for sAVAX.
type SubmitRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewSubmitRequest(contract *types.Address, amount *big.Int) *SubmitRequest {
	return &SubmitRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *SubmitRequest) Validate() error {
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

// RedeemRequest names the sender's unlock request at UnlockIndex, which shifts as earlier requests are removed.
type RedeemRequest struct {
	Contract    *types.Address
	UnlockIndex *big.Int
}

func NewRedeemRequest(contract *types.Address, unlockIndex *big.Int) *RedeemRequest {
	return &RedeemRequest{
		Contract:    contract,
		UnlockIndex: unlockIndex,
	}
}

func (r *RedeemRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.UnlockIndex == nil {
		return fmt.Errorf("%w: unlockIndex is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.UnlockIndex, 256) {
		return fmt.Errorf("%w: unlockIndex is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UnlockRequest is userUnlockRequests(user, index)'s result, when the request started and the shares it queued.
type UnlockRequest struct {
	StartedAt   *big.Int
	ShareAmount *big.Int
}

func NewUnlockRequest(startedAt, shareAmount *big.Int) *UnlockRequest {
	return &UnlockRequest{
		StartedAt:   startedAt,
		ShareAmount: shareAmount,
	}
}

// WithdrawalRequest is one getWithdrawalRequests entry, redeemable past cooldown once fundedWithdrawalAvax reaches CumulativeEnd.
type WithdrawalRequest struct {
	StartedAt     *big.Int
	ShareAmount   *big.Int
	AvaxAmount    *big.Int
	CumulativeEnd *big.Int
}

func NewWithdrawalRequest(startedAt, shareAmount, avaxAmount, cumulativeEnd *big.Int) *WithdrawalRequest {
	return &WithdrawalRequest{
		StartedAt:     startedAt,
		ShareAmount:   shareAmount,
		AvaxAmount:    avaxAmount,
		CumulativeEnd: cumulativeEnd,
	}
}
