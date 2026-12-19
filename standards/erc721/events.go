package erc721

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractTransfers pulls every Transfer-shaped log out of logs, from any contract, so filter by Contract afterward.
func ExtractTransfers(logs []core.Log) ([]TransferEvent, error) {
	var transfers []TransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !transferEvent.Matches(topic0) || len(log.Topics) != transferEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc721: extractTransfers: logs[%d]: %w", i, err)
		}
		vals, err := transferEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc721: extractTransfers: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc721: extractTransfers: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc721: extractTransfers: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		tokenId, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc721: extractTransfers: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[2])
		}
		transfers = append(transfers, *NewTransferEvent(log.Address, from, to, tokenId))
	}
	return transfers, nil
}

// ExtractApprovals pulls every Approval-shaped log out of logs, like ExtractTransfers.
func ExtractApprovals(logs []core.Log) ([]ApprovalEvent, error) {
	var approvals []ApprovalEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !approvalEvent.Matches(topic0) || len(log.Topics) != approvalEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc721: extractApprovals: logs[%d]: %w", i, err)
		}
		vals, err := approvalEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc721: extractApprovals: logs[%d]: %w", i, err)
		}
		owner, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc721: extractApprovals: logs[%d]: unexpected decoded type for owner: %T", i, vals[0])
		}
		approved, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc721: extractApprovals: logs[%d]: unexpected decoded type for approved: %T", i, vals[1])
		}
		tokenId, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc721: extractApprovals: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[2])
		}
		approvals = append(approvals, *NewApprovalEvent(log.Address, owner, approved, tokenId))
	}
	return approvals, nil
}

// ExtractApprovalForAll pulls every ApprovalForAll-shaped log out of logs, like ExtractTransfers.
func ExtractApprovalForAll(logs []core.Log) ([]ApprovalForAllEvent, error) {
	var approvals []ApprovalForAllEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !approvalForAllEvent.Matches(topic0) || len(log.Topics) != approvalForAllEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc721: extractApprovalForAll: logs[%d]: %w", i, err)
		}
		vals, err := approvalForAllEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc721: extractApprovalForAll: logs[%d]: %w", i, err)
		}
		owner, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc721: extractApprovalForAll: logs[%d]: unexpected decoded type for owner: %T", i, vals[0])
		}
		operator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc721: extractApprovalForAll: logs[%d]: unexpected decoded type for operator: %T", i, vals[1])
		}
		approved, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("erc721: extractApprovalForAll: logs[%d]: unexpected decoded type for approved: %T", i, vals[2])
		}
		approvals = append(approvals, *NewApprovalForAllEvent(log.Address, owner, operator, approved))
	}
	return approvals, nil
}
