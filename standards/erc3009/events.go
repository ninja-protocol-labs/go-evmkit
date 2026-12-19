package erc3009

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractAuthorizationUsed pulls every AuthorizationUsed log out of logs, so filter by Contract afterward.
func ExtractAuthorizationUsed(logs []core.Log) ([]AuthorizationUsedEvent, error) {
	var events []AuthorizationUsedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !authorizationUsedEvent.Matches(topic0) || len(log.Topics) != authorizationUsedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc3009: extractAuthorizationUsed: logs[%d]: %w", i, err)
		}
		vals, err := authorizationUsedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc3009: extractAuthorizationUsed: logs[%d]: %w", i, err)
		}
		authorizer, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc3009: extractAuthorizationUsed: logs[%d]: unexpected decoded type for authorizer: %T", i, vals[0])
		}
		nonce, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc3009: extractAuthorizationUsed: logs[%d]: unexpected decoded type for nonce: %T", i, vals[1])
		}
		events = append(events, *NewAuthorizationUsedEvent(log.Address, authorizer, types.NewHashFromBytes(nonce)))
	}
	return events, nil
}

// ExtractAuthorizationCanceled pulls every AuthorizationCanceled log out of logs, like ExtractAuthorizationUsed.
func ExtractAuthorizationCanceled(logs []core.Log) ([]AuthorizationCanceledEvent, error) {
	var events []AuthorizationCanceledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !authorizationCanceledEvent.Matches(topic0) || len(log.Topics) != authorizationCanceledEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc3009: extractAuthorizationCanceled: logs[%d]: %w", i, err)
		}
		vals, err := authorizationCanceledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc3009: extractAuthorizationCanceled: logs[%d]: %w", i, err)
		}
		authorizer, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc3009: extractAuthorizationCanceled: logs[%d]: unexpected decoded type for authorizer: %T", i, vals[0])
		}
		nonce, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc3009: extractAuthorizationCanceled: logs[%d]: unexpected decoded type for nonce: %T", i, vals[1])
		}
		events = append(events, *NewAuthorizationCanceledEvent(log.Address, authorizer, types.NewHashFromBytes(nonce)))
	}
	return events, nil
}
