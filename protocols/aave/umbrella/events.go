package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures the stake token, rewards controller and batch helper emit on user calls.
var (
	stakerCooldownUpdatedEvent = abi.NewEvent("StakerCooldownUpdated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	cooldownOperatorSetEvent = abi.NewEvent("CooldownOperatorSet", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	slashedEvent = abi.NewEvent("Slashed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	rewardClaimedEvent = abi.NewEvent("RewardClaimed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	claimerSetEvent = abi.NewEvent("ClaimerSet", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	userDataUpdatedEvent = abi.NewEvent("UserDataUpdated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	rewardIndexUpdatedEvent = abi.NewEvent("RewardIndexUpdated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	assetPathInitializedEvent = abi.NewEvent("AssetPathInitialized", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
)

// StakerCooldownUpdatedEvent is a decoded StakerCooldownUpdated log: User's cooldown now covers Amount shares, redeemable from EndOfCooldown for UnstakeWindow seconds.
type StakerCooldownUpdatedEvent struct {
	Contract      *types.Address
	User          *types.Address
	Amount        *big.Int
	EndOfCooldown *big.Int
	UnstakeWindow *big.Int
}

func NewStakerCooldownUpdatedEvent(contract, user *types.Address, amount, endOfCooldown, unstakeWindow *big.Int) *StakerCooldownUpdatedEvent {
	return &StakerCooldownUpdatedEvent{
		Contract:      contract,
		User:          user,
		Amount:        amount,
		EndOfCooldown: endOfCooldown,
		UnstakeWindow: unstakeWindow,
	}
}

// CooldownOperatorSetEvent is a decoded CooldownOperatorSet log: User let Operator start its cooldowns, or revoked that.
type CooldownOperatorSetEvent struct {
	Contract *types.Address
	User     *types.Address
	Operator *types.Address
	Flag     bool
}

func NewCooldownOperatorSetEvent(contract, user, operator *types.Address, flag bool) *CooldownOperatorSetEvent {
	return &CooldownOperatorSetEvent{
		Contract: contract,
		User:     user,
		Operator: operator,
		Flag:     flag,
	}
}

// SlashedEvent is a decoded Slashed log: Amount of the stake token's assets went to Destination.
type SlashedEvent struct {
	Contract    *types.Address
	Destination *types.Address
	Amount      *big.Int
}

func NewSlashedEvent(contract, destination *types.Address, amount *big.Int) *SlashedEvent {
	return &SlashedEvent{
		Contract:    contract,
		Destination: destination,
		Amount:      amount,
	}
}

// RewardClaimedEvent is a decoded RewardClaimed log: Amount of Reward accrued by User on Asset was paid to Receiver.
type RewardClaimedEvent struct {
	Contract *types.Address
	Asset    *types.Address
	Reward   *types.Address
	User     *types.Address
	Receiver *types.Address
	Amount   *big.Int
}

func NewRewardClaimedEvent(contract, asset, reward, user, receiver *types.Address, amount *big.Int) *RewardClaimedEvent {
	return &RewardClaimedEvent{
		Contract: contract,
		Asset:    asset,
		Reward:   reward,
		User:     user,
		Receiver: receiver,
		Amount:   amount,
	}
}

// ClaimerSetEvent is a decoded ClaimerSet log: User let Claimer claim its rewards, or revoked that, in a call from Caller.
type ClaimerSetEvent struct {
	Contract *types.Address
	User     *types.Address
	Claimer  *types.Address
	Caller   *types.Address
	Flag     bool
}

func NewClaimerSetEvent(contract, user, claimer, caller *types.Address, flag bool) *ClaimerSetEvent {
	return &ClaimerSetEvent{
		Contract: contract,
		User:     user,
		Claimer:  claimer,
		Caller:   caller,
		Flag:     flag,
	}
}

// UserDataUpdatedEvent is a decoded UserDataUpdated log: User's index of Reward on Asset moved to NewIndex, accruing AccruedFromLastUpdate.
type UserDataUpdatedEvent struct {
	Contract              *types.Address
	Asset                 *types.Address
	Reward                *types.Address
	User                  *types.Address
	NewIndex              *big.Int
	AccruedFromLastUpdate *big.Int
}

func NewUserDataUpdatedEvent(contract, asset, reward, user *types.Address, newIndex, accruedFromLastUpdate *big.Int) *UserDataUpdatedEvent {
	return &UserDataUpdatedEvent{
		Contract:              contract,
		Asset:                 asset,
		Reward:                reward,
		User:                  user,
		NewIndex:              newIndex,
		AccruedFromLastUpdate: accruedFromLastUpdate,
	}
}

// RewardIndexUpdatedEvent is a decoded RewardIndexUpdated log: the index of Reward on Asset moved to NewIndex.
type RewardIndexUpdatedEvent struct {
	Contract *types.Address
	Asset    *types.Address
	Reward   *types.Address
	NewIndex *big.Int
}

func NewRewardIndexUpdatedEvent(contract, asset, reward *types.Address, newIndex *big.Int) *RewardIndexUpdatedEvent {
	return &RewardIndexUpdatedEvent{
		Contract: contract,
		Asset:    asset,
		Reward:   reward,
		NewIndex: newIndex,
	}
}

// AssetPathInitializedEvent is a decoded AssetPathInitialized log: the batch helper cached the routes of StakeToken.
type AssetPathInitializedEvent struct {
	Contract   *types.Address
	StakeToken *types.Address
}

func NewAssetPathInitializedEvent(contract, stakeToken *types.Address) *AssetPathInitializedEvent {
	return &AssetPathInitializedEvent{
		Contract:   contract,
		StakeToken: stakeToken,
	}
}

// ExtractStakerCooldownUpdated pulls every StakerCooldownUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractStakerCooldownUpdated(logs []core.Log) ([]StakerCooldownUpdatedEvent, error) {
	var events []StakerCooldownUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !stakerCooldownUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != stakerCooldownUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := stakerCooldownUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractStakerCooldownUpdated: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractStakerCooldownUpdated: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractStakerCooldownUpdated: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		endOfCooldown, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractStakerCooldownUpdated: logs[%d]: unexpected decoded type for endOfCooldown: %T", i, vals[2])
		}
		unstakeWindow, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractStakerCooldownUpdated: logs[%d]: unexpected decoded type for unstakeWindow: %T", i, vals[3])
		}
		events = append(events, *NewStakerCooldownUpdatedEvent(log.Address, user, amount, endOfCooldown, unstakeWindow))
	}
	return events, nil
}

