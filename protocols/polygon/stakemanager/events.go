package stakemanager

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the delegator logs, emitted by the StakingInfo logger or the EventsHub and never by the ValidatorShare itself.
var (
	shareMintedEvent = abi.NewEvent("ShareMinted", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	shareBurnedEvent = abi.NewEvent("ShareBurned", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	delegatorClaimedRewardsEvent = abi.NewEvent("DelegatorClaimedRewards", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
	delegatorRestakedEvent = abi.NewEvent("DelegatorRestaked", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
	delegatorUnstakedEvent = abi.NewEvent("DelegatorUnstaked", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	stakeUpdateEvent = abi.NewEvent("StakeUpdate", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
	shareBurnedWithIDEvent = abi.NewEvent("ShareBurnedWithId", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	delegatorUnstakeWithIDEvent = abi.NewEvent("DelegatorUnstakeWithId", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	sharesTransferEvent = abi.NewEvent("SharesTransfer", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	updateCommissionRateEvent = abi.NewEvent("UpdateCommissionRate", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
)

// ShareMintedEvent is a decoded ShareMinted log from the StakingInfo: User bought Tokens shares of ValidatorID for Amount POL.
type ShareMintedEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	Amount      *big.Int
	Tokens      *big.Int
}

func NewShareMintedEvent(contract *types.Address, validatorID *big.Int, user *types.Address, amount *big.Int, tokens *big.Int) *ShareMintedEvent {
	return &ShareMintedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		Amount:      amount,
		Tokens:      tokens,
	}
}

// ShareBurnedEvent is a decoded ShareBurned log from the StakingInfo: User burned Tokens shares of ValidatorID worth Amount POL through the legacy pre-nonce sellVoucher.
type ShareBurnedEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	Amount      *big.Int
	Tokens      *big.Int
}

func NewShareBurnedEvent(contract *types.Address, validatorID *big.Int, user *types.Address, amount *big.Int, tokens *big.Int) *ShareBurnedEvent {
	return &ShareBurnedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		Amount:      amount,
		Tokens:      tokens,
	}
}

// DelegatorClaimedRewardsEvent is a decoded DelegatorClaimedRewards log from the StakingInfo: User was paid Rewards POL of ValidatorID.
type DelegatorClaimedRewardsEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	Rewards     *big.Int
}

func NewDelegatorClaimedRewardsEvent(contract *types.Address, validatorID *big.Int, user *types.Address, rewards *big.Int) *DelegatorClaimedRewardsEvent {
	return &DelegatorClaimedRewardsEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		Rewards:     rewards,
	}
}

// DelegatorRestakedEvent is a decoded DelegatorRestaked log from the StakingInfo: User restaked its reward at ValidatorID, bringing its stake to TotalStaked POL.
type DelegatorRestakedEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	TotalStaked *big.Int
}

func NewDelegatorRestakedEvent(contract *types.Address, validatorID *big.Int, user *types.Address, totalStaked *big.Int) *DelegatorRestakedEvent {
	return &DelegatorRestakedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		TotalStaked: totalStaked,
	}
}

// DelegatorUnstakedEvent is a decoded DelegatorUnstaked log from the StakingInfo: User claimed Amount POL of its legacy pre-nonce unbond at ValidatorID.
type DelegatorUnstakedEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	Amount      *big.Int
}

func NewDelegatorUnstakedEvent(contract *types.Address, validatorID *big.Int, user *types.Address, amount *big.Int) *DelegatorUnstakedEvent {
	return &DelegatorUnstakedEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		Amount:      amount,
	}
}

// StakeUpdateEvent is a decoded StakeUpdate log from the StakingInfo: ValidatorID's total stake became NewAmount POL at the validator's Nonce.
type StakeUpdateEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	Nonce       *big.Int
	NewAmount   *big.Int
}

func NewStakeUpdateEvent(contract *types.Address, validatorID *big.Int, nonce *big.Int, newAmount *big.Int) *StakeUpdateEvent {
	return &StakeUpdateEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		Nonce:       nonce,
		NewAmount:   newAmount,
	}
}

// ShareBurnedWithIDEvent is a decoded ShareBurnedWithId log from the EventsHub: User burned Tokens shares of ValidatorID worth Amount POL into the unbond at Nonce.
type ShareBurnedWithIDEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	Amount      *big.Int
	Tokens      *big.Int
	Nonce       *big.Int
}

func NewShareBurnedWithIDEvent(contract *types.Address, validatorID *big.Int, user *types.Address, amount *big.Int, tokens *big.Int, nonce *big.Int) *ShareBurnedWithIDEvent {
	return &ShareBurnedWithIDEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		Amount:      amount,
		Tokens:      tokens,
		Nonce:       nonce,
	}
}

