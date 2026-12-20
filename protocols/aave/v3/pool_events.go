package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractSupplies pulls every Supply log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSupplies(logs []core.Log) ([]SupplyEvent, error) {
	var events []SupplyEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !supplyEvent.Matches(topic0) || len(log.Topics) != supplyEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: %w", i, err)
		}
		vals, err := supplyEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: %w", i, err)
		}
		reserve, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: unexpected decoded type for reserve: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		referralCode, ok := vals[4].(uint16)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractSupplies: logs[%d]: unexpected decoded type for referralCode: %T", i, vals[4])
		}
		events = append(events, *NewSupplyEvent(log.Address, reserve, user, onBehalfOf, amount, referralCode))
	}
	return events, nil
}

// ExtractWithdraws pulls every Withdraw log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractWithdraws(logs []core.Log) ([]WithdrawEvent, error) {
	var events []WithdrawEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !withdrawEvent.Matches(topic0) || len(log.Topics) != withdrawEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractWithdraws: logs[%d]: %w", i, err)
		}
		vals, err := withdrawEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractWithdraws: logs[%d]: %w", i, err)
		}
		reserve, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractWithdraws: logs[%d]: unexpected decoded type for reserve: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractWithdraws: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		to, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractWithdraws: logs[%d]: unexpected decoded type for to: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractWithdraws: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		events = append(events, *NewWithdrawEvent(log.Address, reserve, user, to, amount))
	}
	return events, nil
}

// ExtractBorrows pulls every Borrow log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractBorrows(logs []core.Log) ([]BorrowEvent, error) {
	var events []BorrowEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !borrowEvent.Matches(topic0) || len(log.Topics) != borrowEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: %w", i, err)
		}
		vals, err := borrowEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: %w", i, err)
		}
		reserve, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for reserve: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		onBehalfOf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		interestRateMode, ok := vals[4].(uint8)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for interestRateMode: %T", i, vals[4])
		}
		borrowRate, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for borrowRate: %T", i, vals[5])
		}
		referralCode, ok := vals[6].(uint16)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBorrows: logs[%d]: unexpected decoded type for referralCode: %T", i, vals[6])
		}
		events = append(events, *NewBorrowEvent(log.Address, reserve, user, onBehalfOf, amount, InterestRateMode(interestRateMode), borrowRate, referralCode))
	}
	return events, nil
}

// ExtractRepays pulls every Repay log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractRepays(logs []core.Log) ([]RepayEvent, error) {
	var events []RepayEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !repayEvent.Matches(topic0) || len(log.Topics) != repayEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: %w", i, err)
		}
		vals, err := repayEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: %w", i, err)
		}
		reserve, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: unexpected decoded type for reserve: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		repayer, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: unexpected decoded type for repayer: %T", i, vals[2])
		}
		amount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: unexpected decoded type for amount: %T", i, vals[3])
		}
		useATokens, ok := vals[4].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractRepays: logs[%d]: unexpected decoded type for useATokens: %T", i, vals[4])
		}
		events = append(events, *NewRepayEvent(log.Address, reserve, user, repayer, amount, useATokens))
	}
	return events, nil
}

// ExtractReserveUsedAsCollateralEnabled pulls every ReserveUsedAsCollateralEnabled log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractReserveUsedAsCollateralEnabled(logs []core.Log) ([]ReserveUsedAsCollateralEnabledEvent, error) {
	var events []ReserveUsedAsCollateralEnabledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !reserveUsedAsCollateralEnabledEvent.Matches(topic0) || len(log.Topics) != reserveUsedAsCollateralEnabledEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralEnabled: logs[%d]: %w", i, err)
		}
		vals, err := reserveUsedAsCollateralEnabledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralEnabled: logs[%d]: %w", i, err)
		}
		reserve, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralEnabled: logs[%d]: unexpected decoded type for reserve: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralEnabled: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		events = append(events, *NewReserveUsedAsCollateralEnabledEvent(log.Address, reserve, user))
	}
	return events, nil
}

