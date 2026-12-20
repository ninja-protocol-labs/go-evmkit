package v3

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Tuples from IUiPoolDataProviderV3 as of aave-v3-origin V3.8.
var (
	uiAggregatedReserveDataTuple = abi.Tuple(
		abi.Address,
		abi.String,
		abi.String,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Bool,
		abi.Bool,
		abi.Bool,
		abi.Bool,
		abi.Uint128,
		abi.Uint128,
		abi.Uint128,
		abi.Uint128,
		abi.Uint40,
		abi.Address,
		abi.Address,
		abi.Address,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Address,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Bool,
		abi.Bool,
		abi.Uint128,
		abi.Uint128,
		abi.Bool,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Uint256,
		abi.Bool,
		abi.Uint128,
		abi.Uint128,
	)
	uiBaseCurrencyInfoTuple = abi.Tuple(abi.Uint256, abi.Int256, abi.Int256, abi.Uint8)
	uiUserReserveDataTuple  = abi.Tuple(abi.Address, abi.Uint256, abi.Bool, abi.Uint256)
	uiEModeTuple            = abi.Tuple(abi.Uint8, abi.Tuple(abi.Uint16, abi.Uint16, abi.Uint16, abi.Uint128, abi.Bool, abi.String, abi.Uint128, abi.Uint128))
)

// Function signatures from IUiPoolDataProviderV3 as of aave-v3-origin V3.8.
var (
	uiGetReservesListFn                                  = abi.NewFunction("getReservesList", abi.NewTypes(abi.Address), abi.NewTypes(abi.Slice(abi.Address)))
	uiGetReservesDataFn                                  = abi.NewFunction("getReservesData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Slice(uiAggregatedReserveDataTuple), uiBaseCurrencyInfoTuple))
	uiGetUserReservesDataFn                              = abi.NewFunction("getUserReservesData", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Slice(uiUserReserveDataTuple), abi.Uint8))
	uiGetEModesFn                                        = abi.NewFunction("getEModes", abi.NewTypes(abi.Address), abi.NewTypes(abi.Slice(uiEModeTuple)))
	uiNetworkBaseTokenPriceInUsdProxyAggregatorFn        = abi.NewFunction("networkBaseTokenPriceInUsdProxyAggregator", nil, abi.NewTypes(abi.Address))
	uiMarketReferenceCurrencyPriceInUsdProxyAggregatorFn = abi.NewFunction("marketReferenceCurrencyPriceInUsdProxyAggregator", nil, abi.NewTypes(abi.Address))
)

// EncodeUiGetReservesList returns the calldata for getReservesList(provider).
func EncodeUiGetReservesList(provider *types.Address) ([]byte, error) {
	data, err := uiGetReservesListFn.EncodeCall(provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeUiGetReservesList: %w", err)
	}
	return data, nil
}

// DecodeUiGetReservesList decodes the return data of getReservesList(provider), rejecting a non-canonical reply or more than MaxReservesCount entries.
func DecodeUiGetReservesList(data []byte) ([]*types.Address, error) {
	if len(data) < 64 {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesList: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(32)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesList: array offset %s, want 32", offset)
	}
	if n := new(big.Int).SetBytes(data[32:64]); ops.BigGt(n, big.NewInt(MaxReservesCount)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesList: %s entries, more than the %d reserves a market can list", n, MaxReservesCount)
	}
	elems, err := uiGetReservesListFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesList: %w", err)
	}
	if again, err := uiGetReservesListFn.EncodeReturn(elems); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesList: reply of %d bytes is not the canonical encoding of its %d entries", len(data), len(elems))
	}
	assets := make([]*types.Address, len(elems))
	for i, e := range elems {
		asset, ok := e.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesList: assets[%d]: unexpected decoded type: %T", i, e)
		}
		assets[i] = asset
	}
	return assets, nil
}

// EncodeUiGetReservesData returns the calldata for getReservesData(provider).
func EncodeUiGetReservesData(provider *types.Address) ([]byte, error) {
	data, err := uiGetReservesDataFn.EncodeCall(provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeUiGetReservesData: %w", err)
	}
	return data, nil
}

