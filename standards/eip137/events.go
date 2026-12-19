package eip137

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractNewOwners pulls every NewOwner-shaped log out of logs from any contract, so filter by Contract afterward.
func ExtractNewOwners(logs []core.Log) ([]NewOwnerEvent, error) {
	var events []NewOwnerEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !newOwnerEvent.Matches(topic0) || len(log.Topics) != newOwnerEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractNewOwners: logs[%d]: %w", i, err)
		}
		vals, err := newOwnerEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractNewOwners: logs[%d]: %w", i, err)
		}
		node, ok := vals[0].([]byte)
		if !ok || len(node) != types.HashLength {
			return nil, fmt.Errorf("eip137: extractNewOwners: logs[%d]: unexpected decoded type for node: %T", i, vals[0])
		}
		label, ok := vals[1].([]byte)
		if !ok || len(label) != types.HashLength {
			return nil, fmt.Errorf("eip137: extractNewOwners: logs[%d]: unexpected decoded type for label: %T", i, vals[1])
		}
		owner, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("eip137: extractNewOwners: logs[%d]: unexpected decoded type for owner: %T", i, vals[2])
		}
		events = append(events, *NewNewOwnerEvent(log.Address, types.NewHashFromBytes(node), types.NewHashFromBytes(label), owner))
	}
	return events, nil
}

// ExtractTransfers pulls every Transfer(bytes32,address)-shaped log out of logs from any contract, so filter by Contract afterward.
func ExtractTransfers(logs []core.Log) ([]TransferEvent, error) {
	var events []TransferEvent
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
			return nil, fmt.Errorf("eip137: extractTransfers: logs[%d]: %w", i, err)
		}
		vals, err := transferEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractTransfers: logs[%d]: %w", i, err)
		}
		node, ok := vals[0].([]byte)
		if !ok || len(node) != types.HashLength {
			return nil, fmt.Errorf("eip137: extractTransfers: logs[%d]: unexpected decoded type for node: %T", i, vals[0])
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("eip137: extractTransfers: logs[%d]: unexpected decoded type for owner: %T", i, vals[1])
		}
		events = append(events, *NewTransferEvent(log.Address, types.NewHashFromBytes(node), owner))
	}
	return events, nil
}

// ExtractNewResolvers pulls every NewResolver-shaped log out of logs from any contract, so filter by Contract afterward.
func ExtractNewResolvers(logs []core.Log) ([]NewResolverEvent, error) {
	var events []NewResolverEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !newResolverEvent.Matches(topic0) || len(log.Topics) != newResolverEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractNewResolvers: logs[%d]: %w", i, err)
		}
		vals, err := newResolverEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractNewResolvers: logs[%d]: %w", i, err)
		}
		node, ok := vals[0].([]byte)
		if !ok || len(node) != types.HashLength {
			return nil, fmt.Errorf("eip137: extractNewResolvers: logs[%d]: unexpected decoded type for node: %T", i, vals[0])
		}
		resolver, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("eip137: extractNewResolvers: logs[%d]: unexpected decoded type for resolver: %T", i, vals[1])
		}
		events = append(events, *NewNewResolverEvent(log.Address, types.NewHashFromBytes(node), resolver))
	}
	return events, nil
}

// ExtractNewTTLs pulls every NewTTL-shaped log out of logs from any contract, so filter by Contract afterward.
func ExtractNewTTLs(logs []core.Log) ([]NewTTLEvent, error) {
	var events []NewTTLEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !newTTLEvent.Matches(topic0) || len(log.Topics) != newTTLEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractNewTTLs: logs[%d]: %w", i, err)
		}
		vals, err := newTTLEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractNewTTLs: logs[%d]: %w", i, err)
		}
		node, ok := vals[0].([]byte)
		if !ok || len(node) != types.HashLength {
			return nil, fmt.Errorf("eip137: extractNewTTLs: logs[%d]: unexpected decoded type for node: %T", i, vals[0])
		}
		ttl, ok := vals[1].(uint64)
		if !ok {
			return nil, fmt.Errorf("eip137: extractNewTTLs: logs[%d]: unexpected decoded type for ttl: %T", i, vals[1])
		}
		events = append(events, *NewNewTTLEvent(log.Address, types.NewHashFromBytes(node), ttl))
	}
	return events, nil
}

// ExtractAddrChanges pulls every AddrChanged-shaped log out of logs from any contract, so filter by Contract afterward.
func ExtractAddrChanges(logs []core.Log) ([]AddrChangedEvent, error) {
	var events []AddrChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !addrChangedEvent.Matches(topic0) || len(log.Topics) != addrChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractAddrChanges: logs[%d]: %w", i, err)
		}
		vals, err := addrChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("eip137: extractAddrChanges: logs[%d]: %w", i, err)
		}
		node, ok := vals[0].([]byte)
		if !ok || len(node) != types.HashLength {
			return nil, fmt.Errorf("eip137: extractAddrChanges: logs[%d]: unexpected decoded type for node: %T", i, vals[0])
		}
		addr, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("eip137: extractAddrChanges: logs[%d]: unexpected decoded type for addr: %T", i, vals[1])
		}
		events = append(events, *NewAddrChangedEvent(log.Address, types.NewHashFromBytes(node), addr))
	}
	return events, nil
}