// ExtractReserveUsedAsCollateralDisabled pulls every ReserveUsedAsCollateralDisabled log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractReserveUsedAsCollateralDisabled(logs []core.Log) ([]ReserveUsedAsCollateralDisabledEvent, error) {
	var events []ReserveUsedAsCollateralDisabledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !reserveUsedAsCollateralDisabledEvent.Matches(topic0) || len(log.Topics) != reserveUsedAsCollateralDisabledEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralDisabled: logs[%d]: %w", i, err)
		}
		vals, err := reserveUsedAsCollateralDisabledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralDisabled: logs[%d]: %w", i, err)
		}
		reserve, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralDisabled: logs[%d]: unexpected decoded type for reserve: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractReserveUsedAsCollateralDisabled: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		events = append(events, *NewReserveUsedAsCollateralDisabledEvent(log.Address, reserve, user))
	}
	return events, nil
}

// ExtractLiquidationCalls decodes logs matching LiquidationCall's signature and four topics from any address, skipping other topic counts and failing on bad data.
// Filter by Pool address and Removed first, and keep each source log to match its block and log index.
func ExtractLiquidationCalls(logs []core.Log) ([]LiquidationCallEvent, error) {
	var events []LiquidationCallEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !liquidationCallEvent.Matches(topic0) || len(log.Topics) != liquidationCallEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: %w", i, err)
		}
		vals, err := liquidationCallEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: %w", i, err)
		}
		collateralAsset, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for collateralAsset: %T", i, vals[0])
		}
		debtAsset, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for debtAsset: %T", i, vals[1])
		}
		user, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for user: %T", i, vals[2])
		}
		debtToCover, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for debtToCover: %T", i, vals[3])
		}
		liquidatedCollateralAmount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for liquidatedCollateralAmount: %T", i, vals[4])
		}
		liquidator, ok := vals[5].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for liquidator: %T", i, vals[5])
		}
		receiveAToken, ok := vals[6].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractLiquidationCalls: logs[%d]: unexpected decoded type for receiveAToken: %T", i, vals[6])
		}
		events = append(events, *NewLiquidationCallEvent(log.Address, collateralAsset, debtAsset, user, debtToCover, liquidatedCollateralAmount, liquidator, receiveAToken))
	}
	return events, nil
}

// ExtractUserEModeSets pulls every UserEModeSet log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractUserEModeSets(logs []core.Log) ([]UserEModeSetEvent, error) {
	var events []UserEModeSetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !userEModeSetEvent.Matches(topic0) || len(log.Topics) != userEModeSetEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractUserEModeSets: logs[%d]: %w", i, err)
		}
		vals, err := userEModeSetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractUserEModeSets: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractUserEModeSets: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		categoryID, ok := vals[1].(uint8)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractUserEModeSets: logs[%d]: unexpected decoded type for categoryId: %T", i, vals[1])
		}
		events = append(events, *NewUserEModeSetEvent(log.Address, user, categoryID))
	}
	return events, nil
}

// ExtractPositionManagerApprovals pulls every PositionManagerApproved log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractPositionManagerApprovals(logs []core.Log) ([]PositionManagerEvent, error) {
	var events []PositionManagerEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !positionManagerApprovedEvent.Matches(topic0) || len(log.Topics) != positionManagerApprovedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractPositionManagerApprovals: logs[%d]: %w", i, err)
		}
		vals, err := positionManagerApprovedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractPositionManagerApprovals: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractPositionManagerApprovals: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		positionManager, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractPositionManagerApprovals: logs[%d]: unexpected decoded type for positionManager: %T", i, vals[1])
		}
		events = append(events, *NewPositionManagerEvent(log.Address, user, positionManager))
	}
	return events, nil
}

// ExtractPositionManagerRevocations pulls every PositionManagerRevoked log out of logs from any Aave V3 Pool and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractPositionManagerRevocations(logs []core.Log) ([]PositionManagerEvent, error) {
	var events []PositionManagerEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !positionManagerRevokedEvent.Matches(topic0) || len(log.Topics) != positionManagerRevokedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractPositionManagerRevocations: logs[%d]: %w", i, err)
		}
		vals, err := positionManagerRevokedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractPositionManagerRevocations: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractPositionManagerRevocations: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		positionManager, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractPositionManagerRevocations: logs[%d]: unexpected decoded type for positionManager: %T", i, vals[1])
		}
		events = append(events, *NewPositionManagerEvent(log.Address, user, positionManager))
	}
	return events, nil
}
