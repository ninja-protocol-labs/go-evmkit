package stakemanager

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakeManagerRequest targets a StakeManager view that takes no arguments.
type StakeManagerRequest struct {
	Contract *types.Address
}

func NewStakeManagerRequest(contract *types.Address) *StakeManagerRequest {
	return &StakeManagerRequest{
		Contract: contract,
	}
}

func (r *StakeManagerRequest) Validate() error {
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

// ValidatorIDRequest targets a StakeManager view keyed by a validator ID.
type ValidatorIDRequest struct {
	Contract    *types.Address
	ValidatorID *big.Int
}

func NewValidatorIDRequest(contract *types.Address, validatorID *big.Int) *ValidatorIDRequest {
	return &ValidatorIDRequest{
		Contract:    contract,
		ValidatorID: validatorID,
	}
}

func (r *ValidatorIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.ValidatorID == nil {
		return fmt.Errorf("%w: validatorID is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.ValidatorID, 256) {
		return fmt.Errorf("%w: validatorID is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidatorOwnerRequest looks up the validator ID whose staking NFT Owner holds.
type ValidatorOwnerRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewValidatorOwnerRequest(contract, owner *types.Address) *ValidatorOwnerRequest {
	return &ValidatorOwnerRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *ValidatorOwnerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SignerRequest looks up the validator ID a Heimdall signer address signs for.
type SignerRequest struct {
	Contract *types.Address
	Signer   *types.Address
}

func NewSignerRequest(contract, signer *types.Address) *SignerRequest {
	return &SignerRequest{
		Contract: contract,
		Signer:   signer,
	}
}

func (r *SignerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Signer == nil {
		return fmt.Errorf("%w: signer is nil", bind.ErrInvalidRequest)
	}

	if r.Signer.IsZero() {
		return fmt.Errorf("%w: signer is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidatorStatus is a validator's lifecycle stage in the StakeManager.
type ValidatorStatus uint8

// Validator statuses in StakeManager order.
const (
	ValidatorInactive ValidatorStatus = iota
	ValidatorActive
	ValidatorLocked
	ValidatorUnstaked
)

// Validator is validators(validatorId)'s result, where ContractAddress is the ValidatorShare and CommissionRate is a percent.
type Validator struct {
	Amount                *big.Int
	Reward                *big.Int
	ActivationEpoch       *big.Int
	DeactivationEpoch     *big.Int
	JailTime              *big.Int
	Signer                *types.Address
	ContractAddress       *types.Address
	Status                ValidatorStatus
	CommissionRate        *big.Int
	LastCommissionUpdate  *big.Int
	DelegatorsReward      *big.Int
	DelegatedAmount       *big.Int
	InitialRewardPerStake *big.Int
}

func NewValidator(amount, reward, activationEpoch, deactivationEpoch, jailTime *big.Int, signer, contractAddress *types.Address, status ValidatorStatus, commissionRate, lastCommissionUpdate, delegatorsReward, delegatedAmount, initialRewardPerStake *big.Int) *Validator {
	return &Validator{
		Amount:                amount,
		Reward:                reward,
		ActivationEpoch:       activationEpoch,
		DeactivationEpoch:     deactivationEpoch,
		JailTime:              jailTime,
		Signer:                signer,
		ContractAddress:       contractAddress,
		Status:                status,
		CommissionRate:        commissionRate,
		LastCommissionUpdate:  lastCommissionUpdate,
		DelegatorsReward:      delegatorsReward,
		DelegatedAmount:       delegatedAmount,
		InitialRewardPerStake: initialRewardPerStake,
	}
}

// ValidatorState is validatorState()'s result, the validator set's total stake and staker count.
type ValidatorState struct {
	Amount      *big.Int
	StakerCount *big.Int
}

func NewValidatorState(amount, stakerCount *big.Int) *ValidatorState {
	return &ValidatorState{
		Amount:      amount,
		StakerCount: stakerCount,
	}
}
