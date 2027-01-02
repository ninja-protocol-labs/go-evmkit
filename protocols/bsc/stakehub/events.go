package stakehub

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the StakeHub delegation and validator-status logs and the StakeCredit reward log.
var (
	delegatedEvent = abi.NewEvent("Delegated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	undelegatedEvent = abi.NewEvent("Undelegated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	redelegatedEvent = abi.NewEvent("Redelegated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	claimedEvent = abi.NewEvent("Claimed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	rewardDistributedEvent = abi.NewEvent("RewardDistributed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	validatorSlashedEvent = abi.NewEvent("ValidatorSlashed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint8},
	}, false)
	validatorJailedEvent = abi.NewEvent("ValidatorJailed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
	validatorUnjailedEvent = abi.NewEvent("ValidatorUnjailed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
	rewardReceivedEvent = abi.NewEvent("RewardReceived", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// DelegatedEvent is a decoded Delegated log: Delegator put BNBAmount into Operator for Shares.
type DelegatedEvent struct {
	Contract  *types.Address
	Operator  *types.Address
	Delegator *types.Address
	Shares    *big.Int
	BNBAmount *big.Int
}

func NewDelegatedEvent(contract *types.Address, operator *types.Address, delegator *types.Address, shares *big.Int, bnbAmount *big.Int) *DelegatedEvent {
	return &DelegatedEvent{
		Contract:  contract,
		Operator:  operator,
		Delegator: delegator,
		Shares:    shares,
		BNBAmount: bnbAmount,
	}
}

// UndelegatedEvent is a decoded Undelegated log: Delegator burned Shares of Operator and queued BNBAmount.
type UndelegatedEvent struct {
	Contract  *types.Address
	Operator  *types.Address
	Delegator *types.Address
	Shares    *big.Int
	BNBAmount *big.Int
}

func NewUndelegatedEvent(contract *types.Address, operator *types.Address, delegator *types.Address, shares *big.Int, bnbAmount *big.Int) *UndelegatedEvent {
	return &UndelegatedEvent{
		Contract:  contract,
		Operator:  operator,
		Delegator: delegator,
		Shares:    shares,
		BNBAmount: bnbAmount,
	}
}

// RedelegatedEvent is a decoded Redelegated log: OldShares of Source became NewShares of Destination worth BNBAmount after the fee.
type RedelegatedEvent struct {
	Contract    *types.Address
	Source      *types.Address
	Destination *types.Address
	Delegator   *types.Address
	OldShares   *big.Int
	NewShares   *big.Int
	BNBAmount   *big.Int
}

func NewRedelegatedEvent(contract *types.Address, source *types.Address, destination *types.Address, delegator *types.Address, oldShares *big.Int, newShares *big.Int, bnbAmount *big.Int) *RedelegatedEvent {
	return &RedelegatedEvent{
		Contract:    contract,
		Source:      source,
		Destination: destination,
		Delegator:   delegator,
		OldShares:   oldShares,
		NewShares:   newShares,
		BNBAmount:   bnbAmount,
	}
}

// ClaimedEvent is a decoded Claimed log: Delegator received BNBAmount of unlocked unbond requests at Operator.
type ClaimedEvent struct {
	Contract  *types.Address
	Operator  *types.Address
	Delegator *types.Address
	BNBAmount *big.Int
}

func NewClaimedEvent(contract *types.Address, operator *types.Address, delegator *types.Address, bnbAmount *big.Int) *ClaimedEvent {
	return &ClaimedEvent{
		Contract:  contract,
		Operator:  operator,
		Delegator: delegator,
		BNBAmount: bnbAmount,
	}
}

// RewardDistributedEvent is a decoded RewardDistributed log: Operator's StakeCredit got Reward BNB, commission included.
type RewardDistributedEvent struct {
	Contract *types.Address
	Operator *types.Address
	Reward   *big.Int
}

func NewRewardDistributedEvent(contract *types.Address, operator *types.Address, reward *big.Int) *RewardDistributedEvent {
	return &RewardDistributedEvent{
		Contract: contract,
		Operator: operator,
		Reward:   reward,
	}
}

// ValidatorSlashedEvent is a decoded ValidatorSlashed log, where SlashType is 0 double sign, 1 downtime or 2 malicious vote.
type ValidatorSlashedEvent struct {
	Contract    *types.Address
	Operator    *types.Address
	JailUntil   *big.Int
	SlashAmount *big.Int
	SlashType   uint8
}

func NewValidatorSlashedEvent(contract *types.Address, operator *types.Address, jailUntil *big.Int, slashAmount *big.Int, slashType uint8) *ValidatorSlashedEvent {
	return &ValidatorSlashedEvent{
		Contract:    contract,
		Operator:    operator,
		JailUntil:   jailUntil,
		SlashAmount: slashAmount,
		SlashType:   slashType,
	}
}

// ValidatorJailedEvent is a decoded ValidatorJailed log.
type ValidatorJailedEvent struct {
	Contract *types.Address
	Operator *types.Address
}

func NewValidatorJailedEvent(contract *types.Address, operator *types.Address) *ValidatorJailedEvent {
	return &ValidatorJailedEvent{
		Contract: contract,
		Operator: operator,
	}
}

// ValidatorUnjailedEvent is a decoded ValidatorUnjailed log.
type ValidatorUnjailedEvent struct {
	Contract *types.Address
	Operator *types.Address
}

func NewValidatorUnjailedEvent(contract *types.Address, operator *types.Address) *ValidatorUnjailedEvent {
	return &ValidatorUnjailedEvent{
		Contract: contract,
		Operator: operator,
	}
}

// RewardReceivedEvent is a decoded StakeCredit RewardReceived log: RewardToAll went to the pool and Commission was minted to the validator as shares.
type RewardReceivedEvent struct {
	Contract    *types.Address
	RewardToAll *big.Int
	Commission  *big.Int
}

func NewRewardReceivedEvent(contract *types.Address, rewardToAll *big.Int, commission *big.Int) *RewardReceivedEvent {
	return &RewardReceivedEvent{
		Contract:    contract,
		RewardToAll: rewardToAll,
		Commission:  commission,
	}
}

// ExtractDelegated pulls every Delegated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDelegated(logs []core.Log) ([]DelegatedEvent, error) {
	var events []DelegatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !delegatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != delegatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := delegatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractDelegated: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractDelegated: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractDelegated: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		shares, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractDelegated: logs[%d]: unexpected decoded type for shares: %T", i, vals[2])
		}
		bnbAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractDelegated: logs[%d]: unexpected decoded type for bnbAmount: %T", i, vals[3])
		}
		events = append(events, *NewDelegatedEvent(log.Address, operator, delegator, shares, bnbAmount))
	}
	return events, nil
}

