package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractWithdrawApprovals pulls every WithdrawApproval log out of logs from any Aave V4 TakerPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractWithdrawApprovals(logs []core.Log) ([]WithdrawApprovalEvent, error) {
	var events []WithdrawApprovalEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawApprovalEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawApprovalEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawApprovalEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractWithdrawApprovals: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawApprovals: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		reserveID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawApprovals: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[1])
		}
		owner, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawApprovals: logs[%d]: unexpected decoded type for owner: %T", i, vals[2])
		}
		spender, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawApprovals: logs[%d]: unexpected decoded type for spender: %T", i, vals[3])
		}
		amount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawApprovals: logs[%d]: unexpected decoded type for amount: %T", i, vals[4])
		}
		events = append(events, *NewWithdrawApprovalEvent(log.Address, spoke, owner, spender, reserveID, amount))
	}
	return events, nil
}

// ExtractBorrowApprovals pulls every BorrowApproval log out of logs from any Aave V4 TakerPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractBorrowApprovals(logs []core.Log) ([]BorrowApprovalEvent, error) {
	var events []BorrowApprovalEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !borrowApprovalEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != borrowApprovalEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := borrowApprovalEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractBorrowApprovals: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowApprovals: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		reserveID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowApprovals: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[1])
		}
		owner, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowApprovals: logs[%d]: unexpected decoded type for owner: %T", i, vals[2])
		}
		spender, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowApprovals: logs[%d]: unexpected decoded type for spender: %T", i, vals[3])
		}
		amount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowApprovals: logs[%d]: unexpected decoded type for amount: %T", i, vals[4])
		}
		events = append(events, *NewBorrowApprovalEvent(log.Address, spoke, owner, spender, reserveID, amount))
	}
	return events, nil
}

// ExtractWithdrawsOnBehalfOf pulls every WithdrawOnBehalfOf log out of logs from any Aave V4 TakerPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractWithdrawsOnBehalfOf(logs []core.Log) ([]WithdrawOnBehalfOfEvent, error) {
	var events []WithdrawOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		reserveID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[3])
		}
		withdrawnShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: unexpected decoded type for withdrawnShares: %T", i, vals[4])
		}
		withdrawnAmount, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdrawsOnBehalfOf: logs[%d]: unexpected decoded type for withdrawnAmount: %T", i, vals[5])
		}
		events = append(events, *NewWithdrawOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf, reserveID, withdrawnShares, withdrawnAmount))
	}
	return events, nil
}

// ExtractBorrowsOnBehalfOf pulls every BorrowOnBehalfOf log out of logs from any Aave V4 TakerPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractBorrowsOnBehalfOf(logs []core.Log) ([]BorrowOnBehalfOfEvent, error) {
	var events []BorrowOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !borrowOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != borrowOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := borrowOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		reserveID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[3])
		}
		drawnShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: unexpected decoded type for drawnShares: %T", i, vals[4])
		}
		drawnAmount, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrowsOnBehalfOf: logs[%d]: unexpected decoded type for drawnAmount: %T", i, vals[5])
		}
		events = append(events, *NewBorrowOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf, reserveID, drawnShares, drawnAmount))
	}
	return events, nil
}
