package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractUpdateConfigPermissions pulls every UpdateConfigPermissions log out of logs from any Aave V4 ConfigPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractUpdateConfigPermissions(logs []core.Log) ([]UpdateConfigPermissionsEvent, error) {
	var events []UpdateConfigPermissionsEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !updateConfigPermissionsEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != updateConfigPermissionsEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := updateConfigPermissionsEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		delegator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: unexpected decoded type for delegator: %T", i, vals[1])
		}
		delegatee, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: unexpected decoded type for delegatee: %T", i, vals[2])
		}
		oldPermissions, ok := vals[3].(uint8)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: unexpected decoded type for oldPermissions: %T", i, vals[3])
		}
		if oldPermissions > 7 {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: oldPermissions %d has bits above the three permission flags", i, oldPermissions)
		}
		newPermissions, ok := vals[4].(uint8)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: unexpected decoded type for newPermissions: %T", i, vals[4])
		}
		if newPermissions > 7 {
			return nil, fmt.Errorf("aavev4: extractUpdateConfigPermissions: logs[%d]: newPermissions %d has bits above the three permission flags", i, newPermissions)
		}
		events = append(events, *NewUpdateConfigPermissionsEvent(log.Address, spoke, delegator, delegatee, NewConfigPermissions(oldPermissions&1 != 0, oldPermissions&2 != 0, oldPermissions&4 != 0), NewConfigPermissions(newPermissions&1 != 0, newPermissions&2 != 0, newPermissions&4 != 0)))
	}
	return events, nil
}

// ExtractSetUsingAsCollateralsOnBehalfOf pulls every SetUsingAsCollateralOnBehalfOf log out of logs from any Aave V4 ConfigPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSetUsingAsCollateralsOnBehalfOf(logs []core.Log) ([]SetUsingAsCollateralOnBehalfOfEvent, error) {
	var events []SetUsingAsCollateralOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !setUsingAsCollateralOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != setUsingAsCollateralOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := setUsingAsCollateralOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		reserveID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[3])
		}
		usingAsCollateral, ok := vals[4].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollateralsOnBehalfOf: logs[%d]: unexpected decoded type for usingAsCollateral: %T", i, vals[4])
		}
		events = append(events, *NewSetUsingAsCollateralOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf, reserveID, usingAsCollateral))
	}
	return events, nil
}

// ExtractUpdateUserRiskPremiumsOnBehalfOf pulls every UpdateUserRiskPremiumOnBehalfOf log out of logs from any Aave V4 ConfigPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractUpdateUserRiskPremiumsOnBehalfOf(logs []core.Log) ([]UpdateUserRiskPremiumOnBehalfOfEvent, error) {
	var events []UpdateUserRiskPremiumOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !updateUserRiskPremiumOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != updateUserRiskPremiumOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := updateUserRiskPremiumOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractUpdateUserRiskPremiumsOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateUserRiskPremiumsOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateUserRiskPremiumsOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateUserRiskPremiumsOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		events = append(events, *NewUpdateUserRiskPremiumOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf))
	}
	return events, nil
}

// ExtractUpdateUserDynamicConfigsOnBehalfOf pulls every UpdateUserDynamicConfigOnBehalfOf log out of logs from any Aave V4 ConfigPositionManager and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractUpdateUserDynamicConfigsOnBehalfOf(logs []core.Log) ([]UpdateUserDynamicConfigOnBehalfOfEvent, error) {
	var events []UpdateUserDynamicConfigOnBehalfOfEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !updateUserDynamicConfigOnBehalfOfEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != updateUserDynamicConfigOnBehalfOfEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := updateUserDynamicConfigOnBehalfOfEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractUpdateUserDynamicConfigsOnBehalfOf: logs[%d]: %w", i, err)
		}
		spoke, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateUserDynamicConfigsOnBehalfOf: logs[%d]: unexpected decoded type for spoke: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateUserDynamicConfigsOnBehalfOf: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractUpdateUserDynamicConfigsOnBehalfOf: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		events = append(events, *NewUpdateUserDynamicConfigOnBehalfOfEvent(log.Address, spoke, caller, onBehalfOf))
	}
	return events, nil
}
