package erc5805

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractDelegateChanges pulls every ERC-5805 DelegateChanged log out of logs, skipping logs whose topic count differs. Filter by Contract afterward.
func ExtractDelegateChanges(logs []core.Log) ([]DelegateChangedEvent, error) {
	var out []DelegateChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !delegateChangedEvent.Matches(topic0) || len(log.Topics) != delegateChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc5805: extractDelegateChanges: logs[%d]: %w", i, err)
		}
		vals, err := delegateChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc5805: extractDelegateChanges: logs[%d]: %w", i, err)
		}
		delegator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc5805: extractDelegateChanges: logs[%d]: unexpected decoded type for delegator: %T", i, vals[0])
		}
		fromDelegate, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc5805: extractDelegateChanges: logs[%d]: unexpected decoded type for fromDelegate: %T", i, vals[1])
		}
		toDelegate, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc5805: extractDelegateChanges: logs[%d]: unexpected decoded type for toDelegate: %T", i, vals[2])
		}
		out = append(out, *NewDelegateChangedEvent(log.Address, delegator, fromDelegate, toDelegate))
	}
	return out, nil
}

// ExtractDelegateVotesChanges pulls every ERC-5805 DelegateVotesChanged log out of logs, like ExtractDelegateChanges.
func ExtractDelegateVotesChanges(logs []core.Log) ([]DelegateVotesChangedEvent, error) {
	var out []DelegateVotesChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !delegateVotesChangedEvent.Matches(topic0) || len(log.Topics) != delegateVotesChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc5805: extractDelegateVotesChanges: logs[%d]: %w", i, err)
		}
		vals, err := delegateVotesChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc5805: extractDelegateVotesChanges: logs[%d]: %w", i, err)
		}
		delegate, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc5805: extractDelegateVotesChanges: logs[%d]: unexpected decoded type for delegate: %T", i, vals[0])
		}
		previousBalance, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc5805: extractDelegateVotesChanges: logs[%d]: unexpected decoded type for previousBalance: %T", i, vals[1])
		}
		newBalance, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc5805: extractDelegateVotesChanges: logs[%d]: unexpected decoded type for newBalance: %T", i, vals[2])
		}
		out = append(out, *NewDelegateVotesChangedEvent(log.Address, delegate, previousBalance, newBalance))
	}
	return out, nil
}
