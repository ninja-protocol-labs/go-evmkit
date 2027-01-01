package rocketpool

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractDepositReceived pulls every DepositReceived log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDepositReceived(logs []core.Log) ([]DepositReceivedEvent, error) {
	var events []DepositReceivedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !depositReceivedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != depositReceivedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := depositReceivedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("rocketpool: extractDepositReceived: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractDepositReceived: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractDepositReceived: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		time, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractDepositReceived: logs[%d]: unexpected decoded type for time: %T", i, vals[2])
		}
		events = append(events, *NewDepositReceivedEvent(log.Address, from, amount, time))
	}
	return events, nil
}

// ExtractTokensMinted pulls every TokensMinted log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractTokensMinted(logs []core.Log) ([]TokensMintedEvent, error) {
	var events []TokensMintedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !tokensMintedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != tokensMintedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := tokensMintedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("rocketpool: extractTokensMinted: logs[%d]: %w", i, err)
		}
		to, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensMinted: logs[%d]: unexpected decoded type for to: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensMinted: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		ethAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensMinted: logs[%d]: unexpected decoded type for ethAmount: %T", i, vals[2])
		}
		time, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensMinted: logs[%d]: unexpected decoded type for time: %T", i, vals[3])
		}
		events = append(events, *NewTokensMintedEvent(log.Address, to, amount, ethAmount, time))
	}
	return events, nil
}

// ExtractTokensBurned pulls every TokensBurned log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractTokensBurned(logs []core.Log) ([]TokensBurnedEvent, error) {
	var events []TokensBurnedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !tokensBurnedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != tokensBurnedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := tokensBurnedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("rocketpool: extractTokensBurned: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensBurned: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensBurned: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		ethAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensBurned: logs[%d]: unexpected decoded type for ethAmount: %T", i, vals[2])
		}
		time, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("rocketpool: extractTokensBurned: logs[%d]: unexpected decoded type for time: %T", i, vals[3])
		}
		events = append(events, *NewTokensBurnedEvent(log.Address, from, amount, ethAmount, time))
	}
	return events, nil
}
