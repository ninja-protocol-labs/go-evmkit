package erc7540

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractDepositRequests pulls every ERC-7540 DepositRequest log out of logs, skipping logs whose topic count differs. Filter by Contract afterward.
func ExtractDepositRequests(logs []core.Log) ([]DepositRequestEvent, error) {
	var out []DepositRequestEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !depositRequestEvent.Matches(topic0) || len(log.Topics) != depositRequestEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: %w", i, err)
		}
		vals, err := depositRequestEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: %w", i, err)
		}
		controller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: unexpected decoded type for controller: %T", i, vals[0])
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: unexpected decoded type for owner: %T", i, vals[1])
		}
		requestID, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: unexpected decoded type for requestID: %T", i, vals[2])
		}
		sender, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: unexpected decoded type for sender: %T", i, vals[3])
		}
		assets, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractDepositRequests: logs[%d]: unexpected decoded type for assets: %T", i, vals[4])
		}
		out = append(out, *NewDepositRequestEvent(log.Address, controller, owner, requestID, sender, assets))
	}
	return out, nil
}

// ExtractRedeemRequests pulls every ERC-7540 RedeemRequest log out of logs, like ExtractDepositRequests.
func ExtractRedeemRequests(logs []core.Log) ([]RedeemRequestEvent, error) {
	var out []RedeemRequestEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !redeemRequestEvent.Matches(topic0) || len(log.Topics) != redeemRequestEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: %w", i, err)
		}
		vals, err := redeemRequestEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: %w", i, err)
		}
		controller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: unexpected decoded type for controller: %T", i, vals[0])
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: unexpected decoded type for owner: %T", i, vals[1])
		}
		requestID, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: unexpected decoded type for requestID: %T", i, vals[2])
		}
		sender, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: unexpected decoded type for sender: %T", i, vals[3])
		}
		shares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractRedeemRequests: logs[%d]: unexpected decoded type for shares: %T", i, vals[4])
		}
		out = append(out, *NewRedeemRequestEvent(log.Address, controller, owner, requestID, sender, shares))
	}
	return out, nil
}

// ExtractOperatorSets pulls every ERC-7540 OperatorSet log out of logs, like ExtractDepositRequests.
func ExtractOperatorSets(logs []core.Log) ([]OperatorSetEvent, error) {
	var out []OperatorSetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !operatorSetEvent.Matches(topic0) || len(log.Topics) != operatorSetEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc7540: extractOperatorSets: logs[%d]: %w", i, err)
		}
		vals, err := operatorSetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc7540: extractOperatorSets: logs[%d]: %w", i, err)
		}
		controller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractOperatorSets: logs[%d]: unexpected decoded type for controller: %T", i, vals[0])
		}
		operator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractOperatorSets: logs[%d]: unexpected decoded type for operator: %T", i, vals[1])
		}
		approved, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("erc7540: extractOperatorSets: logs[%d]: unexpected decoded type for approved: %T", i, vals[2])
		}
		out = append(out, *NewOperatorSetEvent(log.Address, controller, operator, approved))
	}
	return out, nil
}
