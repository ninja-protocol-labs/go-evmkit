package permissionedregistry

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractRegistriesCreated pulls every RegistryCreated log out of logs, to be filtered by Contract afterward.
func ExtractRegistriesCreated(logs []core.Log) ([]RegistryCreatedEvent, error) {
	var events []RegistryCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !registryCreatedEvent.Matches(topic0) || len(log.Topics) != registryCreatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractRegistriesCreated: logs[%d]: %w", i, err)
		}
		if _, err := registryCreatedEvent.Decode(topics, log.Data); err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractRegistriesCreated: logs[%d]: %w", i, err)
		}
		events = append(events, *NewRegistryCreatedEvent(log.Address))
	}
	return events, nil
}

// ExtractLabelsRegistered pulls every LabelRegistered log out of logs, to be filtered by Contract afterward.
func ExtractLabelsRegistered(logs []core.Log) ([]LabelRegisteredEvent, error) {
	var events []LabelRegisteredEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !labelRegisteredEvent.Matches(topic0) || len(log.Topics) != labelRegisteredEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: %w", i, err)
		}
		vals, err := labelRegisteredEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		labelHash, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: unexpected decoded type for labelHash: %T", i, vals[1])
		}
		label, ok := vals[2].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: unexpected decoded type for label: %T", i, vals[2])
		}
		owner, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: unexpected decoded type for owner: %T", i, vals[3])
		}
		expiry, ok := vals[4].(uint64)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: unexpected decoded type for expiry: %T", i, vals[4])
		}
		sender, ok := vals[5].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsRegistered: logs[%d]: unexpected decoded type for sender: %T", i, vals[5])
		}
		events = append(events, *NewLabelRegisteredEvent(log.Address, tokenID, types.NewHashFromBytes(labelHash), label, owner, expiry, sender))
	}
	return events, nil
}

// ExtractLabelsReserved pulls every LabelReserved log out of logs, to be filtered by Contract afterward.
func ExtractLabelsReserved(logs []core.Log) ([]LabelReservedEvent, error) {
	var events []LabelReservedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !labelReservedEvent.Matches(topic0) || len(log.Topics) != labelReservedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: %w", i, err)
		}
		vals, err := labelReservedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		labelHash, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: unexpected decoded type for labelHash: %T", i, vals[1])
		}
		label, ok := vals[2].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: unexpected decoded type for label: %T", i, vals[2])
		}
		expiry, ok := vals[3].(uint64)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: unexpected decoded type for expiry: %T", i, vals[3])
		}
		sender, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsReserved: logs[%d]: unexpected decoded type for sender: %T", i, vals[4])
		}
		events = append(events, *NewLabelReservedEvent(log.Address, tokenID, types.NewHashFromBytes(labelHash), label, expiry, sender))
	}
	return events, nil
}

// ExtractLabelsUnregistered pulls every LabelUnregistered log out of logs, to be filtered by Contract afterward.
func ExtractLabelsUnregistered(logs []core.Log) ([]LabelUnregisteredEvent, error) {
	var events []LabelUnregisteredEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !labelUnregisteredEvent.Matches(topic0) || len(log.Topics) != labelUnregisteredEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsUnregistered: logs[%d]: %w", i, err)
		}
		vals, err := labelUnregisteredEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsUnregistered: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsUnregistered: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractLabelsUnregistered: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		events = append(events, *NewLabelUnregisteredEvent(log.Address, tokenID, sender))
	}
	return events, nil
}

// ExtractExpiriesUpdated pulls every ExpiryUpdated log out of logs, to be filtered by Contract afterward.
func ExtractExpiriesUpdated(logs []core.Log) ([]ExpiryUpdatedEvent, error) {
	var events []ExpiryUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !expiryUpdatedEvent.Matches(topic0) || len(log.Topics) != expiryUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractExpiriesUpdated: logs[%d]: %w", i, err)
		}
		vals, err := expiryUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractExpiriesUpdated: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractExpiriesUpdated: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		newExpiry, ok := vals[1].(uint64)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractExpiriesUpdated: logs[%d]: unexpected decoded type for newExpiry: %T", i, vals[1])
		}
		sender, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractExpiriesUpdated: logs[%d]: unexpected decoded type for sender: %T", i, vals[2])
		}
		events = append(events, *NewExpiryUpdatedEvent(log.Address, tokenID, newExpiry, sender))
	}
	return events, nil
}

// ExtractSubregistriesUpdated pulls every SubregistryUpdated log out of logs, to be filtered by Contract afterward.
func ExtractSubregistriesUpdated(logs []core.Log) ([]SubregistryUpdatedEvent, error) {
	var events []SubregistryUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !subregistryUpdatedEvent.Matches(topic0) || len(log.Topics) != subregistryUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractSubregistriesUpdated: logs[%d]: %w", i, err)
		}
		vals, err := subregistryUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractSubregistriesUpdated: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractSubregistriesUpdated: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		subregistry, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractSubregistriesUpdated: logs[%d]: unexpected decoded type for subregistry: %T", i, vals[1])
		}
		sender, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractSubregistriesUpdated: logs[%d]: unexpected decoded type for sender: %T", i, vals[2])
		}
		events = append(events, *NewSubregistryUpdatedEvent(log.Address, tokenID, subregistry, sender))
	}
	return events, nil
}

