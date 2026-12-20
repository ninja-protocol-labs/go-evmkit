package permissionedresolver

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// ExtractResolversCreated pulls every ResolverCreated log out of logs, to be filtered by Contract afterward.
func ExtractResolversCreated(logs []core.Log) ([]ResolverCreatedEvent, error) {
	var events []ResolverCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !resolverCreatedEvent.Matches(topic0) || len(log.Topics) != resolverCreatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractResolversCreated: logs[%d]: %w", i, err)
		}
		if _, err := resolverCreatedEvent.Decode(topics, log.Data); err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractResolversCreated: logs[%d]: %w", i, err)
		}
		events = append(events, *NewResolverCreatedEvent(log.Address))
	}
	return events, nil
}

// ExtractLinks pulls every Linked log out of logs, to be filtered by Contract afterward.
func ExtractLinks(logs []core.Log) ([]LinkedEvent, error) {
	var events []LinkedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !linkedEvent.Matches(topic0) || len(log.Topics) != linkedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractLinks: logs[%d]: %w", i, err)
		}
		vals, err := linkedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractLinks: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractLinks: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		node, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractLinks: logs[%d]: unexpected decoded type for node: %T", i, vals[1])
		}
		name, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractLinks: logs[%d]: unexpected decoded type for name: %T", i, vals[2])
		}
		events = append(events, *NewLinkedEvent(log.Address, recordID, types.NewHashFromBytes(node), name))
	}
	return events, nil
}

// ExtractClears pulls every Cleared log out of logs, to be filtered by Contract afterward.
func ExtractClears(logs []core.Log) ([]ClearedEvent, error) {
	var events []ClearedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !clearedEvent.Matches(topic0) || len(log.Topics) != clearedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractClears: logs[%d]: %w", i, err)
		}
		vals, err := clearedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractClears: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractClears: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		events = append(events, *NewClearedEvent(log.Address, recordID))
	}
	return events, nil
}

// ExtractResourceArguments pulls every ResourceArgument log out of logs, to be filtered by Contract afterward.
func ExtractResourceArguments(logs []core.Log) ([]ResourceArgumentEvent, error) {
	var events []ResourceArgumentEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !resourceArgumentEvent.Matches(topic0) || len(log.Topics) != resourceArgumentEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractResourceArguments: logs[%d]: %w", i, err)
		}
		vals, err := resourceArgumentEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractResourceArguments: logs[%d]: %w", i, err)
		}
		resource, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractResourceArguments: logs[%d]: unexpected decoded type for resource: %T", i, vals[0])
		}
		arg, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractResourceArguments: logs[%d]: unexpected decoded type for arg: %T", i, vals[1])
		}
		events = append(events, *NewResourceArgumentEvent(log.Address, resource, arg))
	}
	return events, nil
}

// ExtractABIsUpdated pulls every ABIUpdated log out of logs, to be filtered by Contract afterward.
func ExtractABIsUpdated(logs []core.Log) ([]ABIUpdatedEvent, error) {
	var events []ABIUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !abiUpdatedEvent.Matches(topic0) || len(log.Topics) != abiUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractABIsUpdated: logs[%d]: %w", i, err)
		}
		vals, err := abiUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractABIsUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractABIsUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		contentType, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractABIsUpdated: logs[%d]: unexpected decoded type for contentType: %T", i, vals[1])
		}
		events = append(events, *NewABIUpdatedEvent(log.Address, recordID, contentType))
	}
	return events, nil
}

// ExtractAddressesUpdated pulls every AddressUpdated log out of logs, to be filtered by Contract afterward.
func ExtractAddressesUpdated(logs []core.Log) ([]AddressUpdatedEvent, error) {
	var events []AddressUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !addressUpdatedEvent.Matches(topic0) || len(log.Topics) != addressUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractAddressesUpdated: logs[%d]: %w", i, err)
		}
		vals, err := addressUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractAddressesUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractAddressesUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		coinType, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractAddressesUpdated: logs[%d]: unexpected decoded type for coinType: %T", i, vals[1])
		}
		address, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractAddressesUpdated: logs[%d]: unexpected decoded type for addressBytes: %T", i, vals[2])
		}
		events = append(events, *NewAddressUpdatedEvent(log.Address, recordID, coinType, address))
	}
	return events, nil
}

