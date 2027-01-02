package sgho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures sGho emits beyond ERC-4626 and ERC-20, tracking its yield rate and supply cap.
var (
	yieldUpdatedEvent = abi.NewEvent("YieldUpdated", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	targetRateScheduledEvent = abi.NewEvent("TargetRateScheduled", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	pendingTargetRateCancelledEvent = abi.NewEvent("PendingTargetRateCancelled", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	supplyCapUpdatedEvent = abi.NewEvent("SupplyCapUpdated", []abi.EventParam{
		{Type: abi.Uint256},
	}, false)
)

// YieldUpdatedEvent is a decoded YieldUpdated log: a new yield checkpoint: the ray YieldIndex at Timestamp, compounding at TargetRate basis points from then on.
type YieldUpdatedEvent struct {
	Contract   *types.Address
	YieldIndex *big.Int
	TargetRate *big.Int
	Timestamp  *big.Int
}

func NewYieldUpdatedEvent(contract *types.Address, yieldIndex, targetRate, timestamp *big.Int) *YieldUpdatedEvent {
	return &YieldUpdatedEvent{
		Contract:   contract,
		YieldIndex: yieldIndex,
		TargetRate: targetRate,
		Timestamp:  timestamp,
	}
}

// TargetRateScheduledEvent is a decoded TargetRateScheduled log: governance scheduled NewRate basis points from EffectiveAt.
type TargetRateScheduledEvent struct {
	Contract    *types.Address
	NewRate     *big.Int
	EffectiveAt *big.Int
}

func NewTargetRateScheduledEvent(contract *types.Address, newRate, effectiveAt *big.Int) *TargetRateScheduledEvent {
	return &TargetRateScheduledEvent{
		Contract:    contract,
		NewRate:     newRate,
		EffectiveAt: effectiveAt,
	}
}

// PendingTargetRateCancelledEvent is a decoded PendingTargetRateCancelled log: a scheduled Rate due at EffectiveAt was cancelled.
type PendingTargetRateCancelledEvent struct {
	Contract    *types.Address
	Rate        *big.Int
	EffectiveAt *big.Int
}

func NewPendingTargetRateCancelledEvent(contract *types.Address, rate, effectiveAt *big.Int) *PendingTargetRateCancelledEvent {
	return &PendingTargetRateCancelledEvent{
		Contract:    contract,
		Rate:        rate,
		EffectiveAt: effectiveAt,
	}
}

// SupplyCapUpdatedEvent is a decoded SupplyCapUpdated log: governance set the supply cap to NewSupplyCap whole GHO.
type SupplyCapUpdatedEvent struct {
	Contract     *types.Address
	NewSupplyCap *big.Int
}

func NewSupplyCapUpdatedEvent(contract *types.Address, newSupplyCap *big.Int) *SupplyCapUpdatedEvent {
	return &SupplyCapUpdatedEvent{
		Contract:     contract,
		NewSupplyCap: newSupplyCap,
	}
}

// ExtractYieldUpdated pulls every YieldUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractYieldUpdated(logs []core.Log) ([]YieldUpdatedEvent, error) {
	var events []YieldUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !yieldUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != yieldUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := yieldUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("sgho: extractYieldUpdated: logs[%d]: %w", i, err)
		}
		yieldIndex, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractYieldUpdated: logs[%d]: unexpected decoded type for yieldIndex: %T", i, vals[0])
		}
		targetRate, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractYieldUpdated: logs[%d]: unexpected decoded type for targetRate: %T", i, vals[1])
		}
		timestamp, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractYieldUpdated: logs[%d]: unexpected decoded type for timestamp: %T", i, vals[2])
		}
		events = append(events, *NewYieldUpdatedEvent(log.Address, yieldIndex, targetRate, timestamp))
	}
	return events, nil
}

// ExtractTargetRateScheduled pulls every TargetRateScheduled log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractTargetRateScheduled(logs []core.Log) ([]TargetRateScheduledEvent, error) {
	var events []TargetRateScheduledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !targetRateScheduledEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != targetRateScheduledEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := targetRateScheduledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("sgho: extractTargetRateScheduled: logs[%d]: %w", i, err)
		}
		newRate, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractTargetRateScheduled: logs[%d]: unexpected decoded type for newRate: %T", i, vals[0])
		}
		effectiveAt, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractTargetRateScheduled: logs[%d]: unexpected decoded type for effectiveAt: %T", i, vals[1])
		}
		events = append(events, *NewTargetRateScheduledEvent(log.Address, newRate, effectiveAt))
	}
	return events, nil
}

// ExtractPendingTargetRateCancelled pulls every PendingTargetRateCancelled log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractPendingTargetRateCancelled(logs []core.Log) ([]PendingTargetRateCancelledEvent, error) {
	var events []PendingTargetRateCancelledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !pendingTargetRateCancelledEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != pendingTargetRateCancelledEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := pendingTargetRateCancelledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("sgho: extractPendingTargetRateCancelled: logs[%d]: %w", i, err)
		}
		rate, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractPendingTargetRateCancelled: logs[%d]: unexpected decoded type for rate: %T", i, vals[0])
		}
		effectiveAt, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractPendingTargetRateCancelled: logs[%d]: unexpected decoded type for effectiveAt: %T", i, vals[1])
		}
		events = append(events, *NewPendingTargetRateCancelledEvent(log.Address, rate, effectiveAt))
	}
	return events, nil
}

// ExtractSupplyCapUpdated pulls every SupplyCapUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSupplyCapUpdated(logs []core.Log) ([]SupplyCapUpdatedEvent, error) {
	var events []SupplyCapUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !supplyCapUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != supplyCapUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := supplyCapUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("sgho: extractSupplyCapUpdated: logs[%d]: %w", i, err)
		}
		newSupplyCap, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("sgho: extractSupplyCapUpdated: logs[%d]: unexpected decoded type for newSupplyCap: %T", i, vals[0])
		}
		events = append(events, *NewSupplyCapUpdatedEvent(log.Address, newSupplyCap))
	}
	return events, nil
}
