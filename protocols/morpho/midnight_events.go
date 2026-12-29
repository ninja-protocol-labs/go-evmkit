package morpho

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractMidnightMarketsCreated pulls every Midnight MarketCreated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightMarketsCreated(logs []core.Log) ([]MidnightMarketCreatedEvent, error) {
	var events []MidnightMarketCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightMarketCreatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightMarketCreatedEvent.TopicCount() {
			continue
		}

		vals, err := midnightMarketCreatedEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightMarketsCreated: logs[%d]: %w", i, err)
		}
		market, err := MidnightMarketFromValue(vals[0])
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightMarketsCreated: logs[%d]: %w", i, err)
		}
		id, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightMarketsCreated: logs[%d]: unexpected decoded type for id: %T", i, vals[1])
		}
		events = append(events, *NewMidnightMarketCreatedEvent(log.Address, types.NewHashFromBytes(id), market))
	}
	return events, nil
}

// ExtractMidnightRepays pulls every Midnight Repay log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightRepays(logs []core.Log) ([]MidnightRepayEvent, error) {
	var events []MidnightRepayEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightRepayEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightRepayEvent.TopicCount() {
			continue
		}

		vals, err := midnightRepayEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightRepays: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightRepays: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		id, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightRepays: logs[%d]: unexpected decoded type for id: %T", i, vals[1])
		}
		units, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightRepays: logs[%d]: unexpected decoded type for units: %T", i, vals[2])
		}
		onBehalf, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightRepays: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[3])
		}
		payer, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightRepays: logs[%d]: unexpected decoded type for payer: %T", i, vals[4])
		}
		events = append(events, *NewMidnightRepayEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, payer, units))
	}
	return events, nil
}

// ExtractMidnightWithdrawals pulls every Midnight Withdraw log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightWithdrawals(logs []core.Log) ([]MidnightWithdrawEvent, error) {
	var events []MidnightWithdrawEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightWithdrawEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightWithdrawEvent.TopicCount() {
			continue
		}

		vals, err := midnightWithdrawEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		id, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: unexpected decoded type for id: %T", i, vals[1])
		}
		units, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: unexpected decoded type for units: %T", i, vals[2])
		}
		onBehalf, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[3])
		}
		receiver, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: unexpected decoded type for receiver: %T", i, vals[4])
		}
		pendingFeeDecrease, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightWithdrawals: logs[%d]: unexpected decoded type for pendingFeeDecrease: %T", i, vals[5])
		}
		events = append(events, *NewMidnightWithdrawEvent(log.Address, types.NewHashFromBytes(id), caller, onBehalf, receiver, units, pendingFeeDecrease))
	}
	return events, nil
}

// ExtractMidnightCollateralSupplies pulls every Midnight SupplyCollateral log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightCollateralSupplies(logs []core.Log) ([]MidnightCollateralEvent, error) {
	var events []MidnightCollateralEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightSupplyCollateralEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightSupplyCollateralEvent.TopicCount() {
			continue
		}

		vals, err := midnightSupplyCollateralEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralSupplies: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralSupplies: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		id, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralSupplies: logs[%d]: unexpected decoded type for id: %T", i, vals[1])
		}
		collateral, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralSupplies: logs[%d]: unexpected decoded type for collateral: %T", i, vals[2])
		}
		assets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralSupplies: logs[%d]: unexpected decoded type for assets: %T", i, vals[3])
		}
		onBehalf, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralSupplies: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[4])
		}
		events = append(events, *NewMidnightCollateralEvent(log.Address, types.NewHashFromBytes(id), caller, collateral, onBehalf, nil, assets))
	}
	return events, nil
}

// ExtractMidnightCollateralWithdrawals pulls every Midnight WithdrawCollateral log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightCollateralWithdrawals(logs []core.Log) ([]MidnightCollateralEvent, error) {
	var events []MidnightCollateralEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightWithdrawCollateralEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightWithdrawCollateralEvent.TopicCount() {
			continue
		}

		vals, err := midnightWithdrawCollateralEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		id, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: unexpected decoded type for id: %T", i, vals[1])
		}
		collateral, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: unexpected decoded type for collateral: %T", i, vals[2])
		}
		assets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: unexpected decoded type for assets: %T", i, vals[3])
		}
		onBehalf, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[4])
		}
		receiver, ok := vals[5].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightCollateralWithdrawals: logs[%d]: unexpected decoded type for receiver: %T", i, vals[5])
		}
		events = append(events, *NewMidnightCollateralEvent(log.Address, types.NewHashFromBytes(id), caller, collateral, onBehalf, receiver, assets))
	}
	return events, nil
}

// ExtractMidnightAuthorizations pulls every Midnight SetIsAuthorized log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightAuthorizations(logs []core.Log) ([]MidnightSetIsAuthorizedEvent, error) {
	var events []MidnightSetIsAuthorizedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightSetIsAuthorizedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightSetIsAuthorizedEvent.TopicCount() {
			continue
		}

		vals, err := midnightSetIsAuthorizedEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightAuthorizations: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightAuthorizations: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		authorized, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightAuthorizations: logs[%d]: unexpected decoded type for authorized: %T", i, vals[1])
		}
		newIsAuthorized, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightAuthorizations: logs[%d]: unexpected decoded type for newIsAuthorized: %T", i, vals[2])
		}
		onBehalf, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightAuthorizations: logs[%d]: unexpected decoded type for onBehalf: %T", i, vals[3])
		}
		events = append(events, *NewMidnightSetIsAuthorizedEvent(log.Address, caller, authorized, onBehalf, newIsAuthorized))
	}
	return events, nil
}