// DecodeUiGetReservesData decodes the return data of getReservesData(provider) in the V3.8 layout, and older layouts fail the canonical re-encoding check.
func DecodeUiGetReservesData(data []byte) (*UiReservesData, error) {
	if len(data) < 192 {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: %d bytes, want at least 192", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(160)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: array offset %s, want 160", offset)
	}
	if n := new(big.Int).SetBytes(data[160:192]); ops.BigGt(n, big.NewInt(MaxReservesCount)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: %s entries, more than the %d reserves a market can list", n, MaxReservesCount)
	}
	vals, err := uiGetReservesDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reply of %d bytes is not the V3.8 layout: %w", len(data), err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: expected 2 return values, got %d", len(vals))
	}
	if again, err := uiGetReservesDataFn.EncodeReturn(vals...); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reply of %d bytes is not the canonical V3.8 encoding", len(data))
	}
	elems, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: unexpected decoded type for reserves: %T", vals[0])
	}
	reserves := make([]UiAggregatedReserveData, len(elems))
	for i, e := range elems {
		f, ok := e.([]any)
		if !ok || len(f) != 40 {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type: %T", i, e)
		}
		underlyingAsset, ok := f[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for underlyingAsset: %T", i, f[0])
		}
		name, ok := f[1].(string)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for name: %T", i, f[1])
		}
		symbol, ok := f[2].(string)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for symbol: %T", i, f[2])
		}
		decimals, ok := f[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for decimals: %T", i, f[3])
		}
		baseLTVasCollateral, ok := f[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for baseLTVasCollateral: %T", i, f[4])
		}
		reserveLiquidationThreshold, ok := f[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for reserveLiquidationThreshold: %T", i, f[5])
		}
		reserveLiquidationBonus, ok := f[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for reserveLiquidationBonus: %T", i, f[6])
		}
		reserveFactor, ok := f[7].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for reserveFactor: %T", i, f[7])
		}
		usageAsCollateralEnabled, ok := f[8].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for usageAsCollateralEnabled: %T", i, f[8])
		}
		borrowingEnabled, ok := f[9].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for borrowingEnabled: %T", i, f[9])
		}
		isActive, ok := f[10].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for isActive: %T", i, f[10])
		}
		isFrozen, ok := f[11].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for isFrozen: %T", i, f[11])
		}
		liquidityIndex, ok := f[12].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for liquidityIndex: %T", i, f[12])
		}
		variableBorrowIndex, ok := f[13].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for variableBorrowIndex: %T", i, f[13])
		}
		liquidityRate, ok := f[14].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for liquidityRate: %T", i, f[14])
		}
		variableBorrowRate, ok := f[15].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for variableBorrowRate: %T", i, f[15])
		}
		lastUpdateTimestamp, ok := f[16].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for lastUpdateTimestamp: %T", i, f[16])
		}
		aTokenAddress, ok := f[17].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for aTokenAddress: %T", i, f[17])
		}
		variableDebtTokenAddress, ok := f[18].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for variableDebtTokenAddress: %T", i, f[18])
		}
		interestRateStrategyAddress, ok := f[19].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for interestRateStrategyAddress: %T", i, f[19])
		}
		availableLiquidity, ok := f[20].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for availableLiquidity: %T", i, f[20])
		}
		totalScaledVariableDebt, ok := f[21].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for totalScaledVariableDebt: %T", i, f[21])
		}
		priceInMarketReferenceCurrency, ok := f[22].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for priceInMarketReferenceCurrency: %T", i, f[22])
		}
		priceOracle, ok := f[23].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for priceOracle: %T", i, f[23])
		}
		variableRateSlope1, ok := f[24].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for variableRateSlope1: %T", i, f[24])
		}
		variableRateSlope2, ok := f[25].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for variableRateSlope2: %T", i, f[25])
		}
		baseVariableBorrowRate, ok := f[26].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for baseVariableBorrowRate: %T", i, f[26])
		}
		optimalUsageRatio, ok := f[27].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for optimalUsageRatio: %T", i, f[27])
		}
		isPaused, ok := f[28].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for isPaused: %T", i, f[28])
		}
		isSiloedBorrowing, ok := f[29].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for isSiloedBorrowing: %T", i, f[29])
		}
		accruedToTreasury, ok := f[30].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for accruedToTreasury: %T", i, f[30])
		}
		isolationModeTotalDebt, ok := f[31].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for isolationModeTotalDebt: %T", i, f[31])
		}
		flashLoanEnabled, ok := f[32].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for flashLoanEnabled: %T", i, f[32])
		}
		debtCeiling, ok := f[33].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for debtCeiling: %T", i, f[33])
		}
		debtCeilingDecimals, ok := f[34].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for debtCeilingDecimals: %T", i, f[34])
		}
		borrowCap, ok := f[35].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for borrowCap: %T", i, f[35])
		}
		supplyCap, ok := f[36].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for supplyCap: %T", i, f[36])
		}
		borrowableInIsolation, ok := f[37].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for borrowableInIsolation: %T", i, f[37])
		}
		virtualUnderlyingBalance, ok := f[38].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for virtualUnderlyingBalance: %T", i, f[38])
		}
		deficit, ok := f[39].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: reserves[%d]: unexpected decoded type for deficit: %T", i, f[39])
		}
		reserves[i] = *NewUiAggregatedReserveData(
			underlyingAsset,
			name,
			symbol,
			decimals,
			baseLTVasCollateral,
			reserveLiquidationThreshold,
			reserveLiquidationBonus,
			reserveFactor,
			usageAsCollateralEnabled,
			borrowingEnabled,
			isActive,
			isFrozen,
			liquidityIndex,
			variableBorrowIndex,
			liquidityRate,
			variableBorrowRate,
			lastUpdateTimestamp.Uint64(),
			aTokenAddress,
			variableDebtTokenAddress,
			interestRateStrategyAddress,
			availableLiquidity,
			totalScaledVariableDebt,
			priceInMarketReferenceCurrency,
			priceOracle,
			variableRateSlope1,
			variableRateSlope2,
			baseVariableBorrowRate,
			optimalUsageRatio,
			isPaused,
			isSiloedBorrowing,
			accruedToTreasury,
			isolationModeTotalDebt,
			flashLoanEnabled,
			debtCeiling,
			debtCeilingDecimals,
			borrowCap,
			supplyCap,
			borrowableInIsolation,
			virtualUnderlyingBalance,
			deficit,
		)
	}
	base, ok := vals[1].([]any)
	if !ok || len(base) != 4 {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: unexpected decoded type for baseCurrencyInfo: %T", vals[1])
	}
	unit, ok := base[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: unexpected decoded type for marketReferenceCurrencyUnit: %T", base[0])
	}
	referencePrice, ok := base[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: unexpected decoded type for marketReferenceCurrencyPriceInUsd: %T", base[1])
	}
	nativePrice, ok := base[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: unexpected decoded type for networkBaseTokenPriceInUsd: %T", base[2])
	}
	nativeDecimals, ok := base[3].(uint8)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetReservesData: unexpected decoded type for networkBaseTokenPriceDecimals: %T", base[3])
	}
	return NewUiReservesData(reserves, *NewUiBaseCurrencyInfo(unit, referencePrice, nativePrice, nativeDecimals)), nil
}

