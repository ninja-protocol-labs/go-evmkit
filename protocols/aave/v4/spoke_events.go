package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractSupplies pulls every Supply log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSupplies(logs []core.Log) ([]SupplyEvent, error) {
	var events []SupplyEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !supplyEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != supplyEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := supplyEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractSupplies: logs[%d]: %w", i, err)
		}
		reserveID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSupplies: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSupplies: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSupplies: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		suppliedShares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSupplies: logs[%d]: unexpected decoded type for suppliedShares: %T", i, vals[3])
		}
		suppliedAmount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSupplies: logs[%d]: unexpected decoded type for suppliedAmount: %T", i, vals[4])
		}
		events = append(events, *NewSupplyEvent(log.Address, reserveID, caller, user, suppliedShares, suppliedAmount))
	}
	return events, nil
}

// ExtractWithdraws pulls every Withdraw log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractWithdraws(logs []core.Log) ([]WithdrawEvent, error) {
	var events []WithdrawEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractWithdraws: logs[%d]: %w", i, err)
		}
		reserveID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdraws: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdraws: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdraws: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		withdrawnShares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdraws: logs[%d]: unexpected decoded type for withdrawnShares: %T", i, vals[3])
		}
		withdrawnAmount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractWithdraws: logs[%d]: unexpected decoded type for withdrawnAmount: %T", i, vals[4])
		}
		events = append(events, *NewWithdrawEvent(log.Address, reserveID, caller, user, withdrawnShares, withdrawnAmount))
	}
	return events, nil
}

// ExtractBorrows pulls every Borrow log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractBorrows(logs []core.Log) ([]BorrowEvent, error) {
	var events []BorrowEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !borrowEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != borrowEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := borrowEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractBorrows: logs[%d]: %w", i, err)
		}
		reserveID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrows: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrows: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrows: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		drawnShares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrows: logs[%d]: unexpected decoded type for drawnShares: %T", i, vals[3])
		}
		drawnAmount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractBorrows: logs[%d]: unexpected decoded type for drawnAmount: %T", i, vals[4])
		}
		events = append(events, *NewBorrowEvent(log.Address, reserveID, caller, user, drawnShares, drawnAmount))
	}
	return events, nil
}

// ExtractRepays pulls every Repay log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractRepays(logs []core.Log) ([]RepayEvent, error) {
	var events []RepayEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !repayEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != repayEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := repayEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: %w", i, err)
		}
		reserveID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		drawnShares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: unexpected decoded type for drawnShares: %T", i, vals[3])
		}
		totalAmountRepaid, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: unexpected decoded type for totalAmountRepaid: %T", i, vals[4])
		}
		premiumDelta, err := decodePremiumDelta(vals[5])
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractRepays: logs[%d]: %w", i, err)
		}
		events = append(events, *NewRepayEvent(log.Address, reserveID, caller, user, drawnShares, totalAmountRepaid, premiumDelta))
	}
	return events, nil
}

// ExtractSetUsingAsCollaterals pulls every SetUsingAsCollateral log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSetUsingAsCollaterals(logs []core.Log) ([]SetUsingAsCollateralEvent, error) {
	var events []SetUsingAsCollateralEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !setUsingAsCollateralEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != setUsingAsCollateralEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := setUsingAsCollateralEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollaterals: logs[%d]: %w", i, err)
		}
		reserveID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollaterals: logs[%d]: unexpected decoded type for reserveId: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollaterals: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollaterals: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		usingAsCollateral, ok := vals[3].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUsingAsCollaterals: logs[%d]: unexpected decoded type for usingAsCollateral: %T", i, vals[3])
		}
		events = append(events, *NewSetUsingAsCollateralEvent(log.Address, reserveID, caller, user, usingAsCollateral))
	}
	return events, nil
}

// ExtractSetUserPositionManagers pulls every SetUserPositionManager log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSetUserPositionManagers(logs []core.Log) ([]SetUserPositionManagerEvent, error) {
	var events []SetUserPositionManagerEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !setUserPositionManagerEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != setUserPositionManagerEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := setUserPositionManagerEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractSetUserPositionManagers: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUserPositionManagers: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		positionManager, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUserPositionManagers: logs[%d]: unexpected decoded type for positionManager: %T", i, vals[1])
		}
		approve, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractSetUserPositionManagers: logs[%d]: unexpected decoded type for approve: %T", i, vals[2])
		}
		events = append(events, *NewSetUserPositionManagerEvent(log.Address, user, positionManager, approve))
	}
	return events, nil
}

// ExtractLiquidationCalls pulls every LiquidationCall log out of logs from any Aave V4 Spoke and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractLiquidationCalls(logs []core.Log) ([]LiquidationCallEvent, error) {
	var events []LiquidationCallEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !liquidationCallEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != liquidationCallEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := liquidationCallEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: %w", i, err)
		}
		collateralReserveID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for collateralReserveId: %T", i, vals[0])
		}
		debtReserveID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for debtReserveId: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		liquidator, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for liquidator: %T", i, vals[3])
		}
		receiveShares, ok := vals[4].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for receiveShares: %T", i, vals[4])
		}
		debtAmountRestored, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for debtAmountRestored: %T", i, vals[5])
		}
		drawnSharesLiquidated, ok := vals[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for drawnSharesLiquidated: %T", i, vals[6])
		}
		premiumDelta, err := decodePremiumDelta(vals[7])
		if err != nil {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: %w", i, err)
		}
		collateralAmountRemoved, ok := vals[8].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for collateralAmountRemoved: %T", i, vals[8])
		}
		collateralSharesLiquidated, ok := vals[9].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for collateralSharesLiquidated: %T", i, vals[9])
		}
		collateralSharesToLiquidator, ok := vals[10].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: extractLiquidationCalls: logs[%d]: unexpected decoded type for collateralSharesToLiquidator: %T", i, vals[10])
		}
		events = append(events, *NewLiquidationCallEvent(log.Address, collateralReserveID, debtReserveID, user, liquidator, receiveShares, debtAmountRestored, drawnSharesLiquidated, premiumDelta, collateralAmountRemoved, collateralSharesLiquidated, collateralSharesToLiquidator))
	}
	return events, nil
}

// decodePremiumDelta converts a decoded IHubBase.PremiumDelta tuple.
func decodePremiumDelta(v any) (*PremiumDelta, error) {
	fields, ok := v.([]any)
	if !ok || len(fields) != 3 {
		return nil, fmt.Errorf("unexpected decoded type for premiumDelta: %T", v)
	}
	sharesDelta, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for premiumDelta.sharesDelta: %T", fields[0])
	}
	offsetRayDelta, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for premiumDelta.offsetRayDelta: %T", fields[1])
	}
	restoredPremiumRay, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for premiumDelta.restoredPremiumRay: %T", fields[2])
	}
	return NewPremiumDelta(sharesDelta, offsetRayDelta, restoredPremiumRay), nil
}
