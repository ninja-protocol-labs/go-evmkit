package erc5192

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// ExtractLocks pulls every Locked-shaped log out of logs, from any contract, so filter by Contract afterward.
func ExtractLocks(logs []core.Log) ([]LockedEvent, error) {
	var locks []LockedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !lockedEvent.Matches(topic0) || len(log.Topics) != lockedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc5192: extractLocks: logs[%d]: %w", i, err)
		}
		vals, err := lockedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc5192: extractLocks: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc5192: extractLocks: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		locks = append(locks, *NewLockedEvent(log.Address, tokenID))
	}
	return locks, nil
}

// ExtractUnlocks pulls every Unlocked-shaped log out of logs, like ExtractLocks.
func ExtractUnlocks(logs []core.Log) ([]UnlockedEvent, error) {
	var unlocks []UnlockedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !unlockedEvent.Matches(topic0) || len(log.Topics) != unlockedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc5192: extractUnlocks: logs[%d]: %w", i, err)
		}
		vals, err := unlockedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc5192: extractUnlocks: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc5192: extractUnlocks: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		unlocks = append(unlocks, *NewUnlockedEvent(log.Address, tokenID))
	}
	return unlocks, nil
}
