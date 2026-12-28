package lido

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractWithdrawalRequested pulls every WithdrawalRequested log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalRequested(logs []core.Log) ([]WithdrawalRequestedEvent, error) {
	var events []WithdrawalRequestedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalRequestedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalRequestedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalRequestedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("lido: extractWithdrawalRequested: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalRequested: logs[%d]: unexpected decoded type for requestId: %T", i, vals[0])
		}
		requestor, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalRequested: logs[%d]: unexpected decoded type for requestor: %T", i, vals[1])
		}
		owner, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalRequested: logs[%d]: unexpected decoded type for owner: %T", i, vals[2])
		}
		amountOfStETH, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalRequested: logs[%d]: unexpected decoded type for amountOfStETH: %T", i, vals[3])
		}
		amountOfShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalRequested: logs[%d]: unexpected decoded type for amountOfShares: %T", i, vals[4])
		}
		events = append(events, *NewWithdrawalRequestedEvent(log.Address, requestID, requestor, owner, amountOfStETH, amountOfShares))
	}
	return events, nil
}

// ExtractWithdrawalsFinalized pulls every WithdrawalsFinalized log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalsFinalized(logs []core.Log) ([]WithdrawalsFinalizedEvent, error) {
	var events []WithdrawalsFinalizedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalsFinalizedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalsFinalizedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalsFinalizedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("lido: extractWithdrawalsFinalized: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalsFinalized: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalsFinalized: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		amountOfETHLocked, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalsFinalized: logs[%d]: unexpected decoded type for amountOfETHLocked: %T", i, vals[2])
		}
		sharesToBurn, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalsFinalized: logs[%d]: unexpected decoded type for sharesToBurn: %T", i, vals[3])
		}
		timestamp, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalsFinalized: logs[%d]: unexpected decoded type for timestamp: %T", i, vals[4])
		}
		events = append(events, *NewWithdrawalsFinalizedEvent(log.Address, from, to, amountOfETHLocked, sharesToBurn, timestamp))
	}
	return events, nil
}

// ExtractWithdrawalClaimed pulls every WithdrawalClaimed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalClaimed(logs []core.Log) ([]WithdrawalClaimedEvent, error) {
	var events []WithdrawalClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalClaimedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalClaimedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalClaimedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("lido: extractWithdrawalClaimed: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalClaimed: logs[%d]: unexpected decoded type for requestId: %T", i, vals[0])
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalClaimed: logs[%d]: unexpected decoded type for owner: %T", i, vals[1])
		}
		receiver, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalClaimed: logs[%d]: unexpected decoded type for receiver: %T", i, vals[2])
		}
		amountOfETH, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractWithdrawalClaimed: logs[%d]: unexpected decoded type for amountOfETH: %T", i, vals[3])
		}
		events = append(events, *NewWithdrawalClaimedEvent(log.Address, requestID, owner, receiver, amountOfETH))
	}
	return events, nil
}
