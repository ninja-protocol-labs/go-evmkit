package erc1967

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractUpgraded pulls every Upgraded log out of logs, from proxies and UpgradeableBeacon alike, so filter by Contract afterward.
func ExtractUpgraded(logs []core.Log) ([]UpgradedEvent, error) {
	var events []UpgradedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !upgradedEvent.Matches(topic0) || len(log.Topics) != upgradedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc1967: extractUpgraded: logs[%d]: %w", i, err)
		}
		vals, err := upgradedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc1967: extractUpgraded: logs[%d]: %w", i, err)
		}
		implementation, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc1967: extractUpgraded: logs[%d]: unexpected decoded type for implementation: %T", i, vals[0])
		}
		events = append(events, *NewUpgradedEvent(log.Address, implementation))
	}
	return events, nil
}

// ExtractAdminChanged pulls every AdminChanged log out of logs, like ExtractUpgraded.
func ExtractAdminChanged(logs []core.Log) ([]AdminChangedEvent, error) {
	var events []AdminChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !adminChangedEvent.Matches(topic0) || len(log.Topics) != adminChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc1967: extractAdminChanged: logs[%d]: %w", i, err)
		}
		vals, err := adminChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc1967: extractAdminChanged: logs[%d]: %w", i, err)
		}
		previousAdmin, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc1967: extractAdminChanged: logs[%d]: unexpected decoded type for previousAdmin: %T", i, vals[0])
		}
		newAdmin, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc1967: extractAdminChanged: logs[%d]: unexpected decoded type for newAdmin: %T", i, vals[1])
		}
		events = append(events, *NewAdminChangedEvent(log.Address, previousAdmin, newAdmin))
	}
	return events, nil
}

// ExtractBeaconUpgraded pulls every BeaconUpgraded log out of logs, like ExtractUpgraded.
func ExtractBeaconUpgraded(logs []core.Log) ([]BeaconUpgradedEvent, error) {
	var events []BeaconUpgradedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !beaconUpgradedEvent.Matches(topic0) || len(log.Topics) != beaconUpgradedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc1967: extractBeaconUpgraded: logs[%d]: %w", i, err)
		}
		vals, err := beaconUpgradedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc1967: extractBeaconUpgraded: logs[%d]: %w", i, err)
		}
		beacon, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc1967: extractBeaconUpgraded: logs[%d]: unexpected decoded type for beacon: %T", i, vals[0])
		}
		events = append(events, *NewBeaconUpgradedEvent(log.Address, beacon))
	}
	return events, nil
}
