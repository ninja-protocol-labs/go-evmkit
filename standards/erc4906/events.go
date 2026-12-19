package erc4906

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// ExtractMetadataUpdates pulls every MetadataUpdate-shaped log out of logs, from any contract, so filter by Contract afterward.
func ExtractMetadataUpdates(logs []core.Log) ([]MetadataUpdateEvent, error) {
	var updates []MetadataUpdateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !metadataUpdateEvent.Matches(topic0) || len(log.Topics) != metadataUpdateEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4906: extractMetadataUpdates: logs[%d]: %w", i, err)
		}
		vals, err := metadataUpdateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4906: extractMetadataUpdates: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4906: extractMetadataUpdates: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		updates = append(updates, *NewMetadataUpdateEvent(log.Address, tokenID))
	}
	return updates, nil
}

// ExtractBatchMetadataUpdates pulls every BatchMetadataUpdate-shaped log out of logs, like ExtractMetadataUpdates.
func ExtractBatchMetadataUpdates(logs []core.Log) ([]BatchMetadataUpdateEvent, error) {
	var updates []BatchMetadataUpdateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !batchMetadataUpdateEvent.Matches(topic0) || len(log.Topics) != batchMetadataUpdateEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4906: extractBatchMetadataUpdates: logs[%d]: %w", i, err)
		}
		vals, err := batchMetadataUpdateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4906: extractBatchMetadataUpdates: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4906: extractBatchMetadataUpdates: logs[%d]: unexpected decoded type for fromTokenId: %T", i, vals[0])
		}
		to, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4906: extractBatchMetadataUpdates: logs[%d]: unexpected decoded type for toTokenId: %T", i, vals[1])
		}
		updates = append(updates, *NewBatchMetadataUpdateEvent(log.Address, from, to))
	}
	return updates, nil
}
