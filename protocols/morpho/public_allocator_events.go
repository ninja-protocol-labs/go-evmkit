package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractPublicAllocations pulls every public allocator Reallocate and AllocateFromIdle log out of logs in order and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractPublicAllocations(logs []core.Log) ([]PublicAllocationEvent, error) {
	var events []PublicAllocationEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		switch {
		case allocatorReallocateEvent.Matches(log.Topics[0].Array()) && len(log.Topics) == allocatorReallocateEvent.TopicCount():
			vals, err := allocatorReallocateEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
			if err != nil {
				return nil, fmt.Errorf("morpho: extractPublicAllocations: logs[%d]: %w", i, err)
			}
			sender, okSender := vals[0].(*types.Address)
			vault, okVault := vals[1].(*types.Address)
			deallocateAdapter, okDeallocateAdapter := vals[2].(*types.Address)
			deallocateID, okDeallocateID := vals[3].([]byte)
			allocateAdapter, okAllocateAdapter := vals[4].(*types.Address)
			allocateID, okAllocateID := vals[5].([]byte)
			assets, okAssets := vals[6].(*big.Int)
			penaltyAssets, okPenaltyAssets := vals[7].(*big.Int)
			if !okSender || !okVault || !okDeallocateAdapter || !okDeallocateID || !okAllocateAdapter || !okAllocateID || !okAssets || !okPenaltyAssets {
				return nil, fmt.Errorf("morpho: extractPublicAllocations: logs[%d]: unexpected decoded types", i)
			}
			events = append(events, *NewPublicAllocationEvent(log.Address, sender, vault, deallocateAdapter, types.NewHashFromBytes(deallocateID), allocateAdapter, types.NewHashFromBytes(allocateID), assets, penaltyAssets))
		case allocatorAllocateFromIdleEvent.Matches(log.Topics[0].Array()) && len(log.Topics) == allocatorAllocateFromIdleEvent.TopicCount():
			vals, err := allocatorAllocateFromIdleEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
			if err != nil {
				return nil, fmt.Errorf("morpho: extractPublicAllocations: logs[%d]: %w", i, err)
			}
			sender, okSender := vals[0].(*types.Address)
			vault, okVault := vals[1].(*types.Address)
			allocateAdapter, okAllocateAdapter := vals[2].(*types.Address)
			allocateID, okAllocateID := vals[3].([]byte)
			assets, okAssets := vals[4].(*big.Int)
			penaltyAssets, okPenaltyAssets := vals[5].(*big.Int)
			if !okSender || !okVault || !okAllocateAdapter || !okAllocateID || !okAssets || !okPenaltyAssets {
				return nil, fmt.Errorf("morpho: extractPublicAllocations: logs[%d]: unexpected decoded types", i)
			}
			events = append(events, *NewPublicAllocationEvent(log.Address, sender, vault, nil, nil, allocateAdapter, types.NewHashFromBytes(allocateID), assets, penaltyAssets))
		}
	}
	return events, nil
}