// ExtractMidnightPositionUpdates pulls every Midnight UpdatePosition log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightPositionUpdates(logs []core.Log) ([]MidnightUpdatePositionEvent, error) {
	var events []MidnightUpdatePositionEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightUpdatePositionEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightUpdatePositionEvent.TopicCount() {
			continue
		}

		vals, err := midnightUpdatePositionEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightPositionUpdates: logs[%d]: %w", i, err)
		}
		id, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightPositionUpdates: logs[%d]: unexpected decoded type for id: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightPositionUpdates: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		creditDecrease, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightPositionUpdates: logs[%d]: unexpected decoded type for creditDecrease: %T", i, vals[2])
		}
		pendingFeeDecrease, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightPositionUpdates: logs[%d]: unexpected decoded type for pendingFeeDecrease: %T", i, vals[3])
		}
		accruedFee, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightPositionUpdates: logs[%d]: unexpected decoded type for accruedFee: %T", i, vals[4])
		}
		events = append(events, *NewMidnightUpdatePositionEvent(log.Address, types.NewHashFromBytes(id), user, creditDecrease, pendingFeeDecrease, accruedFee))
	}
	return events, nil
}

// ExtractMidnightTakes pulls every Midnight Take log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightTakes(logs []core.Log) ([]MidnightTakeEvent, error) {
	var events []MidnightTakeEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightTakeEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightTakeEvent.TopicCount() {
			continue
		}

		vals, err := midnightTakeEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		offerHash, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for offerHash: %T", i, vals[1])
		}
		id, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for id: %T", i, vals[2])
		}
		offerIsBuy, ok := vals[3].(bool)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for offerIsBuy: %T", i, vals[3])
		}
		maker, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for maker: %T", i, vals[4])
		}
		group, ok := vals[5].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for group: %T", i, vals[5])
		}
		ratifier, ok := vals[6].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for ratifier: %T", i, vals[6])
		}
		ratifierData, ok := vals[7].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for ratifierData: %T", i, vals[7])
		}
		units, ok := vals[8].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for units: %T", i, vals[8])
		}
		taker, ok := vals[9].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for taker: %T", i, vals[9])
		}
		buyerAssets, ok := vals[10].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for buyerAssets: %T", i, vals[10])
		}
		sellerAssets, ok := vals[11].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for sellerAssets: %T", i, vals[11])
		}
		consumed, ok := vals[12].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for consumed: %T", i, vals[12])
		}
		buyerPendingFeeIncrease, ok := vals[13].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for buyerPendingFeeIncrease: %T", i, vals[13])
		}
		sellerPendingFeeDecrease, ok := vals[14].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for sellerPendingFeeDecrease: %T", i, vals[14])
		}
		totalUnitsDelta, ok := vals[15].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for totalUnitsDelta: %T", i, vals[15])
		}
		receiver, ok := vals[16].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for receiver: %T", i, vals[16])
		}
		payer, ok := vals[17].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightTakes: logs[%d]: unexpected decoded type for payer: %T", i, vals[17])
		}
		events = append(events, MidnightTakeEvent{
			Contract:                 log.Address,
			Caller:                   caller,
			OfferHash:                types.NewHashFromBytes(offerHash),
			ID:                       types.NewHashFromBytes(id),
			OfferIsBuy:               offerIsBuy,
			Maker:                    maker,
			Group:                    types.NewHashFromBytes(group),
			Ratifier:                 ratifier,
			RatifierData:             ratifierData,
			Units:                    units,
			Taker:                    taker,
			BuyerAssets:              buyerAssets,
			SellerAssets:             sellerAssets,
			Consumed:                 consumed,
			BuyerPendingFeeIncrease:  buyerPendingFeeIncrease,
			SellerPendingFeeDecrease: sellerPendingFeeDecrease,
			TotalUnitsDelta:          totalUnitsDelta,
			Receiver:                 receiver,
			Payer:                    payer,
		})
	}
	return events, nil
}

// ExtractMidnightLiquidations pulls every Midnight Liquidate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractMidnightLiquidations(logs []core.Log) ([]MidnightLiquidateEvent, error) {
	var events []MidnightLiquidateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !midnightLiquidateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != midnightLiquidateEvent.TopicCount() {
			continue
		}

		vals, err := midnightLiquidateEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		id, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for id: %T", i, vals[1])
		}
		collateral, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for collateral: %T", i, vals[2])
		}
		seizedAssets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for seizedAssets: %T", i, vals[3])
		}
		repaidUnits, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for repaidUnits: %T", i, vals[4])
		}
		borrower, ok := vals[5].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for borrower: %T", i, vals[5])
		}
		postMaturityMode, ok := vals[6].(bool)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for postMaturityMode: %T", i, vals[6])
		}
		receiver, ok := vals[7].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for receiver: %T", i, vals[7])
		}
		payer, ok := vals[8].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for payer: %T", i, vals[8])
		}
		badDebt, ok := vals[9].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for badDebt: %T", i, vals[9])
		}
		latestLossFactor, ok := vals[10].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for latestLossFactor: %T", i, vals[10])
		}
		latestContinuousFeeCredit, ok := vals[11].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: extractMidnightLiquidations: logs[%d]: unexpected decoded type for latestContinuousFeeCredit: %T", i, vals[11])
		}
		events = append(events, MidnightLiquidateEvent{
			Contract:                  log.Address,
			Caller:                    caller,
			ID:                        types.NewHashFromBytes(id),
			Collateral:                collateral,
			SeizedAssets:              seizedAssets,
			RepaidUnits:               repaidUnits,
			Borrower:                  borrower,
			PostMaturityMode:          postMaturityMode,
			Receiver:                  receiver,
			Payer:                     payer,
			BadDebt:                   badDebt,
			LatestLossFactor:          latestLossFactor,
			LatestContinuousFeeCredit: latestContinuousFeeCredit,
		})
	}
	return events, nil
}
