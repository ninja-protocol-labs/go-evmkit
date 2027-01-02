package staking

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the Monad staking precompile logs.
var (
	delegateEvent = abi.NewEvent("Delegate", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint64},
	}, false)
	undelegateEvent = abi.NewEvent("Undelegate", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint8},
		{Type: abi.Uint256},
		{Type: abi.Uint64},
	}, false)
	withdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint8},
		{Type: abi.Uint256},
		{Type: abi.Uint64},
	}, false)
	claimRewardsEvent = abi.NewEvent("ClaimRewards", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint64},
	}, false)
	validatorRewardedEvent = abi.NewEvent("ValidatorRewarded", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint64},
	}, false)
	validatorCreatedEvent = abi.NewEvent("ValidatorCreated", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	validatorStatusChangedEvent = abi.NewEvent("ValidatorStatusChanged", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Uint64},
	}, false)
	commissionChangedEvent = abi.NewEvent("CommissionChanged", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	epochChangedEvent = abi.NewEvent("EpochChanged", []abi.EventParam{
		{Type: abi.Uint64},
		{Type: abi.Uint64},
	}, false)
)

// DelegateEvent is a decoded Delegate log: Delegator staked Amount MON with ValidatorID, active from ActivationEpoch.
type DelegateEvent struct {
	Contract        *types.Address
	ValidatorID     uint64
	Delegator       *types.Address
	Amount          *big.Int
	ActivationEpoch uint64
}

func NewDelegateEvent(contract *types.Address, validatorID uint64, delegator *types.Address, amount *big.Int, activationEpoch uint64) *DelegateEvent {
	return &DelegateEvent{
		Contract:        contract,
		ValidatorID:     validatorID,
		Delegator:       delegator,
		Amount:          amount,
		ActivationEpoch: activationEpoch,
	}
}

// UndelegateEvent is a decoded Undelegate log: Delegator unstaked Amount MON from ValidatorID into withdrawal WithdrawID, leaving the stake at ActivationEpoch.
type UndelegateEvent struct {
	Contract        *types.Address
	ValidatorID     uint64
	Delegator       *types.Address
	WithdrawID      uint8
	Amount          *big.Int
	ActivationEpoch uint64
}

func NewUndelegateEvent(contract *types.Address, validatorID uint64, delegator *types.Address, withdrawID uint8, amount *big.Int, activationEpoch uint64) *UndelegateEvent {
	return &UndelegateEvent{
		Contract:        contract,
		ValidatorID:     validatorID,
		Delegator:       delegator,
		WithdrawID:      withdrawID,
		Amount:          amount,
		ActivationEpoch: activationEpoch,
	}
}

// WithdrawEvent is a decoded Withdraw log: Delegator received Amount MON from withdrawal WithdrawID of ValidatorID in Epoch.
type WithdrawEvent struct {
	Contract    *types.Address
	ValidatorID uint64
	Delegator   *types.Address
	WithdrawID  uint8
	Amount      *big.Int
	Epoch       uint64
}

func NewWithdrawEvent(contract *types.Address, validatorID uint64, delegator *types.Address, withdrawID uint8, amount *big.Int, epoch uint64) *WithdrawEvent {
	return &WithdrawEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		Delegator:   delegator,
		WithdrawID:  withdrawID,
		Amount:      amount,
		Epoch:       epoch,
	}
}

// ClaimRewardsEvent is a decoded ClaimRewards log: Delegator received Amount MON of rewards from ValidatorID in Epoch, or restaked them when compounding.
type ClaimRewardsEvent struct {
	Contract    *types.Address
	ValidatorID uint64
	Delegator   *types.Address
	Amount      *big.Int
	Epoch       uint64
}

func NewClaimRewardsEvent(contract *types.Address, validatorID uint64, delegator *types.Address, amount *big.Int, epoch uint64) *ClaimRewardsEvent {
	return &ClaimRewardsEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		Delegator:   delegator,
		Amount:      amount,
		Epoch:       epoch,
	}
}

// ValidatorRewardedEvent is a decoded ValidatorRewarded log: ValidatorID was credited Amount MON from From in Epoch.
type ValidatorRewardedEvent struct {
	Contract    *types.Address
	ValidatorID uint64
	From        *types.Address
	Amount      *big.Int
	Epoch       uint64
}

