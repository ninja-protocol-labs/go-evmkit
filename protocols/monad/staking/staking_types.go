package staking

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakingRequest targets a staking precompile view that takes no arguments.
type StakingRequest struct {
	Contract *types.Address
}

func NewStakingRequest(contract *types.Address) *StakingRequest {
	return &StakingRequest{
		Contract: contract,
	}
}

func (r *StakingRequest) Validate() error {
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

// ValidatorRequest names the validator with ValidatorID, for its view or for compounding or claiming the sender's rewards there.
type ValidatorRequest struct {
	Contract    *types.Address
	ValidatorID uint64
}

func NewValidatorRequest(contract *types.Address, validatorID uint64) *ValidatorRequest {
	return &ValidatorRequest{
		Contract:    contract,
		ValidatorID: validatorID,
	}
}

func (r *ValidatorRequest) Validate() error {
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

// DelegatorRequest reads the Delegator's position with the validator ValidatorID.
type DelegatorRequest struct {
	Contract    *types.Address
	ValidatorID uint64
	Delegator   *types.Address
}

func NewDelegatorRequest(contract *types.Address, validatorID uint64, delegator *types.Address) *DelegatorRequest {
	return &DelegatorRequest{
		Contract:    contract,
		ValidatorID: validatorID,
		Delegator:   delegator,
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

// WithdrawalIDRequest reads the Delegator's withdrawal WithdrawID from the validator ValidatorID.
type WithdrawalIDRequest struct {
	Contract    *types.Address
	ValidatorID uint64
	Delegator   *types.Address
	WithdrawID  uint8
}

func NewWithdrawalIDRequest(contract *types.Address, validatorID uint64, delegator *types.Address, withdrawID uint8) *WithdrawalIDRequest {
	return &WithdrawalIDRequest{
		Contract:    contract,
		ValidatorID: validatorID,
		Delegator:   delegator,
		WithdrawID:  withdrawID,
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

	if r.Delegator == nil {
		return fmt.Errorf("%w: delegator is nil", bind.ErrInvalidRequest)
	}

	if r.Delegator.IsZero() {
		return fmt.Errorf("%w: delegator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidatorSetRequest reads a page of a validator set from StartIndex, continued with the returned NextIndex until IsDone.
type ValidatorSetRequest struct {
	Contract   *types.Address
	StartIndex uint32
}

func NewValidatorSetRequest(contract *types.Address, startIndex uint32) *ValidatorSetRequest {
	return &ValidatorSetRequest{
		Contract:   contract,
		StartIndex: startIndex,
	}
}

func (r *ValidatorSetRequest) Validate() error {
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

// DelegationsRequest reads a page of the validators the Delegator stakes with, from StartValidatorID (0 for the start).
type DelegationsRequest struct {
	Contract         *types.Address
	Delegator        *types.Address
	StartValidatorID uint64
}

func NewDelegationsRequest(contract, delegator *types.Address, startValidatorID uint64) *DelegationsRequest {
	return &DelegationsRequest{
		Contract:         contract,
		Delegator:        delegator,
		StartValidatorID: startValidatorID,
	}
}

func (r *DelegationsRequest) Validate() error {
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

// DelegatorsRequest reads a page of the delegators of ValidatorID from StartDelegator, the zero address for the start.
type DelegatorsRequest struct {
	Contract       *types.Address
	ValidatorID    uint64
	StartDelegator *types.Address
}

func NewDelegatorsRequest(contract *types.Address, validatorID uint64, startDelegator *types.Address) *DelegatorsRequest {
	return &DelegatorsRequest{
		Contract:       contract,
		ValidatorID:    validatorID,
		StartDelegator: startDelegator,
	}
}

func (r *DelegatorsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.StartDelegator == nil {
		return fmt.Errorf("%w: startDelegator is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegateRequest is delegate(validatorId)'s input, staking Amount MON wei sent as msg.value with ValidatorID.
type DelegateRequest struct {
	Contract    *types.Address
	ValidatorID uint64
	Amount      *big.Int
}

func NewDelegateRequest(contract *types.Address, validatorID uint64, amount *big.Int) *DelegateRequest {
	return &DelegateRequest{
		Contract:    contract,
		ValidatorID: validatorID,
		Amount:      amount,
	}
}

func (r *DelegateRequest) Validate() error {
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

// UndelegateRequest is undelegate's input, moving Amount MON wei of stake with ValidatorID into the unused withdrawal slot WithdrawID.
type UndelegateRequest struct {
	Contract    *types.Address
	ValidatorID uint64
	Amount      *big.Int
	WithdrawID  uint8
}

func NewUndelegateRequest(contract *types.Address, validatorID uint64, amount *big.Int, withdrawID uint8) *UndelegateRequest {
	return &UndelegateRequest{
		Contract:    contract,
		ValidatorID: validatorID,
		Amount:      amount,
		WithdrawID:  withdrawID,
	}
}

func (r *UndelegateRequest) Validate() error {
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

// WithdrawRequest is withdraw's input, paying out the sender's withdrawal WithdrawID from ValidatorID once its epoch has passed.
type WithdrawRequest struct {
	Contract    *types.Address
	ValidatorID uint64
	WithdrawID  uint8
}

func NewWithdrawRequest(contract *types.Address, validatorID uint64, withdrawID uint8) *WithdrawRequest {
	return &WithdrawRequest{
		Contract:    contract,
		ValidatorID: validatorID,
		WithdrawID:  withdrawID,
	}
}

func (r *WithdrawRequest) Validate() error {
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

// Epoch is getEpoch's result: the current staking epoch and whether the validator set for the next one is already snapshotted.
type Epoch struct {
	Epoch              uint64
	InEpochDelayPeriod bool
}

func NewEpoch(epoch uint64, inEpochDelayPeriod bool) *Epoch {
	return &Epoch{
		Epoch:              epoch,
		InEpochDelayPeriod: inEpochDelayPeriod,
	}
}

// Validator is getValidator's result, with Commission and the reward accumulator scaled by 1e18 and 1e36.
type Validator struct {
	AuthAddress         *types.Address
	Flags               uint64
	Stake               *big.Int
	AccRewardPerToken   *big.Int
	Commission          *big.Int
	UnclaimedRewards    *big.Int
	ConsensusStake      *big.Int
	ConsensusCommission *big.Int
	SnapshotStake       *big.Int
	SnapshotCommission  *big.Int
	SecpPubkey          []byte
	BlsPubkey           []byte
}

func NewValidator(authAddress *types.Address, flags uint64, stake, accRewardPerToken, commission, unclaimedRewards, consensusStake, consensusCommission, snapshotStake, snapshotCommission *big.Int, secpPubkey, blsPubkey []byte) *Validator {
	return &Validator{
		AuthAddress:         authAddress,
		Flags:               flags,
		Stake:               stake,
		AccRewardPerToken:   accRewardPerToken,
		Commission:          commission,
		UnclaimedRewards:    unclaimedRewards,
		ConsensusStake:      consensusStake,
		ConsensusCommission: consensusCommission,
		SnapshotStake:       snapshotStake,
		SnapshotCommission:  snapshotCommission,
		SecpPubkey:          secpPubkey,
		BlsPubkey:           blsPubkey,
	}
}

// Delegator is getDelegator's result: the active Stake plus DeltaStake and NextDeltaStake that activate at DeltaEpoch and NextDeltaEpoch.
type Delegator struct {
	Stake             *big.Int
	AccRewardPerToken *big.Int
	UnclaimedRewards  *big.Int
	DeltaStake        *big.Int
	NextDeltaStake    *big.Int
	DeltaEpoch        uint64
	NextDeltaEpoch    uint64
}

func NewDelegator(stake, accRewardPerToken, unclaimedRewards, deltaStake, nextDeltaStake *big.Int, deltaEpoch, nextDeltaEpoch uint64) *Delegator {
	return &Delegator{
		Stake:             stake,
		AccRewardPerToken: accRewardPerToken,
		UnclaimedRewards:  unclaimedRewards,
		DeltaStake:        deltaStake,
		NextDeltaStake:    nextDeltaStake,
		DeltaEpoch:        deltaEpoch,
		NextDeltaEpoch:    nextDeltaEpoch,
	}
}

// Withdrawal is getWithdrawalRequest's result, withdrawable once the current epoch is past WithdrawEpoch.
type Withdrawal struct {
	Amount            *big.Int
	AccRewardPerToken *big.Int
	WithdrawEpoch     uint64
}

func NewWithdrawal(amount, accRewardPerToken *big.Int, withdrawEpoch uint64) *Withdrawal {
	return &Withdrawal{
		Amount:            amount,
		AccRewardPerToken: accRewardPerToken,
		WithdrawEpoch:     withdrawEpoch,
	}
}

// ValidatorSetPage is a page of validator IDs from a validator set, continued from NextIndex until IsDone.
type ValidatorSetPage struct {
	IsDone       bool
	NextIndex    uint32
	ValidatorIDs []uint64
}

func NewValidatorSetPage(isDone bool, nextIndex uint32, validatorIDs []uint64) *ValidatorSetPage {
	return &ValidatorSetPage{
		IsDone:       isDone,
		NextIndex:    nextIndex,
		ValidatorIDs: validatorIDs,
	}
}

// DelegationsPage is a page of the validator IDs a delegator stakes with, continued from NextValidatorID until IsDone.
type DelegationsPage struct {
	IsDone          bool
	NextValidatorID uint64
	ValidatorIDs    []uint64
}

func NewDelegationsPage(isDone bool, nextValidatorID uint64, validatorIDs []uint64) *DelegationsPage {
	return &DelegationsPage{
		IsDone:          isDone,
		NextValidatorID: nextValidatorID,
		ValidatorIDs:    validatorIDs,
	}
}

// DelegatorsPage is a page of a validator's delegators, continued from NextDelegator until IsDone.
type DelegatorsPage struct {
	IsDone        bool
	NextDelegator *types.Address
	Delegators    []*types.Address
}

func NewDelegatorsPage(isDone bool, nextDelegator *types.Address, delegators []*types.Address) *DelegatorsPage {
	return &DelegatorsPage{
		IsDone:        isDone,
		NextDelegator: nextDelegator,
		Delegators:    delegators,
	}
}