// ExtractUndelegated pulls every Undelegated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractUndelegated(logs []core.Log) ([]UndelegatedEvent, error) {
	var events []UndelegatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !undelegatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != undelegatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := undelegatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractUndelegated: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractUndelegated: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractUndelegated: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		shares, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractUndelegated: logs[%d]: unexpected decoded type for shares: %T", i, vals[2])
		}
		bnbAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractUndelegated: logs[%d]: unexpected decoded type for bnbAmount: %T", i, vals[3])
		}
		events = append(events, *NewUndelegatedEvent(log.Address, operator, delegator, shares, bnbAmount))
	}
	return events, nil
}

// ExtractRedelegated pulls every Redelegated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRedelegated(logs []core.Log) ([]RedelegatedEvent, error) {
	var events []RedelegatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !redelegatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != redelegatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := redelegatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: %w", i, err)
		}
		source, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: unexpected decoded type for source: %T", i, vals[0])
		}
		destination, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: unexpected decoded type for destination: %T", i, vals[1])
		}
		delegator, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: unexpected decoded type for delegator: %T", i, vals[2])
		}
		oldShares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: unexpected decoded type for oldShares: %T", i, vals[3])
		}
		newShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: unexpected decoded type for newShares: %T", i, vals[4])
		}
		bnbAmount, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRedelegated: logs[%d]: unexpected decoded type for bnbAmount: %T", i, vals[5])
		}
		events = append(events, *NewRedelegatedEvent(log.Address, source, destination, delegator, oldShares, newShares, bnbAmount))
	}
	return events, nil
}

