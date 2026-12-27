package vrf

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractWrapperFulfillmentFailures pulls every WrapperFulfillmentFailed log out of logs from any VRF v2.5 wrapper and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractWrapperFulfillmentFailures(logs []core.Log) ([]WrapperFulfillmentFailedEvent, error) {
	var events []WrapperFulfillmentFailedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !wrapperFulfillmentFailedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != wrapperFulfillmentFailedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := wrapperFulfillmentFailedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractWrapperFulfillmentFailures: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractWrapperFulfillmentFailures: logs[%d]: unexpected decoded type for requestId: %T", i, vals[0])
		}
		consumer, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractWrapperFulfillmentFailures: logs[%d]: unexpected decoded type for consumer: %T", i, vals[1])
		}
		events = append(events, *NewWrapperFulfillmentFailedEvent(log.Address, requestID, consumer))
	}
	return events, nil
}