// ExtractResolversUpdated pulls every ResolverUpdated log out of logs, to be filtered by Contract afterward.
func ExtractResolversUpdated(logs []core.Log) ([]ResolverUpdatedEvent, error) {
	var events []ResolverUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !resolverUpdatedEvent.Matches(topic0) || len(log.Topics) != resolverUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractResolversUpdated: logs[%d]: %w", i, err)
		}
		vals, err := resolverUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractResolversUpdated: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractResolversUpdated: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		resolver, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractResolversUpdated: logs[%d]: unexpected decoded type for resolver: %T", i, vals[1])
		}
		sender, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractResolversUpdated: logs[%d]: unexpected decoded type for sender: %T", i, vals[2])
		}
		events = append(events, *NewResolverUpdatedEvent(log.Address, tokenID, resolver, sender))
	}
	return events, nil
}

// ExtractURIsUpdated pulls every URIUpdated log out of logs, to be filtered by Contract afterward.
func ExtractURIsUpdated(logs []core.Log) ([]URIUpdatedEvent, error) {
	var events []URIUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !uriUpdatedEvent.Matches(topic0) || len(log.Topics) != uriUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractURIsUpdated: logs[%d]: %w", i, err)
		}
		vals, err := uriUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractURIsUpdated: logs[%d]: %w", i, err)
		}
		uri, ok := vals[0].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractURIsUpdated: logs[%d]: unexpected decoded type for uri: %T", i, vals[0])
		}
		renderer, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractURIsUpdated: logs[%d]: unexpected decoded type for renderer: %T", i, vals[1])
		}
		sender, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractURIsUpdated: logs[%d]: unexpected decoded type for sender: %T", i, vals[2])
		}
		events = append(events, *NewURIUpdatedEvent(log.Address, uri, renderer, sender))
	}
	return events, nil
}

// ExtractTokensRegenerated pulls every TokenRegenerated log out of logs, to be filtered by Contract afterward.
func ExtractTokensRegenerated(logs []core.Log) ([]TokenRegeneratedEvent, error) {
	var events []TokenRegeneratedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !tokenRegeneratedEvent.Matches(topic0) || len(log.Topics) != tokenRegeneratedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractTokensRegenerated: logs[%d]: %w", i, err)
		}
		vals, err := tokenRegeneratedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractTokensRegenerated: logs[%d]: %w", i, err)
		}
		oldTokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractTokensRegenerated: logs[%d]: unexpected decoded type for oldTokenId: %T", i, vals[0])
		}
		newTokenID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractTokensRegenerated: logs[%d]: unexpected decoded type for newTokenId: %T", i, vals[1])
		}
		events = append(events, *NewTokenRegeneratedEvent(log.Address, oldTokenID, newTokenID))
	}
	return events, nil
}

// ExtractParentsUpdated pulls every ParentUpdated log out of logs, to be filtered by Contract afterward.
func ExtractParentsUpdated(logs []core.Log) ([]ParentUpdatedEvent, error) {
	var events []ParentUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !parentUpdatedEvent.Matches(topic0) || len(log.Topics) != parentUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractParentsUpdated: logs[%d]: %w", i, err)
		}
		vals, err := parentUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractParentsUpdated: logs[%d]: %w", i, err)
		}
		parent, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractParentsUpdated: logs[%d]: unexpected decoded type for parent: %T", i, vals[0])
		}
		label, ok := vals[1].(string)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractParentsUpdated: logs[%d]: unexpected decoded type for label: %T", i, vals[1])
		}
		sender, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractParentsUpdated: logs[%d]: unexpected decoded type for sender: %T", i, vals[2])
		}
		events = append(events, *NewParentUpdatedEvent(log.Address, parent, label, sender))
	}
	return events, nil
}

// ExtractTokenResources pulls every TokenResource log out of logs, to be filtered by Contract afterward.
func ExtractTokenResources(logs []core.Log) ([]TokenResourceEvent, error) {
	var events []TokenResourceEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !tokenResourceEvent.Matches(topic0) || len(log.Topics) != tokenResourceEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractTokenResources: logs[%d]: %w", i, err)
		}
		vals, err := tokenResourceEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("permissionedregistry: extractTokenResources: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractTokenResources: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		resource, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("permissionedregistry: extractTokenResources: logs[%d]: unexpected decoded type for resource: %T", i, vals[1])
		}
		events = append(events, *NewTokenResourceEvent(log.Address, tokenID, resource))
	}
	return events, nil
}
