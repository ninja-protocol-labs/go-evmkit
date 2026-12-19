package reverseregistrar

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractReverseClaims pulls every ReverseClaimed log out of logs, so filter by Contract afterward.
func ExtractReverseClaims(logs []core.Log) ([]ReverseClaimedEvent, error) {
	var events []ReverseClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !reverseClaimedEvent.Matches(topic0) || len(log.Topics) != reverseClaimedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("reverseregistrar: extractReverseClaims: logs[%d]: %w", i, err)
		}
		vals, err := reverseClaimedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("reverseregistrar: extractReverseClaims: logs[%d]: %w", i, err)
		}
		addr, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("reverseregistrar: extractReverseClaims: logs[%d]: unexpected decoded type for addr: %T", i, vals[0])
		}
		node, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("reverseregistrar: extractReverseClaims: logs[%d]: unexpected decoded type for node: %T", i, vals[1])
		}
		events = append(events, *NewReverseClaimedEvent(log.Address, addr, types.NewHashFromBytes(node)))
	}
	return events, nil
}

// ExtractDefaultResolversChanged pulls every DefaultResolverChanged log out of logs, so filter by Contract afterward.
func ExtractDefaultResolversChanged(logs []core.Log) ([]DefaultResolverChangedEvent, error) {
	var events []DefaultResolverChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !defaultResolverChangedEvent.Matches(topic0) || len(log.Topics) != defaultResolverChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("reverseregistrar: extractDefaultResolversChanged: logs[%d]: %w", i, err)
		}
		vals, err := defaultResolverChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("reverseregistrar: extractDefaultResolversChanged: logs[%d]: %w", i, err)
		}
		resolver, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("reverseregistrar: extractDefaultResolversChanged: logs[%d]: unexpected decoded type for resolver: %T", i, vals[0])
		}
		events = append(events, *NewDefaultResolverChangedEvent(log.Address, resolver))
	}
	return events, nil
}

// ExtractControllersChanged pulls every ControllerChanged log out of logs, so filter by Contract afterward.
func ExtractControllersChanged(logs []core.Log) ([]ControllerChangedEvent, error) {
	var events []ControllerChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !controllerChangedEvent.Matches(topic0) || len(log.Topics) != controllerChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("reverseregistrar: extractControllersChanged: logs[%d]: %w", i, err)
		}
		vals, err := controllerChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("reverseregistrar: extractControllersChanged: logs[%d]: %w", i, err)
		}
		controller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("reverseregistrar: extractControllersChanged: logs[%d]: unexpected decoded type for controller: %T", i, vals[0])
		}
		enabled, ok := vals[1].(bool)
		if !ok {
			return nil, fmt.Errorf("reverseregistrar: extractControllersChanged: logs[%d]: unexpected decoded type for enabled: %T", i, vals[1])
		}
		events = append(events, *NewControllerChangedEvent(log.Address, controller, enabled))
	}
	return events, nil
}