// ExtractCooldownOperatorSet pulls every CooldownOperatorSet log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractCooldownOperatorSet(logs []core.Log) ([]CooldownOperatorSetEvent, error) {
	var events []CooldownOperatorSetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !cooldownOperatorSetEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != cooldownOperatorSetEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := cooldownOperatorSetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractCooldownOperatorSet: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractCooldownOperatorSet: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		operator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractCooldownOperatorSet: logs[%d]: unexpected decoded type for operator: %T", i, vals[1])
		}
		flag, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractCooldownOperatorSet: logs[%d]: unexpected decoded type for flag: %T", i, vals[2])
		}
		events = append(events, *NewCooldownOperatorSetEvent(log.Address, user, operator, flag))
	}
	return events, nil
}

// ExtractSlashed pulls every Slashed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSlashed(logs []core.Log) ([]SlashedEvent, error) {
	var events []SlashedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !slashedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != slashedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := slashedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractSlashed: logs[%d]: %w", i, err)
		}
		destination, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractSlashed: logs[%d]: unexpected decoded type for destination: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractSlashed: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		events = append(events, *NewSlashedEvent(log.Address, destination, amount))
	}
	return events, nil
}

// ExtractRewardClaimed pulls every RewardClaimed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardClaimed(logs []core.Log) ([]RewardClaimedEvent, error) {
	var events []RewardClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardClaimedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardClaimedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardClaimedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractRewardClaimed: logs[%d]: %w", i, err)
		}
		asset, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardClaimed: logs[%d]: unexpected decoded type for asset: %T", i, vals[0])
		}
		reward, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardClaimed: logs[%d]: unexpected decoded type for reward: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardClaimed: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		receiver, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardClaimed: logs[%d]: unexpected decoded type for receiver: %T", i, vals[3])
		}
		amount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardClaimed: logs[%d]: unexpected decoded type for amount: %T", i, vals[4])
		}
		events = append(events, *NewRewardClaimedEvent(log.Address, asset, reward, user, receiver, amount))
	}
	return events, nil
}

