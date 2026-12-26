package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractSuppliesOnBehalfOf pulls every SupplyOnBehalfOf log out of logs from any Aave V4 GiverPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSuppliesOnBehalfOf(logs []core.Log) ([]SupplyOnBehalfOfEvent, error) {
	var events []SupplyOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !supplyOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != supplyOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := supplyOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		reserveID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[3])
		}
		suppliedShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: unexpected decoded type for suppliedShares: %T", i, vals[4])
		}
		suppliedAmount, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSuppliesOnBehalfOf: logs[%d]: unexpected decoded type for suppliedAmount: %T", i, vals[5])
		}
		events = append(events, *NewSupplyOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf, reserveID, suppliedShares, suppliedAmount))
	}
	return events, nil
}

// ExtractRepaysOnBehalfOf pulls every RepayOnBehalfOf log out of logs from any Aave V4 GiverPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractRepaysOnBehalfOf(logs []core.Log) ([]RepayOnBehalfOfEvent, error) {
	var events []RepayOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !repayOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != repayOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := repayOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		reserveID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[3])
		}
		repaidShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: unexpected decoded type for repaidShares: %T", i, vals[4])
		}
		repaidAmount, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepaysOnBehalfOf: logs[%d]: unexpected decoded type for repaidAmount: %T", i, vals[5])
		}
		events = append(events, *NewRepayOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf, reserveID, repaidShares, repaidAmount))
	}
	return events, nil
}