// EncodeUiGetUserReservesData returns the calldata for getUserReservesData(provider, user).
func EncodeUiGetUserReservesData(provider, user *types.Address) ([]byte, error) {
	data, err := uiGetUserReservesDataFn.EncodeCall(provider, user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeUiGetUserReservesData: %w", err)
	}
	return data, nil
}

// DecodeUiGetUserReservesData decodes the return data of getUserReservesData in the V3.8 layout, and older layouts fail the canonical re-encoding check.
func DecodeUiGetUserReservesData(data []byte) (*UiUserReservesData, error) {
	if len(data) < 96 {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: %d bytes, want at least 96", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(64)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: array offset %s, want 64", offset)
	}
	if n := new(big.Int).SetBytes(data[64:96]); ops.BigGt(n, big.NewInt(MaxReservesCount)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: %s entries, more than the %d reserves a market can list", n, MaxReservesCount)
	}
	vals, err := uiGetUserReservesDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reply of %d bytes is not the V3.8 layout: %w", len(data), err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: expected 2 return values, got %d", len(vals))
	}
	if again, err := uiGetUserReservesDataFn.EncodeReturn(vals...); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reply of %d bytes is not the canonical V3.8 encoding", len(data))
	}
	elems, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: unexpected decoded type for reserves: %T", vals[0])
	}
	reserves := make([]UiUserReserveData, len(elems))
	for i, e := range elems {
		f, ok := e.([]any)
		if !ok || len(f) != 4 {
			return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reserves[%d]: unexpected decoded type: %T", i, e)
		}
		underlyingAsset, ok := f[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reserves[%d]: unexpected decoded type for underlyingAsset: %T", i, f[0])
		}
		scaledATokenBalance, ok := f[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reserves[%d]: unexpected decoded type for scaledATokenBalance: %T", i, f[1])
		}
		usageAsCollateralEnabledOnUser, ok := f[2].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reserves[%d]: unexpected decoded type for usageAsCollateralEnabledOnUser: %T", i, f[2])
		}
		scaledVariableDebt, ok := f[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: reserves[%d]: unexpected decoded type for scaledVariableDebt: %T", i, f[3])
		}
		reserves[i] = *NewUiUserReserveData(underlyingAsset, scaledATokenBalance, usageAsCollateralEnabledOnUser, scaledVariableDebt)
	}
	category, ok := vals[1].(uint8)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeUiGetUserReservesData: unexpected decoded type for userEmodeCategoryId: %T", vals[1])
	}
	return NewUiUserReservesData(reserves, category), nil
}

