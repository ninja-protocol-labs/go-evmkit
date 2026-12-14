package erc7579

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractModulesInstalled decodes every ModuleInstalled log in logs.
func ExtractModulesInstalled(logs []core.Log) ([]ModuleInstalledEvent, error) {
	events, err := extractModuleEvents(moduleInstalledEvent, logs)
	if err != nil {
		return nil, fmt.Errorf("erc7579: extractModulesInstalled: %w", err)
	}
	return events, nil
}

// ExtractModulesUninstalled decodes every ModuleUninstalled log in logs.
func ExtractModulesUninstalled(logs []core.Log) ([]ModuleInstalledEvent, error) {
	events, err := extractModuleEvents(moduleUninstalledEvent, logs)
	if err != nil {
		return nil, fmt.Errorf("erc7579: extractModulesUninstalled: %w", err)
	}
	return events, nil
}

func extractModuleEvents(event *abi.Event, logs []core.Log) ([]ModuleInstalledEvent, error) {
	var events []ModuleInstalledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !event.Matches(topic0) || len(log.Topics) != event.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("logs[%d]: %w", i, err)
		}
		vals, err := event.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("logs[%d]: %w", i, err)
		}
		moduleTypeID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("logs[%d]: unexpected decoded type for moduleTypeId: %T", i, vals[0])
		}
		module, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("logs[%d]: unexpected decoded type for module: %T", i, vals[1])
		}
		events = append(events, *NewModuleInstalledEvent(log.Address, moduleTypeID, module))
	}
	return events, nil
}

// ExtractTryExecuteFails decodes every OpenZeppelin ERC7579TryExecuteFail log in logs.
func ExtractTryExecuteFails(logs []core.Log) ([]TryExecuteFailEvent, error) {
	var events []TryExecuteFailEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !tryExecuteFailEvent.Matches(topic0) || len(log.Topics) != tryExecuteFailEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc7579: extractTryExecuteFails: logs[%d]: %w", i, err)
		}
		vals, err := tryExecuteFailEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc7579: extractTryExecuteFails: logs[%d]: %w", i, err)
		}
		index, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7579: extractTryExecuteFails: logs[%d]: unexpected decoded type for index: %T", i, vals[0])
		}
		returnData, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc7579: extractTryExecuteFails: logs[%d]: unexpected decoded type for returnData: %T", i, vals[1])
		}
		events = append(events, *NewTryExecuteFailEvent(log.Address, index, returnData))
	}
	return events, nil
}
