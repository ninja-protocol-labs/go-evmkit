package erc173

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractOwnershipTransfers pulls every OwnershipTransferred-shaped log out of logs, from any contract, so filter by Contract afterward.
func ExtractOwnershipTransfers(logs []core.Log) ([]OwnershipTransferredEvent, error) {
	var transfers []OwnershipTransferredEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !ownershipTransferredEvent.Matches(topic0) || len(log.Topics) != ownershipTransferredEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc173: extractOwnershipTransfers: logs[%d]: %w", i, err)
		}
		vals, err := ownershipTransferredEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc173: extractOwnershipTransfers: logs[%d]: %w", i, err)
		}
		previousOwner, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc173: extractOwnershipTransfers: logs[%d]: unexpected decoded type for previousOwner: %T", i, vals[0])
		}
		newOwner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc173: extractOwnershipTransfers: logs[%d]: unexpected decoded type for newOwner: %T", i, vals[1])
		}
		transfers = append(transfers, *NewOwnershipTransferredEvent(log.Address, previousOwner, newOwner))
	}
	return transfers, nil
}