// EncodeUiGetEModes returns the calldata for getEModes(provider).
func EncodeUiGetEModes(provider *types.Address) ([]byte, error) {
	data, err := uiGetEModesFn.EncodeCall(provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeUiGetEModes: %w", err)
	}
	return data, nil
}

// DecodeUiGetEModes decodes the return data of getEModes(provider), rejecting a non-canonical reply or more than 255 categories.
func DecodeUiGetEModes(data []byte) ([]UiEMode, error) {
	if len(data) < 64 {
		return nil, fmt.Errorf("aavev3: decodeUiGetEModes: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(32)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetEModes: array offset %s, want 32", offset)
	}
	if n := new(big.Int).SetBytes(data[32:64]); ops.BigGt(n, big.NewInt(255)) {
		return nil, fmt.Errorf("aavev3: decodeUiGetEModes: %s entries, more than the 255 categories a market can define", n)
	}
	elems, err := uiGetEModesFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUiGetEModes: %w", err)
	}
	if again, err := uiGetEModesFn.EncodeReturn(elems); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeUiGetEModes: reply of %d bytes is not the canonical encoding of its %d entries", len(data), len(elems))
	}
	modes := make([]UiEMode, len(elems))
	for i, e := range elems {
		pair, ok := e.([]any)
		if !ok || len(pair) != 2 {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type: %T", i, e)
		}
		id, ok := pair[0].(uint8)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for id: %T", i, pair[0])
		}
		f, ok := pair[1].([]any)
		if !ok || len(f) != 8 {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for eMode: %T", i, pair[1])
		}
		ltv, ok := f[0].(uint16)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for ltv: %T", i, f[0])
		}
		liquidationThreshold, ok := f[1].(uint16)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for liquidationThreshold: %T", i, f[1])
		}
		liquidationBonus, ok := f[2].(uint16)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for liquidationBonus: %T", i, f[2])
		}
		collateralBitmap, ok := f[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for collateralBitmap: %T", i, f[3])
		}
		isolated, ok := f[4].(bool)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for isolated: %T", i, f[4])
		}
		label, ok := f[5].(string)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for label: %T", i, f[5])
		}
		borrowableBitmap, ok := f[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for borrowableBitmap: %T", i, f[6])
		}
		ltvzeroBitmap, ok := f[7].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeUiGetEModes: eModes[%d]: unexpected decoded type for ltvzeroBitmap: %T", i, f[7])
		}
		modes[i] = *NewUiEMode(id, *NewEModeCategory(ltv, liquidationThreshold, liquidationBonus, NewEModeBitmap(collateralBitmap), isolated, label, NewEModeBitmap(borrowableBitmap), NewEModeBitmap(ltvzeroBitmap)))
	}
	return modes, nil
}

// EncodeUiNetworkBaseTokenPriceInUsdProxyAggregator returns the calldata for networkBaseTokenPriceInUsdProxyAggregator().
func EncodeUiNetworkBaseTokenPriceInUsdProxyAggregator() []byte {
	return uiNetworkBaseTokenPriceInUsdProxyAggregatorFn.SelectorBytes()
}

// DecodeUiNetworkBaseTokenPriceInUsdProxyAggregator decodes the return data of networkBaseTokenPriceInUsdProxyAggregator.
func DecodeUiNetworkBaseTokenPriceInUsdProxyAggregator(data []byte) (*types.Address, error) {
	out, err := uiNetworkBaseTokenPriceInUsdProxyAggregatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUiNetworkBaseTokenPriceInUsdProxyAggregator: %w", err)
	}
	return out, nil
}

// EncodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator returns the calldata for marketReferenceCurrencyPriceInUsdProxyAggregator().
func EncodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator() []byte {
	return uiMarketReferenceCurrencyPriceInUsdProxyAggregatorFn.SelectorBytes()
}

// DecodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator decodes the return data of marketReferenceCurrencyPriceInUsdProxyAggregator.
func DecodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator(data []byte) (*types.Address, error) {
	out, err := uiMarketReferenceCurrencyPriceInUsdProxyAggregatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", err)
	}
	return out, nil
}
