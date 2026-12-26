package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractSetTokenizationSpokeImmutables pulls every SetTokenizationSpokeImmutables log out of logs and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSetTokenizationSpokeImmutables(logs []core.Log) ([]SetTokenizationSpokeImmutablesEvent, error) {
	var events []SetTokenizationSpokeImmutablesEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !setTokenizationSpokeImmutablesEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != setTokenizationSpokeImmutablesEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := setTokenizationSpokeImmutablesEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractSetTokenizationSpokeImmutables: logs[%d]: %w", i, err)
		}
		hub, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetTokenizationSpokeImmutables: logs[%d]: unexpected decoded type for hub: %T", i, vals[0])
		}
		assetID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetTokenizationSpokeImmutables: logs[%d]: unexpected decoded type for assetId: %T", i, vals[1])
		}
		events = append(events, *NewSetTokenizationSpokeImmutablesEvent(log.Address, hub, assetID))
	}
	return events, nil
}
