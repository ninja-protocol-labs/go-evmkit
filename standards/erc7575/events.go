package erc7575

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractVaultUpdates pulls every ERC-7575 VaultUpdate log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractVaultUpdates(logs []core.Log) ([]VaultUpdateEvent, error) {
	var updates []VaultUpdateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !vaultUpdateEvent.Matches(topic0) || len(log.Topics) != vaultUpdateEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc7575: extractVaultUpdates: logs[%d]: %w", i, err)
		}
		vals, err := vaultUpdateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc7575: extractVaultUpdates: logs[%d]: %w", i, err)
		}
		asset, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7575: extractVaultUpdates: logs[%d]: unexpected decoded type for asset: %T", i, vals[0])
		}
		vault, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7575: extractVaultUpdates: logs[%d]: unexpected decoded type for vault: %T", i, vals[1])
		}
		updates = append(updates, *NewVaultUpdateEvent(log.Address, asset, vault))
	}
	return updates, nil
}