// ExtractClaimed pulls every Claimed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractClaimed(logs []core.Log) ([]ClaimedEvent, error) {
	var events []ClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !claimedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != claimedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := claimedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractClaimed: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractClaimed: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractClaimed: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		bnbAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractClaimed: logs[%d]: unexpected decoded type for bnbAmount: %T", i, vals[2])
		}
		events = append(events, *NewClaimedEvent(log.Address, operator, delegator, bnbAmount))
	}
	return events, nil
}

// ExtractRewardDistributed pulls every RewardDistributed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardDistributed(logs []core.Log) ([]RewardDistributedEvent, error) {
	var events []RewardDistributedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardDistributedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardDistributedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardDistributedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractRewardDistributed: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRewardDistributed: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		reward, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRewardDistributed: logs[%d]: unexpected decoded type for reward: %T", i, vals[1])
		}
		events = append(events, *NewRewardDistributedEvent(log.Address, operator, reward))
	}
	return events, nil
}

// ExtractValidatorSlashed pulls every ValidatorSlashed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractValidatorSlashed(logs []core.Log) ([]ValidatorSlashedEvent, error) {
	var events []ValidatorSlashedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !validatorSlashedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != validatorSlashedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := validatorSlashedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractValidatorSlashed: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractValidatorSlashed: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		jailUntil, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractValidatorSlashed: logs[%d]: unexpected decoded type for jailUntil: %T", i, vals[1])
		}
		slashAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractValidatorSlashed: logs[%d]: unexpected decoded type for slashAmount: %T", i, vals[2])
		}
		slashType, ok := vals[3].(uint8)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractValidatorSlashed: logs[%d]: unexpected decoded type for slashType: %T", i, vals[3])
		}
		events = append(events, *NewValidatorSlashedEvent(log.Address, operator, jailUntil, slashAmount, slashType))
	}
	return events, nil
}

// ExtractValidatorJailed pulls every ValidatorJailed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractValidatorJailed(logs []core.Log) ([]ValidatorJailedEvent, error) {
	var events []ValidatorJailedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !validatorJailedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != validatorJailedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := validatorJailedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractValidatorJailed: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractValidatorJailed: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		events = append(events, *NewValidatorJailedEvent(log.Address, operator))
	}
	return events, nil
}

// ExtractValidatorUnjailed pulls every ValidatorUnjailed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractValidatorUnjailed(logs []core.Log) ([]ValidatorUnjailedEvent, error) {
	var events []ValidatorUnjailedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !validatorUnjailedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != validatorUnjailedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := validatorUnjailedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractValidatorUnjailed: logs[%d]: %w", i, err)
		}
		operator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractValidatorUnjailed: logs[%d]: unexpected decoded type for operator: %T", i, vals[0])
		}
		events = append(events, *NewValidatorUnjailedEvent(log.Address, operator))
	}
	return events, nil
}

// ExtractRewardReceived pulls every RewardReceived log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardReceived(logs []core.Log) ([]RewardReceivedEvent, error) {
	var events []RewardReceivedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardReceivedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardReceivedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardReceivedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakehub: extractRewardReceived: logs[%d]: %w", i, err)
		}
		rewardToAll, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRewardReceived: logs[%d]: unexpected decoded type for rewardToAll: %T", i, vals[0])
		}
		commission, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: extractRewardReceived: logs[%d]: unexpected decoded type for commission: %T", i, vals[1])
		}
		events = append(events, *NewRewardReceivedEvent(log.Address, rewardToAll, commission))
	}
	return events, nil
}
