package defaultreverseregistrar

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractNamesForAddrChanged pulls every NameForAddrChanged log out of logs, to be filtered by Contract afterward.
func ExtractNamesForAddrChanged(logs []core.Log) ([]NameForAddrChangedEvent, error) {
	var events []NameForAddrChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !nameForAddrChangedEvent.Matches(topic0) || len(log.Topics) != nameForAddrChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("defaultreverseregistrar: extractNamesForAddrChanged: logs[%d]: %w", i, err)
		}
		vals, err := nameForAddrChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("defaultreverseregistrar: extractNamesForAddrChanged: logs[%d]: %w", i, err)
		}
		addr, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("defaultreverseregistrar: extractNamesForAddrChanged: logs[%d]: unexpected decoded type for addr: %T", i, vals[0])
		}
		name, ok := vals[1].(string)
		if !ok {
			return nil, fmt.Errorf("defaultreverseregistrar: extractNamesForAddrChanged: logs[%d]: unexpected decoded type for name: %T", i, vals[1])
		}
		events = append(events, *NewNameForAddrChangedEvent(log.Address, addr, name))
	}
	return events, nil
}

// ExtractControllersChanged pulls every ControllerChanged log out of logs, to be filtered by Contract afterward.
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
			return nil, fmt.Errorf("defaultreverseregistrar: extractControllersChanged: logs[%d]: %w", i, err)
		}
		vals, err := controllerChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("defaultreverseregistrar: extractControllersChanged: logs[%d]: %w", i, err)
		}
		controller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("defaultreverseregistrar: extractControllersChanged: logs[%d]: unexpected decoded type for controller: %T", i, vals[0])
		}
		enabled, ok := vals[1].(bool)
		if !ok {
			return nil, fmt.Errorf("defaultreverseregistrar: extractControllersChanged: logs[%d]: unexpected decoded type for enabled: %T", i, vals[1])
		}
		events = append(events, *NewControllerChangedEvent(log.Address, controller, enabled))
	}
	return events, nil
}