// ExtractClaimerSet pulls every ClaimerSet log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractClaimerSet(logs []core.Log) ([]ClaimerSetEvent, error) {
	var events []ClaimerSetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !claimerSetEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != claimerSetEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := claimerSetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractClaimerSet: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractClaimerSet: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		claimer, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractClaimerSet: logs[%d]: unexpected decoded type for claimer: %T", i, vals[1])
		}
		caller, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractClaimerSet: logs[%d]: unexpected decoded type for caller: %T", i, vals[2])
		}
		flag, ok := vals[3].(bool)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractClaimerSet: logs[%d]: unexpected decoded type for flag: %T", i, vals[3])
		}
		events = append(events, *NewClaimerSetEvent(log.Address, user, claimer, caller, flag))
	}
	return events, nil
}

// ExtractUserDataUpdated pulls every UserDataUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractUserDataUpdated(logs []core.Log) ([]UserDataUpdatedEvent, error) {
	var events []UserDataUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !userDataUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != userDataUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := userDataUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractUserDataUpdated: logs[%d]: %w", i, err)
		}
		asset, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractUserDataUpdated: logs[%d]: unexpected decoded type for asset: %T", i, vals[0])
		}
		reward, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractUserDataUpdated: logs[%d]: unexpected decoded type for reward: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractUserDataUpdated: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		newIndex, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractUserDataUpdated: logs[%d]: unexpected decoded type for newIndex: %T", i, vals[3])
		}
		accruedFromLastUpdate, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractUserDataUpdated: logs[%d]: unexpected decoded type for accruedFromLastUpdate: %T", i, vals[4])
		}
		events = append(events, *NewUserDataUpdatedEvent(log.Address, asset, reward, user, newIndex, accruedFromLastUpdate))
	}
	return events, nil
}

// ExtractRewardIndexUpdated pulls every RewardIndexUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardIndexUpdated(logs []core.Log) ([]RewardIndexUpdatedEvent, error) {
	var events []RewardIndexUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardIndexUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardIndexUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardIndexUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractRewardIndexUpdated: logs[%d]: %w", i, err)
		}
		asset, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardIndexUpdated: logs[%d]: unexpected decoded type for asset: %T", i, vals[0])
		}
		reward, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardIndexUpdated: logs[%d]: unexpected decoded type for reward: %T", i, vals[1])
		}
		newIndex, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractRewardIndexUpdated: logs[%d]: unexpected decoded type for newIndex: %T", i, vals[2])
		}
		events = append(events, *NewRewardIndexUpdatedEvent(log.Address, asset, reward, newIndex))
	}
	return events, nil
}

// ExtractAssetPathInitialized pulls every AssetPathInitialized log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAssetPathInitialized(logs []core.Log) ([]AssetPathInitializedEvent, error) {
	var events []AssetPathInitializedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !assetPathInitializedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != assetPathInitializedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := assetPathInitializedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("umbrella: extractAssetPathInitialized: logs[%d]: %w", i, err)
		}
		stakeToken, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: extractAssetPathInitialized: logs[%d]: unexpected decoded type for stakeToken: %T", i, vals[0])
		}
		events = append(events, *NewAssetPathInitializedEvent(log.Address, stakeToken))
	}
	return events, nil
}