// DelegatorUnstakeWithIDEvent is a decoded DelegatorUnstakeWithId log from the EventsHub: User claimed Amount POL of its unbond at Nonce at ValidatorID.
type DelegatorUnstakeWithIDEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	User        *types.Address
	Amount      *big.Int
	Nonce       *big.Int
}

func NewDelegatorUnstakeWithIDEvent(contract *types.Address, validatorID *big.Int, user *types.Address, amount *big.Int, nonce *big.Int) *DelegatorUnstakeWithIDEvent {
	return &DelegatorUnstakeWithIDEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		User:        user,
		Amount:      amount,
		Nonce:       nonce,
	}
}

// SharesTransferEvent is a decoded SharesTransfer log from the EventsHub: From moved Value shares of ValidatorID to To.
type SharesTransferEvent struct {
	Contract    *types.Address
	ValidatorID *big.Int
	From        *types.Address
	To          *types.Address
	Value       *big.Int
}

func NewSharesTransferEvent(contract *types.Address, validatorID *big.Int, from *types.Address, to *types.Address, value *big.Int) *SharesTransferEvent {
	return &SharesTransferEvent{
		Contract:    contract,
		ValidatorID: validatorID,
		From:        from,
		To:          to,
		Value:       value,
	}
}

// UpdateCommissionRateEvent is a decoded UpdateCommissionRate log from the EventsHub: ValidatorID changed its commission from OldCommissionRate to NewCommissionRate percent.
type UpdateCommissionRateEvent struct {
	Contract          *types.Address
	ValidatorID       *big.Int
	NewCommissionRate *big.Int
	OldCommissionRate *big.Int
}

func NewUpdateCommissionRateEvent(contract *types.Address, validatorID *big.Int, newCommissionRate *big.Int, oldCommissionRate *big.Int) *UpdateCommissionRateEvent {
	return &UpdateCommissionRateEvent{
		Contract:          contract,
		ValidatorID:       validatorID,
		NewCommissionRate: newCommissionRate,
		OldCommissionRate: oldCommissionRate,
	}
}

// ExtractShareMinted pulls every ShareMinted log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractShareMinted(logs []core.Log) ([]ShareMintedEvent, error) {
	var events []ShareMintedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !shareMintedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != shareMintedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := shareMintedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractShareMinted: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareMinted: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareMinted: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareMinted: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		tokens, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareMinted: logs[%d]: unexpected decoded type for tokens: %T", i, vals[3])
		}
		events = append(events, *NewShareMintedEvent(log.Address, validatorID, user, amount, tokens))
	}
	return events, nil
}

// ExtractShareBurned pulls every ShareBurned log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractShareBurned(logs []core.Log) ([]ShareBurnedEvent, error) {
	var events []ShareBurnedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !shareBurnedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != shareBurnedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := shareBurnedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractShareBurned: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurned: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurned: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurned: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		tokens, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurned: logs[%d]: unexpected decoded type for tokens: %T", i, vals[3])
		}
		events = append(events, *NewShareBurnedEvent(log.Address, validatorID, user, amount, tokens))
	}
	return events, nil
}

// ExtractDelegatorClaimedRewards pulls every DelegatorClaimedRewards log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDelegatorClaimedRewards(logs []core.Log) ([]DelegatorClaimedRewardsEvent, error) {
	var events []DelegatorClaimedRewardsEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !delegatorClaimedRewardsEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != delegatorClaimedRewardsEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := delegatorClaimedRewardsEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractDelegatorClaimedRewards: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorClaimedRewards: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorClaimedRewards: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		rewards, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorClaimedRewards: logs[%d]: unexpected decoded type for rewards: %T", i, vals[2])
		}
		events = append(events, *NewDelegatorClaimedRewardsEvent(log.Address, validatorID, user, rewards))
	}
	return events, nil
}

// ExtractDelegatorRestaked pulls every DelegatorRestaked log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDelegatorRestaked(logs []core.Log) ([]DelegatorRestakedEvent, error) {
	var events []DelegatorRestakedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !delegatorRestakedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != delegatorRestakedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := delegatorRestakedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractDelegatorRestaked: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorRestaked: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorRestaked: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		totalStaked, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorRestaked: logs[%d]: unexpected decoded type for totalStaked: %T", i, vals[2])
		}
		events = append(events, *NewDelegatorRestakedEvent(log.Address, validatorID, user, totalStaked))
	}
	return events, nil
}

