package ethena

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// ExtractRewardsReceived pulls every RewardsReceived log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardsReceived(logs []core.Log) ([]RewardsReceivedEvent, error) {
	var events []RewardsReceivedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardsReceivedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardsReceivedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardsReceivedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("ethena: extractRewardsReceived: logs[%d]: %w", i, err)
		}
		amount, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethena: extractRewardsReceived: logs[%d]: unexpected decoded type for amount: %T", i, vals[0])
		}
		events = append(events, *NewRewardsReceivedEvent(log.Address, amount))
	}
	return events, nil
}

// ExtractCooldownDurationUpdated pulls every CooldownDurationUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractCooldownDurationUpdated(logs []core.Log) ([]CooldownDurationUpdatedEvent, error) {
	var events []CooldownDurationUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !cooldownDurationUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != cooldownDurationUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := cooldownDurationUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("ethena: extractCooldownDurationUpdated: logs[%d]: %w", i, err)
		}
		previousDuration, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethena: extractCooldownDurationUpdated: logs[%d]: unexpected decoded type for previousDuration: %T", i, vals[0])
		}
		newDuration, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethena: extractCooldownDurationUpdated: logs[%d]: unexpected decoded type for newDuration: %T", i, vals[1])
		}
		events = append(events, *NewCooldownDurationUpdatedEvent(log.Address, previousDuration, newDuration))
	}
	return events, nil
}
