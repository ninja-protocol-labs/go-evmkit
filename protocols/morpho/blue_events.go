package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractBlueSupplies pulls every Morpho Blue Supply log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueSupplies(logs []core.Log) ([]BlueMarketEvent, error) {
	var events []BlueMarketEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueSupplyEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueSupplyEvent.TopicCount() {
			continue
		}

		vals, err := blueSupplyEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueSupplies: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplies: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplies: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplies: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[2])
		}
		assets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplies: logs[%d]: unexpected decoded type for assets: %T", i, vals[3])
		}
		shares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplies: logs[%d]: unexpected decoded type for shares: %T", i, vals[4])
		}
		events = append(events, *NewBlueMarketEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, nil, assets, shares))
	}
	return events, nil
}

// ExtractBlueWithdrawals pulls every Morpho Blue Withdraw log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueWithdrawals(logs []core.Log) ([]BlueMarketEvent, error) {
	var events []BlueMarketEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueWithdrawEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueWithdrawEvent.TopicCount() {
			continue
		}

		vals, err := blueWithdrawEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[2])
		}
		receiver, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: unexpected decoded type for receiver: %T", i, vals[3])
		}
		assets, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: unexpected decoded type for assets: %T", i, vals[4])
		}
		shares, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawals: logs[%d]: unexpected decoded type for shares: %T", i, vals[5])
		}
		events = append(events, *NewBlueMarketEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, receiver, assets, shares))
	}
	return events, nil
}

// ExtractBlueBorrows pulls every Morpho Blue Borrow log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueBorrows(logs []core.Log) ([]BlueMarketEvent, error) {
	var events []BlueMarketEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueBorrowEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueBorrowEvent.TopicCount() {
			continue
		}

		vals, err := blueBorrowEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[2])
		}
		receiver, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: unexpected decoded type for receiver: %T", i, vals[3])
		}
		assets, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: unexpected decoded type for assets: %T", i, vals[4])
		}
		shares, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueBorrows: logs[%d]: unexpected decoded type for shares: %T", i, vals[5])
		}
		events = append(events, *NewBlueMarketEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, receiver, assets, shares))
	}
	return events, nil
}

// ExtractBlueRepays pulls every Morpho Blue Repay log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueRepays(logs []core.Log) ([]BlueMarketEvent, error) {
	var events []BlueMarketEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueRepayEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueRepayEvent.TopicCount() {
			continue
		}

		vals, err := blueRepayEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueRepays: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueRepays: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueRepays: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueRepays: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[2])
		}
		assets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueRepays: logs[%d]: unexpected decoded type for assets: %T", i, vals[3])
		}
		shares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueRepays: logs[%d]: unexpected decoded type for shares: %T", i, vals[4])
		}
		events = append(events, *NewBlueMarketEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, nil, assets, shares))
	}
	return events, nil
}

// ExtractBlueSupplyCollaterals pulls every Morpho Blue SupplyCollateral log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueSupplyCollaterals(logs []core.Log) ([]BlueMarketEvent, error) {
	var events []BlueMarketEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueSupplyCollateralEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueSupplyCollateralEvent.TopicCount() {
			continue
		}

		vals, err := blueSupplyCollateralEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueSupplyCollaterals: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplyCollaterals: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplyCollaterals: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplyCollaterals: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[2])
		}
		assets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSupplyCollaterals: logs[%d]: unexpected decoded type for assets: %T", i, vals[3])
		}
		events = append(events, *NewBlueMarketEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, nil, assets, nil))
	}
	return events, nil
}

// ExtractBlueWithdrawCollaterals pulls every Morpho Blue WithdrawCollateral log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueWithdrawCollaterals(logs []core.Log) ([]BlueMarketEvent, error) {
	var events []BlueMarketEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueWithdrawCollateralEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueWithdrawCollateralEvent.TopicCount() {
			continue
		}

		vals, err := blueWithdrawCollateralEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawCollaterals: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawCollaterals: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawCollaterals: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		onBehalf, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawCollaterals: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[2])
		}
		receiver, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawCollaterals: logs[%d]: unexpected decoded type for receiver: %T", i, vals[3])
		}
		assets, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueWithdrawCollaterals: logs[%d]: unexpected decoded type for assets: %T", i, vals[4])
		}
		events = append(events, *NewBlueMarketEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, receiver, assets, nil))
	}
	return events, nil
}

// ExtractBlueLiquidations pulls every Morpho Blue Liquidate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueLiquidations(logs []core.Log) ([]BlueLiquidateEvent, error) {
	var events []BlueLiquidateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueLiquidateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueLiquidateEvent.TopicCount() {
			continue
		}

		vals, err := blueLiquidateEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		caller, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for caller: %T", i, vals[1])
		}
		borrower, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for borrower: %T", i, vals[2])
		}
		repaidAssets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for repaidAssets: %T", i, vals[3])
		}
		repaidShares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for repaidShares: %T", i, vals[4])
		}
		seizedAssets, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for seizedAssets: %T", i, vals[5])
		}
		badDebtAssets, ok := vals[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for badDebtAssets: %T", i, vals[6])
		}
		badDebtShares, ok := vals[7].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueLiquidations: logs[%d]: unexpected decoded type for badDebtShares: %T", i, vals[7])
		}
		events = append(events, *NewBlueLiquidateEvent(log.Address, types.NewHashFromBytes(id), caller, borrower, repaidAssets, repaidShares, seizedAssets, badDebtAssets, badDebtShares))
	}
	return events, nil
}

// ExtractBlueSetAuthorizations pulls every Morpho Blue SetAuthorization log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueSetAuthorizations(logs []core.Log) ([]BlueSetAuthorizationEvent, error) {
	var events []BlueSetAuthorizationEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueSetAuthorizationEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueSetAuthorizationEvent.TopicCount() {
			continue
		}

		vals, err := blueSetAuthorizationEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueSetAuthorizations: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSetAuthorizations: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		authorizer, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSetAuthorizations: logs[%d]: unexpected decoded type for authorizer: %T", i, vals[1])
		}
		authorized, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSetAuthorizations: logs[%d]: unexpected decoded type for authorized: %T", i, vals[2])
		}
		isAuthorized, ok := vals[3].(bool)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueSetAuthorizations: logs[%d]: unexpected decoded type for isAuthorized: %T", i, vals[3])
		}
		events = append(events, *NewBlueSetAuthorizationEvent(log.Address, caller, authorizer, authorized, isAuthorized))
	}
	return events, nil
}

// ExtractBlueAccrueInterest pulls every Morpho Blue AccrueInterest log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBlueAccrueInterest(logs []core.Log) ([]BlueAccrueInterestEvent, error) {
	var events []BlueAccrueInterestEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !blueAccrueInterestEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != blueAccrueInterestEvent.TopicCount() {
			continue
		}

		vals, err := blueAccrueInterestEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractBlueAccrueInterest: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueAccrueInterest: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		prevBorrowRate, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueAccrueInterest: logs[%d]: unexpected decoded type for prevBorrowRate: %T", i, vals[1])
		}
		interest, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueAccrueInterest: logs[%d]: unexpected decoded type for interest: %T", i, vals[2])
		}
		feeShares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractBlueAccrueInterest: logs[%d]: unexpected decoded type for feeShares: %T", i, vals[3])
		}
		events = append(events, *NewBlueAccrueInterestEvent(log.Address, types.NewHashFromBytes(id), prevBorrowRate, interest, feeShares))
	}
	return events, nil
}