// ExtractDelegatorUnstaked pulls every DelegatorUnstaked log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDelegatorUnstaked(logs []core.Log) ([]DelegatorUnstakedEvent, error) {
	var events []DelegatorUnstakedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !delegatorUnstakedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != delegatorUnstakedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := delegatorUnstakedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstaked: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstaked: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstaked: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstaked: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewDelegatorUnstakedEvent(log.Address, validatorID, user, amount))
	}
	return events, nil
}

// ExtractStakeUpdate pulls every StakeUpdate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractStakeUpdate(logs []core.Log) ([]StakeUpdateEvent, error) {
	var events []StakeUpdateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !stakeUpdateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != stakeUpdateEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := stakeUpdateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractStakeUpdate: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractStakeUpdate: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		nonce, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractStakeUpdate: logs[%d]: unexpected decoded type for nonce: %T", i, vals[1])
		}
		newAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractStakeUpdate: logs[%d]: unexpected decoded type for newAmount: %T", i, vals[2])
		}
		events = append(events, *NewStakeUpdateEvent(log.Address, validatorID, nonce, newAmount))
	}
	return events, nil
}

// ExtractShareBurnedWithID pulls every ShareBurnedWithId log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractShareBurnedWithID(logs []core.Log) ([]ShareBurnedWithIDEvent, error) {
	var events []ShareBurnedWithIDEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !shareBurnedWithIDEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != shareBurnedWithIDEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := shareBurnedWithIDEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractShareBurnedWithID: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurnedWithID: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurnedWithID: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurnedWithID: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		tokens, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurnedWithID: logs[%d]: unexpected decoded type for tokens: %T", i, vals[3])
		}
		nonce, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractShareBurnedWithID: logs[%d]: unexpected decoded type for nonce: %T", i, vals[4])
		}
		events = append(events, *NewShareBurnedWithIDEvent(log.Address, validatorID, user, amount, tokens, nonce))
	}
	return events, nil
}

// ExtractDelegatorUnstakeWithID pulls every DelegatorUnstakeWithId log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDelegatorUnstakeWithID(logs []core.Log) ([]DelegatorUnstakeWithIDEvent, error) {
	var events []DelegatorUnstakeWithIDEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !delegatorUnstakeWithIDEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != delegatorUnstakeWithIDEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := delegatorUnstakeWithIDEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstakeWithID: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstakeWithID: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstakeWithID: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstakeWithID: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		nonce, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractDelegatorUnstakeWithID: logs[%d]: unexpected decoded type for nonce: %T", i, vals[3])
		}
		events = append(events, *NewDelegatorUnstakeWithIDEvent(log.Address, validatorID, user, amount, nonce))
	}
	return events, nil
}

// ExtractSharesTransfer pulls every SharesTransfer log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSharesTransfer(logs []core.Log) ([]SharesTransferEvent, error) {
	var events []SharesTransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !sharesTransferEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != sharesTransferEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := sharesTransferEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractSharesTransfer: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractSharesTransfer: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		from, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractSharesTransfer: logs[%d]: unexpected decoded type for from: %T", i, vals[1])
		}
		to, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractSharesTransfer: logs[%d]: unexpected decoded type for to: %T", i, vals[2])
		}
		value, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractSharesTransfer: logs[%d]: unexpected decoded type for value: %T", i, vals[3])
		}
		events = append(events, *NewSharesTransferEvent(log.Address, validatorID, from, to, value))
	}
	return events, nil
}

// ExtractUpdateCommissionRate pulls every UpdateCommissionRate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractUpdateCommissionRate(logs []core.Log) ([]UpdateCommissionRateEvent, error) {
	var events []UpdateCommissionRateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !updateCommissionRateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != updateCommissionRateEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := updateCommissionRateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("stakemanager: extractUpdateCommissionRate: logs[%d]: %w", i, err)
		}
		validatorID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractUpdateCommissionRate: logs[%d]: unexpected decoded type for validatorID: %T", i, vals[0])
		}
		newCommissionRate, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractUpdateCommissionRate: logs[%d]: unexpected decoded type for newCommissionRate: %T", i, vals[1])
		}
		oldCommissionRate, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakemanager: extractUpdateCommissionRate: logs[%d]: unexpected decoded type for oldCommissionRate: %T", i, vals[2])
		}
		events = append(events, *NewUpdateCommissionRateEvent(log.Address, validatorID, newCommissionRate, oldCommissionRate))
	}
	return events, nil
}
