package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractForceDeallocate pulls every Vault V2 ForceDeallocate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractForceDeallocate(logs []core.Log) ([]ForceDeallocateEvent, error) {
	var events []ForceDeallocateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !forceDeallocateV2Event.Matches(log.Topics[0].Array()) || len(log.Topics) != forceDeallocateV2Event.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := forceDeallocateV2Event.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		adapter, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: unexpected decoded type for adapter: %T", i, vals[1])
		}
		assets, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: unexpected decoded type for assets: %T", i, vals[2])
		}
		onBehalf, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[3])
		}
		idsRaw, ok := vals[4].([]any)
		if !ok {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: unexpected decoded type for ids: %T", i, vals[4])
		}
		ids := make([]types.Hash, len(idsRaw))
		for j, raw := range idsRaw {
			id, ok := raw.([]byte)
			if !ok {
				return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: ids[%d]: unexpected decoded type: %T", i, j, raw)
			}
			ids[j] = *types.NewHashFromBytes(id)
		}
		penaltyAssets, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractForceDeallocate: logs[%d]: unexpected decoded type for penaltyAssets: %T", i, vals[5])
		}
		events = append(events, *NewForceDeallocateEvent(log.Address, sender, adapter, assets, onBehalf, ids, penaltyAssets))
	}
	return events, nil
}

// ExtractAccrueInterest pulls every Vault V2 AccrueInterest log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAccrueInterest(logs []core.Log) ([]AccrueInterestEvent, error) {
	var events []AccrueInterestEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !accrueInterestV2Event.Matches(log.Topics[0].Array()) || len(log.Topics) != accrueInterestV2Event.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := accrueInterestV2Event.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractAccrueInterest: logs[%d]: %w", i, err)
		}
		amounts := make([]*big.Int, 4)
		for j, name := range []string{"previousTotalAssets", "newTotalAssets", "performanceFeeShares", "managementFeeShares"} {
			v, ok := vals[j].(*big.Int)
			if !ok {
				return nil, fmt.Errorf("morpho: extractAccrueInterest: logs[%d]: unexpected decoded type for %s: %T", i, name, vals[j])
			}
			amounts[j] = v
		}
		events = append(events, *NewAccrueInterestEvent(log.Address, amounts[0], amounts[1], amounts[2], amounts[3]))
	}
	return events, nil
}