func NewValidatorRewardedEvent(contract *types.Address, validatorID uint64, from *types.Address, amount *big.Int, epoch uint64) *ValidatorRewardedEvent {
	return &ValidatorRewardedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		From:        from,
		Amount:      amount,
		Epoch:       epoch,
	}
}

// ValidatorCreatedEvent is a decoded ValidatorCreated log: ValidatorID was added with AuthAddress and Commission scaled by 1e18.
type ValidatorCreatedEvent struct {
	Contract    *types.Address
	ValidatorID uint64
	AuthAddress *types.Address
	Commission  *big.Int
}

func NewValidatorCreatedEvent(contract *types.Address, validatorID uint64, authAddress *types.Address, commission *big.Int) *ValidatorCreatedEvent {
	return &ValidatorCreatedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		AuthAddress: authAddress,
		Commission:  commission,
	}
}

// ValidatorStatusChangedEvent is a decoded ValidatorStatusChanged log: the status Flags of ValidatorID changed.
type ValidatorStatusChangedEvent struct {
	Contract    *types.Address
	ValidatorID uint64
	Flags       uint64
}

func NewValidatorStatusChangedEvent(contract *types.Address, validatorID uint64, flags uint64) *ValidatorStatusChangedEvent {
	return &ValidatorStatusChangedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		Flags:       flags,
	}
}

// CommissionChangedEvent is a decoded CommissionChanged log: the commission of ValidatorID changed from OldCommission to NewCommission, scaled by 1e18.
type CommissionChangedEvent struct {
	Contract      *types.Address
	ValidatorID   uint64
	OldCommission *big.Int
	NewCommission *big.Int
}

func NewCommissionChangedEvent(contract *types.Address, validatorID uint64, oldCommission *big.Int, newCommission *big.Int) *CommissionChangedEvent {
	return &CommissionChangedEvent{
		Contract:      contract,
		ValidatorID:   validatorID,
		OldCommission: oldCommission,
		NewCommission: newCommission,
	}
}

// EpochChangedEvent is a decoded EpochChanged log: the staking epoch moved from OldEpoch to NewEpoch.
type EpochChangedEvent struct {
	Contract *types.Address
	OldEpoch uint64
	NewEpoch uint64
}

func NewEpochChangedEvent(contract *types.Address, oldEpoch uint64, newEpoch uint64) *EpochChangedEvent {
	return &EpochChangedEvent{
		Contract: contract,
		OldEpoch: oldEpoch,
		NewEpoch: newEpoch,
	}
}

// ExtractDelegate pulls every Delegate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDelegate(logs []core.Log) ([]DelegateEvent, error) {
	var events []DelegateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !delegateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != delegateEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := delegateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractDelegate: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractDelegate: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: extractDelegate: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractDelegate: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		activationEpoch, ok := vals[3].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractDelegate: logs[%d]: unexpected decoded type for activationEpoch: %T", i, vals[3])
		}
		events = append(events, *NewDelegateEvent(log.Address, validatorID, delegator, amount, activationEpoch))
	}
	return events, nil
}

// ExtractUndelegate pulls every Undelegate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractUndelegate(logs []core.Log) ([]UndelegateEvent, error) {
	var events []UndelegateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !undelegateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != undelegateEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := undelegateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractUndelegate: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractUndelegate: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: extractUndelegate: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		withdrawID, ok := vals[2].(uint8)
		if !ok {
			return nil, fmt.Errorf("staking: extractUndelegate: logs[%d]: unexpected decoded type for withdrawID: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractUndelegate: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		activationEpoch, ok := vals[4].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractUndelegate: logs[%d]: unexpected decoded type for activationEpoch: %T", i, vals[4])
		}
		events = append(events, *NewUndelegateEvent(log.Address, validatorID, delegator, withdrawID, amount, activationEpoch))
	}
	return events, nil
}

// ExtractWithdraw pulls every Withdraw log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdraw(logs []core.Log) ([]WithdrawEvent, error) {
	var events []WithdrawEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractWithdraw: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractWithdraw: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: extractWithdraw: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		withdrawID, ok := vals[2].(uint8)
		if !ok {
			return nil, fmt.Errorf("staking: extractWithdraw: logs[%d]: unexpected decoded type for withdrawID: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractWithdraw: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		epoch, ok := vals[4].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractWithdraw: logs[%d]: unexpected decoded type for epoch: %T", i, vals[4])
		}
		events = append(events, *NewWithdrawEvent(log.Address, validatorID, delegator, withdrawID, amount, epoch))
	}
	return events, nil
}