// ExtractContenthashesUpdated pulls every ContenthashUpdated log out of logs, to be filtered by Contract afterward.
func ExtractContenthashesUpdated(logs []core.Log) ([]ContenthashUpdatedEvent, error) {
	var events []ContenthashUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !contenthashUpdatedEvent.Matches(topic0) || len(log.Topics) != contenthashUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractContenthashesUpdated: logs[%d]: %w", i, err)
		}
		vals, err := contenthashUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractContenthashesUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractContenthashesUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		hash, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractContenthashesUpdated: logs[%d]: unexpected decoded type for hash: %T", i, vals[1])
		}
		events = append(events, *NewContenthashUpdatedEvent(log.Address, recordID, hash))
	}
	return events, nil
}

// ExtractDataUpdated pulls every DataUpdated log out of logs, to be filtered by Contract afterward.
func ExtractDataUpdated(logs []core.Log) ([]DataUpdatedEvent, error) {
	var events []DataUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !dataUpdatedEvent.Matches(topic0) || len(log.Topics) != dataUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractDataUpdated: logs[%d]: %w", i, err)
		}
		vals, err := dataUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractDataUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractDataUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		keyHash, ok := vals[1].(abi.Topic)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractDataUpdated: logs[%d]: unexpected decoded type for keyHash: %T", i, vals[1])
		}
		key, ok := vals[2].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractDataUpdated: logs[%d]: unexpected decoded type for key: %T", i, vals[2])
		}
		value, ok := vals[3].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractDataUpdated: logs[%d]: unexpected decoded type for value: %T", i, vals[3])
		}
		events = append(events, *NewDataUpdatedEvent(log.Address, recordID, types.NewHashFromBytes(keyHash[:]), key, value))
	}
	return events, nil
}

// ExtractInterfacesUpdated pulls every InterfaceUpdated log out of logs, to be filtered by Contract afterward.
func ExtractInterfacesUpdated(logs []core.Log) ([]InterfaceUpdatedEvent, error) {
	var events []InterfaceUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !interfaceUpdatedEvent.Matches(topic0) || len(log.Topics) != interfaceUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractInterfacesUpdated: logs[%d]: %w", i, err)
		}
		vals, err := interfaceUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractInterfacesUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractInterfacesUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		interfaceID, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractInterfacesUpdated: logs[%d]: unexpected decoded type for interfaceId: %T", i, vals[1])
		}
		implementer, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractInterfacesUpdated: logs[%d]: unexpected decoded type for implementer: %T", i, vals[2])
		}
		events = append(events, *NewInterfaceUpdatedEvent(log.Address, recordID, erc165.InterfaceID(interfaceID), implementer))
	}
	return events, nil
}

// ExtractNamesUpdated pulls every NameUpdated log out of logs, to be filtered by Contract afterward.
func ExtractNamesUpdated(logs []core.Log) ([]NameUpdatedEvent, error) {
	var events []NameUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !nameUpdatedEvent.Matches(topic0) || len(log.Topics) != nameUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractNamesUpdated: logs[%d]: %w", i, err)
		}
		vals, err := nameUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractNamesUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractNamesUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		primaryName, ok := vals[1].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractNamesUpdated: logs[%d]: unexpected decoded type for primaryName: %T", i, vals[1])
		}
		events = append(events, *NewNameUpdatedEvent(log.Address, recordID, primaryName))
	}
	return events, nil
}

// ExtractTextsUpdated pulls every TextUpdated log out of logs, to be filtered by Contract afterward.
func ExtractTextsUpdated(logs []core.Log) ([]TextUpdatedEvent, error) {
	var events []TextUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !textUpdatedEvent.Matches(topic0) || len(log.Topics) != textUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractTextsUpdated: logs[%d]: %w", i, err)
		}
		vals, err := textUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedresolver: extractTextsUpdated: logs[%d]: %w", i, err)
		}
		recordID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractTextsUpdated: logs[%d]: unexpected decoded type for recordId: %T", i, vals[0])
		}
		keyHash, ok := vals[1].(abi.Topic)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractTextsUpdated: logs[%d]: unexpected decoded type for keyHash: %T", i, vals[1])
		}
		key, ok := vals[2].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractTextsUpdated: logs[%d]: unexpected decoded type for key: %T", i, vals[2])
		}
		value, ok := vals[3].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedresolver: extractTextsUpdated: logs[%d]: unexpected decoded type for value: %T", i, vals[3])
		}
		events = append(events, *NewTextUpdatedEvent(log.Address, recordID, types.NewHashFromBytes(keyHash[:]), key, value))
	}
	return events, nil
}
