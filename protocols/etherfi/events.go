package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractDeposit pulls every LiquidityPool Deposit log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractDeposit(logs []core.Log) ([]DepositEvent, error) {
	var events []DepositEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !depositEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != depositEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := depositEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("etherfi: extractDeposit: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractDeposit: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		amount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractDeposit: logs[%d]: unexpected decoded type for amount: %T", i, vals[1])
		}
		source, ok := vals[2].(uint8)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractDeposit: logs[%d]: unexpected decoded type for source: %T", i, vals[2])
		}
		referral, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractDeposit: logs[%d]: unexpected decoded type for referral: %T", i, vals[3])
		}
		events = append(events, *NewDepositEvent(log.Address, sender, amount, source, referral))
	}
	return events, nil
}

// ExtractWithdraw pulls every LiquidityPool Withdraw log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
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
			return nil, fmt.Errorf("etherfi: extractWithdraw: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdraw: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		recipient, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdraw: logs[%d]: unexpected decoded type for recipient: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdraw: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		source, ok := vals[3].(uint8)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdraw: logs[%d]: unexpected decoded type for source: %T", i, vals[3])
		}
		events = append(events, *NewWithdrawEvent(log.Address, sender, recipient, amount, source))
	}
	return events, nil
}

// ExtractWithdrawRequestCreated pulls every WithdrawRequestCreated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawRequestCreated(logs []core.Log) ([]WithdrawRequestCreatedEvent, error) {
	var events []WithdrawRequestCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawRequestCreatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawRequestCreatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawRequestCreatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestCreated: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(uint32)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestCreated: logs[%d]: unexpected decoded type for requestID: %T", i, vals[0])
		}
		amountOfEETH, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestCreated: logs[%d]: unexpected decoded type for amountOfEETH: %T", i, vals[1])
		}
		shareOfEETH, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestCreated: logs[%d]: unexpected decoded type for shareOfEETH: %T", i, vals[2])
		}
		owner, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestCreated: logs[%d]: unexpected decoded type for owner: %T", i, vals[3])
		}
		events = append(events, *NewWithdrawRequestCreatedEvent(log.Address, new(big.Int).SetUint64(uint64(requestID)), amountOfEETH, shareOfEETH, owner))
	}
	return events, nil
}

// ExtractWithdrawRequestClaimed pulls every WithdrawRequestClaimed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawRequestClaimed(logs []core.Log) ([]WithdrawRequestClaimedEvent, error) {
	var events []WithdrawRequestClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawRequestClaimedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawRequestClaimedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawRequestClaimedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestClaimed: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(uint32)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestClaimed: logs[%d]: unexpected decoded type for requestID: %T", i, vals[0])
		}
		amountOfEETH, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestClaimed: logs[%d]: unexpected decoded type for amountOfEETH: %T", i, vals[1])
		}
		shareOfEETH, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestClaimed: logs[%d]: unexpected decoded type for shareOfEETH: %T", i, vals[2])
		}
		owner, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("etherfi: extractWithdrawRequestClaimed: logs[%d]: unexpected decoded type for owner: %T", i, vals[3])
		}
		events = append(events, *NewWithdrawRequestClaimedEvent(log.Address, new(big.Int).SetUint64(uint64(requestID)), amountOfEETH, shareOfEETH, owner))
	}
	return events, nil
}