// ExtractClaimRewards pulls every ClaimRewards log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractClaimRewards(logs []core.Log) ([]ClaimRewardsEvent, error) {
	var events []ClaimRewardsEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !claimRewardsEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != claimRewardsEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := claimRewardsEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractClaimRewards: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractClaimRewards: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: extractClaimRewards: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractClaimRewards: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		epoch, ok := vals[3].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractClaimRewards: logs[%d]: unexpected decoded type for epoch: %T", i, vals[3])
		}
		events = append(events, *NewClaimRewardsEvent(log.Address, validatorID, delegator, amount, epoch))
	}
	return events, nil
}

// ExtractValidatorRewarded pulls every ValidatorRewarded log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractValidatorRewarded(logs []core.Log) ([]ValidatorRewardedEvent, error) {
	var events []ValidatorRewardedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !validatorRewardedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != validatorRewardedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := validatorRewardedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractValidatorRewarded: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorRewarded: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		from, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorRewarded: logs[%d]: unexpected decoded type for from: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorRewarded: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		epoch, ok := vals[3].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorRewarded: logs[%d]: unexpected decoded type for epoch: %T", i, vals[3])
		}
		events = append(events, *NewValidatorRewardedEvent(log.Address, validatorID, from, amount, epoch))
	}
	return events, nil
}

// ExtractValidatorCreated pulls every ValidatorCreated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractValidatorCreated(logs []core.Log) ([]ValidatorCreatedEvent, error) {
	var events []ValidatorCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !validatorCreatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != validatorCreatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := validatorCreatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractValidatorCreated: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorCreated: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		authAddress, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorCreated: logs[%d]: unexpected decoded type for authAddress: %T", i, vals[1])
		}
		commission, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorCreated: logs[%d]: unexpected decoded type for commission: %T", i, vals[2])
		}
		events = append(events, *NewValidatorCreatedEvent(log.Address, validatorID, authAddress, commission))
	}
	return events, nil
}

// ExtractValidatorStatusChanged pulls every ValidatorStatusChanged log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractValidatorStatusChanged(logs []core.Log) ([]ValidatorStatusChangedEvent, error) {
	var events []ValidatorStatusChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !validatorStatusChangedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != validatorStatusChangedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := validatorStatusChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractValidatorStatusChanged: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorStatusChanged: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		flags, ok := vals[1].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractValidatorStatusChanged: logs[%d]: unexpected decoded type for flags: %T", i, vals[1])
		}
		events = append(events, *NewValidatorStatusChangedEvent(log.Address, validatorID, flags))
	}
	return events, nil
}

// ExtractCommissionChanged pulls every CommissionChanged log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractCommissionChanged(logs []core.Log) ([]CommissionChangedEvent, error) {
	var events []CommissionChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !commissionChangedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != commissionChangedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := commissionChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractCommissionChanged: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractCommissionChanged: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		oldCommission, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractCommissionChanged: logs[%d]: unexpected decoded type for oldCommission: %T", i, vals[1])
		}
		newCommission, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("staking: extractCommissionChanged: logs[%d]: unexpected decoded type for newCommission: %T", i, vals[2])
		}
		events = append(events, *NewCommissionChangedEvent(log.Address, validatorID, oldCommission, newCommission))
	}
	return events, nil
}

// ExtractEpochChanged pulls every EpochChanged log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractEpochChanged(logs []core.Log) ([]EpochChangedEvent, error) {
	var events []EpochChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !epochChangedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != epochChangedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := epochChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("staking: extractEpochChanged: logs[%d]: %w", i, err)
		}
		oldEpoch, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractEpochChanged: logs[%d]: unexpected decoded type for oldEpoch: %T", i, vals[0])
		}
		newEpoch, ok := vals[1].(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: extractEpochChanged: logs[%d]: unexpected decoded type for newEpoch: %T", i, vals[1])
		}
		events = append(events, *NewEpochChangedEvent(log.Address, oldEpoch, newEpoch))
	}
	return events, nil
}
