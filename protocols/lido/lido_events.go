package lido

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractSubmitted pulls every Submitted log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSubmitted(logs []core.Log) ([]SubmittedEvent, error) {
	var events []SubmittedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !submittedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != submittedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := submittedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("lido: extractSubmitted: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractSubmitted: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractSubmitted: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		referral, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractSubmitted: logs[%d]: unexpected decoded type for referral: %T", i, vals[2])
		}
		events = append(events, *NewSubmittedEvent(log.Address, sender, amount, referral))
	}
	return events, nil
}

// ExtractTransferShares pulls every TransferShares log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractTransferShares(logs []core.Log) ([]TransferSharesEvent, error) {
	var events []TransferSharesEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !transferSharesEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != transferSharesEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := transferSharesEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("lido: extractTransferShares: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractTransferShares: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("lido: extractTransferShares: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		sharesValue, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTransferShares: logs[%d]: unexpected decoded type for sharesValue: %T", i, vals[2])
		}
		events = append(events, *NewTransferSharesEvent(log.Address, from, to, sharesValue))
	}
	return events, nil
}

// ExtractTokenRebased pulls every TokenRebased log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractTokenRebased(logs []core.Log) ([]TokenRebasedEvent, error) {
	var events []TokenRebasedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !tokenRebasedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != tokenRebasedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := tokenRebasedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: %w", i, err)
		}
		reportTimestamp, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for reportTimestamp: %T", i, vals[0])
		}
		timeElapsed, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for timeElapsed: %T", i, vals[1])
		}
		preTotalShares, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for preTotalShares: %T", i, vals[2])
		}
		preTotalEther, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for preTotalEther: %T", i, vals[3])
		}
		postTotalShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for postTotalShares: %T", i, vals[4])
		}
		postTotalEther, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for postTotalEther: %T", i, vals[5])
		}
		sharesMintedAsFees, ok := vals[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("lido: extractTokenRebased: logs[%d]: unexpected decoded type for sharesMintedAsFees: %T", i, vals[6])
		}
		events = append(events, *NewTokenRebasedEvent(log.Address, reportTimestamp, timeElapsed, preTotalShares, preTotalEther, postTotalShares, postTotalEther, sharesMintedAsFees))
	}
	return events, nil
}
