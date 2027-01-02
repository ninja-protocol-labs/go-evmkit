package safetymodule

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractStaked pulls every Staked log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractStaked(logs []core.Log) ([]StakedEvent, error) {
	var events []StakedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !stakedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != stakedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := stakedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractStaked: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractStaked: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractStaked: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		assets, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractStaked: logs[%d]: unexpected decoded type for assets: %T", i, vals[2])
		}
		shares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractStaked: logs[%d]: unexpected decoded type for shares: %T", i, vals[3])
		}
		events = append(events, *NewStakedEvent(log.Address, from, to, assets, shares))
	}
	return events, nil
}

// ExtractRedeem pulls every Redeem log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRedeem(logs []core.Log) ([]RedeemEvent, error) {
	var events []RedeemEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !redeemEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != redeemEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := redeemEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractRedeem: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRedeem: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRedeem: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		assets, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRedeem: logs[%d]: unexpected decoded type for assets: %T", i, vals[2])
		}
		shares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRedeem: logs[%d]: unexpected decoded type for shares: %T", i, vals[3])
		}
		events = append(events, *NewRedeemEvent(log.Address, from, to, assets, shares))
	}
	return events, nil
}

// ExtractCooldown pulls every Cooldown log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractCooldown(logs []core.Log) ([]CooldownEvent, error) {
	var events []CooldownEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !cooldownEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != cooldownEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := cooldownEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractCooldown: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractCooldown: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractCooldown: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		events = append(events, *NewCooldownEvent(log.Address, user, amount))
	}
	return events, nil
}

// ExtractRewardsAccrued pulls every RewardsAccrued log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardsAccrued(logs []core.Log) ([]RewardsAccruedEvent, error) {
	var events []RewardsAccruedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardsAccruedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardsAccruedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardsAccruedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractRewardsAccrued: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRewardsAccrued: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRewardsAccrued: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		events = append(events, *NewRewardsAccruedEvent(log.Address, user, amount))
	}
	return events, nil
}

// ExtractRewardsClaimed pulls every RewardsClaimed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRewardsClaimed(logs []core.Log) ([]RewardsClaimedEvent, error) {
	var events []RewardsClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rewardsClaimedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rewardsClaimedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rewardsClaimedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractRewardsClaimed: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRewardsClaimed: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRewardsClaimed: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractRewardsClaimed: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewRewardsClaimedEvent(log.Address, from, to, amount))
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
			return nil, fmt.Errorf("safetymodule: extractSlashed: logs[%d]: %w", i, err)
		}
		destination, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractSlashed: logs[%d]: unexpected decoded type for destination: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractSlashed: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		events = append(events, *NewSlashedEvent(log.Address, destination, amount))
	}
	return events, nil
}

// ExtractExchangeRateChanged pulls every ExchangeRateChanged log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractExchangeRateChanged(logs []core.Log) ([]ExchangeRateChangedEvent, error) {
	var events []ExchangeRateChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !exchangeRateChangedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != exchangeRateChangedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := exchangeRateChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractExchangeRateChanged: logs[%d]: %w", i, err)
		}
		exchangeRate, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractExchangeRateChanged: logs[%d]: unexpected decoded type for exchangeRate: %T", i, vals[0])
		}
		events = append(events, *NewExchangeRateChangedEvent(log.Address, exchangeRate))
	}
	return events, nil
}

// ExtractCooldownSecondsChanged pulls every CooldownSecondsChanged log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractCooldownSecondsChanged(logs []core.Log) ([]CooldownSecondsChangedEvent, error) {
	var events []CooldownSecondsChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !cooldownSecondsChangedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != cooldownSecondsChangedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := cooldownSecondsChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("safetymodule: extractCooldownSecondsChanged: logs[%d]: %w", i, err)
		}
		cooldownSeconds, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("safetymodule: extractCooldownSecondsChanged: logs[%d]: unexpected decoded type for cooldownSeconds: %T", i, vals[0])
		}
		events = append(events, *NewCooldownSecondsChangedEvent(log.Address, cooldownSeconds))
	}
	return events, nil
}
