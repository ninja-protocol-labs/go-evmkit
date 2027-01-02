package kinetiq

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakingManagerRequest targets a StakingManager view that takes no arguments.
type StakingManagerRequest struct {
	Contract *types.Address
}

func NewStakingManagerRequest(contract *types.Address) *StakingManagerRequest {
	return &StakingManagerRequest{
		Contract: contract,
	}
}

func (r *StakingManagerRequest) Validate() error {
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

// UserRequest targets a StakingManager view keyed by a user.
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

// WithdrawalIDRequest reads the User's queued withdrawal WithdrawalID, one of 0 through nextWithdrawalId(user) - 1.
type WithdrawalIDRequest struct {
	Contract     *types.Address
	User         *types.Address
	WithdrawalID *big.Int
}

func NewWithdrawalIDRequest(contract, user *types.Address, withdrawalID *big.Int) *WithdrawalIDRequest {
	return &WithdrawalIDRequest{
		Contract:     contract,
		User:         user,
		WithdrawalID: withdrawalID,
	}
}

func (r *WithdrawalIDRequest) Validate() error {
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

	if r.WithdrawalID == nil {
		return fmt.Errorf("%w: withdrawalID is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.WithdrawalID, 256) {
		return fmt.Errorf("%w: withdrawalID is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// StakeRequest is stake()'s input, staking Amount HYPE wei sent as msg.value, at least minStakeAmount and a multiple of 1e10.
type StakeRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewStakeRequest(contract *types.Address, amount *big.Int) *StakeRequest {
	return &StakeRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *StakeRequest) Validate() error {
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

// StakeToValidatorRequest is stake(validator)'s input, staking Amount HYPE wei with the active Validator instead of the current delegation.
type StakeToValidatorRequest struct {
	Contract  *types.Address
	Validator *types.Address
	Amount    *big.Int
}

func NewStakeToValidatorRequest(contract, validator *types.Address, amount *big.Int) *StakeToValidatorRequest {
	return &StakeToValidatorRequest{
		Contract:  contract,
		Validator: validator,
		Amount:    amount,
	}
}

func (r *StakeToValidatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Validator == nil {
		return fmt.Errorf("%w: validator is nil", bind.ErrInvalidRequest)
	}

	if r.Validator.IsZero() {
		return fmt.Errorf("%w: validator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// QueueWithdrawalRequest queues Amount kHYPE for withdrawal, which the manager pulls with transferFrom, so approve it first.
type QueueWithdrawalRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewQueueWithdrawalRequest(contract *types.Address, amount *big.Int) *QueueWithdrawalRequest {
	return &QueueWithdrawalRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *QueueWithdrawalRequest) Validate() error {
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

// ConfirmWithdrawalRequest pays out the sender's withdrawal WithdrawalID once its delay has passed.
type ConfirmWithdrawalRequest struct {
	Contract     *types.Address
	WithdrawalID *big.Int
}

func NewConfirmWithdrawalRequest(contract *types.Address, withdrawalID *big.Int) *ConfirmWithdrawalRequest {
	return &ConfirmWithdrawalRequest{
		Contract:     contract,
		WithdrawalID: withdrawalID,
	}
}

func (r *ConfirmWithdrawalRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.WithdrawalID == nil {
		return fmt.Errorf("%w: withdrawalID is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.WithdrawalID, 256) {
		return fmt.Errorf("%w: withdrawalID is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// BatchConfirmWithdrawalsRequest pays out the sender's withdrawals WithdrawalIDs, skipping the ones not yet claimable.
type BatchConfirmWithdrawalsRequest struct {
	Contract      *types.Address
	WithdrawalIDs []*big.Int
}

func NewBatchConfirmWithdrawalsRequest(contract *types.Address, withdrawalIDs []*big.Int) *BatchConfirmWithdrawalsRequest {
	return &BatchConfirmWithdrawalsRequest{
		Contract:      contract,
		WithdrawalIDs: withdrawalIDs,
	}
}

func (r *BatchConfirmWithdrawalsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.WithdrawalIDs) == 0 {
		return fmt.Errorf("%w: withdrawalIDs is empty", bind.ErrInvalidRequest)
	}

	for i, id := range r.WithdrawalIDs {
		if id == nil || !ops.IsUint(id, 256) {
			return fmt.Errorf("%w: withdrawalIDs[%d] is nil or out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// InstantUnstakeRequest swaps Amount kHYPE for HYPE from the instant unstake buffer at a fee, reverting below MinHYPEOut, and needs a kHYPE approval.
type InstantUnstakeRequest struct {
	Contract   *types.Address
	Amount     *big.Int
	MinHYPEOut *big.Int
}

func NewInstantUnstakeRequest(contract *types.Address, amount, minHYPEOut *big.Int) *InstantUnstakeRequest {
	return &InstantUnstakeRequest{
		Contract:   contract,
		Amount:     amount,
		MinHYPEOut: minHYPEOut,
	}
}

func (r *InstantUnstakeRequest) Validate() error {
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

	if r.MinHYPEOut == nil {
		return fmt.Errorf("%w: minHYPEOut is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.MinHYPEOut, 256) {
		return fmt.Errorf("%w: minHYPEOut is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// StakingAccountantRequest targets a StakingAccountant view that takes no arguments.
type StakingAccountantRequest struct {
	Contract *types.Address
}

func NewStakingAccountantRequest(contract *types.Address) *StakingAccountantRequest {
	return &StakingAccountantRequest{
		Contract: contract,
	}
}

func (r *StakingAccountantRequest) Validate() error {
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

// InstantUnstakePoolRequest targets an InstantUnstakePool view that takes no arguments.
type InstantUnstakePoolRequest struct {
	Contract *types.Address
}

func NewInstantUnstakePoolRequest(contract *types.Address) *InstantUnstakePoolRequest {
	return &InstantUnstakePoolRequest{
		Contract: contract,
	}
}

func (r *InstantUnstakePoolRequest) Validate() error {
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

// AmountRequest converts Amount between HYPE and kHYPE, or previews an instant unstake of Amount kHYPE.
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

// WithdrawalRequest is withdrawalRequests' result: HYPEAmount paid for KHYPEAmount kHYPE plus a KHYPEFee, queued at Timestamp, with BufferUsed covered by the buffer.
type WithdrawalRequest struct {
	HYPEAmount  *big.Int
	KHYPEAmount *big.Int
	KHYPEFee    *big.Int
	BufferUsed  *big.Int
	Timestamp   *big.Int
}

func NewWithdrawalRequest(hypeAmount, kHYPEAmount, kHYPEFee, bufferUsed, timestamp *big.Int) *WithdrawalRequest {
	return &WithdrawalRequest{
		HYPEAmount:  hypeAmount,
		KHYPEAmount: kHYPEAmount,
		KHYPEFee:    kHYPEFee,
		BufferUsed:  bufferUsed,
		Timestamp:   timestamp,
	}
}

// InstantUnstakePreview is previewInstantUnstake's result: the HYPEAmount paid, the KHYPEFee at FeeRateBps, and whether the buffer covers it.
type InstantUnstakePreview struct {
	HYPEAmount       *big.Int
	KHYPEFee         *big.Int
	FeeRateBps       *big.Int
	BufferSufficient bool
}

func NewInstantUnstakePreview(hypeAmount, kHYPEFee, feeRateBps *big.Int, bufferSufficient bool) *InstantUnstakePreview {
	return &InstantUnstakePreview{
		HYPEAmount:       hypeAmount,
		KHYPEFee:         kHYPEFee,
		FeeRateBps:       feeRateBps,
		BufferSufficient: bufferSufficient,
	}
}
