package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// UiPoolDataProviderRequest is the input of UiPoolDataProvider's parameterless getters on Contract.
type UiPoolDataProviderRequest struct {
	Contract *types.Address
}

func NewUiPoolDataProviderRequest(contract *types.Address) *UiPoolDataProviderRequest {
	return &UiPoolDataProviderRequest{
		Contract: contract,
	}
}

func (r *UiPoolDataProviderRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UiMarketRequest is the input of UiPoolDataProvider's per-market getters for the market of Provider on Contract.
type UiMarketRequest struct {
	Contract *types.Address
	Provider *types.Address
}

func NewUiMarketRequest(contract, provider *types.Address) *UiMarketRequest {
	return &UiMarketRequest{
		Contract: contract,
		Provider: provider,
	}
}

func (r *UiMarketRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Provider == nil {
		return fmt.Errorf("%w: provider is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UiUserReservesRequest is getUserReservesData(provider, user)'s input on Contract, and V3.8 reverts with Panic(0x32) for the zero user.
type UiUserReservesRequest struct {
	Contract *types.Address
	Provider *types.Address
	User     *types.Address
}

func NewUiUserReservesRequest(contract, provider, user *types.Address) *UiUserReservesRequest {
	return &UiUserReservesRequest{
		Contract: contract,
		Provider: provider,
		User:     user,
	}
}

func (r *UiUserReservesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Provider == nil {
		return fmt.Errorf("%w: provider is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UiAggregatedReserveData mirrors IUiPoolDataProviderV3.AggregatedReserveData, whose debt ceiling, siloed and isolation fields V3.8 zeroes but older deployments may fill.
type UiAggregatedReserveData struct {
	UnderlyingAsset                *types.Address
	Name                           string
	Symbol                         string
	Decimals                       *big.Int
	BaseLTVAsCollateral            *big.Int
	ReserveLiquidationThreshold    *big.Int
	ReserveLiquidationBonus        *big.Int
	ReserveFactor                  *big.Int
	UsageAsCollateralEnabled       bool
	BorrowingEnabled               bool
	IsActive                       bool
	IsFrozen                       bool
	LiquidityIndex                 *big.Int
	VariableBorrowIndex            *big.Int
	LiquidityRate                  *big.Int
	VariableBorrowRate             *big.Int
	LastUpdateTimestamp            uint64
	ATokenAddress                  *types.Address
	VariableDebtTokenAddress       *types.Address
	InterestRateStrategyAddress    *types.Address
	AvailableLiquidity             *big.Int
	TotalScaledVariableDebt        *big.Int
	PriceInMarketReferenceCurrency *big.Int
	PriceOracle                    *types.Address
	VariableRateSlope1             *big.Int
	VariableRateSlope2             *big.Int
	BaseVariableBorrowRate         *big.Int
	OptimalUsageRatio              *big.Int
	IsPaused                       bool
	IsSiloedBorrowing              bool
	AccruedToTreasury              *big.Int
	IsolationModeTotalDebt         *big.Int
	FlashLoanEnabled               bool
	DebtCeiling                    *big.Int
	DebtCeilingDecimals            *big.Int
	BorrowCap                      *big.Int
	SupplyCap                      *big.Int
	BorrowableInIsolation          bool
	VirtualUnderlyingBalance       *big.Int
	Deficit                        *big.Int
}

func NewUiAggregatedReserveData(
	underlyingAsset *types.Address,
	name string,
	symbol string,
	decimals *big.Int,
	baseLTVasCollateral *big.Int,
	reserveLiquidationThreshold *big.Int,
	reserveLiquidationBonus *big.Int,
	reserveFactor *big.Int,
	usageAsCollateralEnabled bool,
	borrowingEnabled bool,
	isActive bool,
	isFrozen bool,
	liquidityIndex *big.Int,
	variableBorrowIndex *big.Int,
	liquidityRate *big.Int,
	variableBorrowRate *big.Int,
	lastUpdateTimestamp uint64,
	aTokenAddress *types.Address,
	variableDebtTokenAddress *types.Address,
	interestRateStrategyAddress *types.Address,
	availableLiquidity *big.Int,
	totalScaledVariableDebt *big.Int,
	priceInMarketReferenceCurrency *big.Int,
	priceOracle *types.Address,
	variableRateSlope1 *big.Int,
	variableRateSlope2 *big.Int,
	baseVariableBorrowRate *big.Int,
	optimalUsageRatio *big.Int,
	isPaused bool,
	isSiloedBorrowing bool,
	accruedToTreasury *big.Int,
	isolationModeTotalDebt *big.Int,
	flashLoanEnabled bool,
	debtCeiling *big.Int,
	debtCeilingDecimals *big.Int,
	borrowCap *big.Int,
	supplyCap *big.Int,
	borrowableInIsolation bool,
	virtualUnderlyingBalance *big.Int,
	deficit *big.Int,
) *UiAggregatedReserveData {
	return &UiAggregatedReserveData{
		UnderlyingAsset:                underlyingAsset,
		Name:                           name,
		Symbol:                         symbol,
		Decimals:                       decimals,
		BaseLTVAsCollateral:            baseLTVasCollateral,
		ReserveLiquidationThreshold:    reserveLiquidationThreshold,
		ReserveLiquidationBonus:        reserveLiquidationBonus,
		ReserveFactor:                  reserveFactor,
		UsageAsCollateralEnabled:       usageAsCollateralEnabled,
		BorrowingEnabled:               borrowingEnabled,
		IsActive:                       isActive,
		IsFrozen:                       isFrozen,
		LiquidityIndex:                 liquidityIndex,
		VariableBorrowIndex:            variableBorrowIndex,
		LiquidityRate:                  liquidityRate,
		VariableBorrowRate:             variableBorrowRate,
		LastUpdateTimestamp:            lastUpdateTimestamp,
		ATokenAddress:                  aTokenAddress,
		VariableDebtTokenAddress:       variableDebtTokenAddress,
		InterestRateStrategyAddress:    interestRateStrategyAddress,
		AvailableLiquidity:             availableLiquidity,
		TotalScaledVariableDebt:        totalScaledVariableDebt,
		PriceInMarketReferenceCurrency: priceInMarketReferenceCurrency,
		PriceOracle:                    priceOracle,
		VariableRateSlope1:             variableRateSlope1,
		VariableRateSlope2:             variableRateSlope2,
		BaseVariableBorrowRate:         baseVariableBorrowRate,
		OptimalUsageRatio:              optimalUsageRatio,
		IsPaused:                       isPaused,
		IsSiloedBorrowing:              isSiloedBorrowing,
		AccruedToTreasury:              accruedToTreasury,
		IsolationModeTotalDebt:         isolationModeTotalDebt,
		FlashLoanEnabled:               flashLoanEnabled,
		DebtCeiling:                    debtCeiling,
		DebtCeilingDecimals:            debtCeilingDecimals,
		BorrowCap:                      borrowCap,
		SupplyCap:                      supplyCap,
		BorrowableInIsolation:          borrowableInIsolation,
		VirtualUnderlyingBalance:       virtualUnderlyingBalance,
		Deficit:                        deficit,
	}
}

// UiBaseCurrencyInfo mirrors IUiPoolDataProviderV3.BaseCurrencyInfo: reserve prices are in MarketReferenceCurrencyUnit, the native price has NetworkBaseTokenPriceDecimals.
type UiBaseCurrencyInfo struct {
	MarketReferenceCurrencyUnit       *big.Int
	MarketReferenceCurrencyPriceInUsd *big.Int
	NetworkBaseTokenPriceInUsd        *big.Int
	NetworkBaseTokenPriceDecimals     uint8
}

func NewUiBaseCurrencyInfo(marketReferenceCurrencyUnit, marketReferenceCurrencyPriceInUsd, networkBaseTokenPriceInUsd *big.Int, networkBaseTokenPriceDecimals uint8) *UiBaseCurrencyInfo {
	return &UiBaseCurrencyInfo{
		MarketReferenceCurrencyUnit:       marketReferenceCurrencyUnit,
		MarketReferenceCurrencyPriceInUsd: marketReferenceCurrencyPriceInUsd,
		NetworkBaseTokenPriceInUsd:        networkBaseTokenPriceInUsd,
		NetworkBaseTokenPriceDecimals:     networkBaseTokenPriceDecimals,
	}
}

// UiReservesData is getReservesData's reply: one entry per getReservesList asset, in list order.
type UiReservesData struct {
	Reserves     []UiAggregatedReserveData
	BaseCurrency UiBaseCurrencyInfo
}

func NewUiReservesData(reserves []UiAggregatedReserveData, baseCurrency UiBaseCurrencyInfo) *UiReservesData {
	return &UiReservesData{
		Reserves:     reserves,
		BaseCurrency: baseCurrency,
	}
}

// UiUserReserveData mirrors IUiPoolDataProviderV3.UserReserveData, whose collateral and borrow bits are read at the getReservesList index, not the reserve id.
// When a dropped reserve shifts the list, ScaledVariableDebt is 0 for a real debt, so read positions by reserve id from the Pool and debt tokens.
type UiUserReserveData struct {
	UnderlyingAsset                *types.Address
	ScaledATokenBalance            *big.Int
	UsageAsCollateralEnabledOnUser bool
	ScaledVariableDebt             *big.Int
}

func NewUiUserReserveData(underlyingAsset *types.Address, scaledATokenBalance *big.Int, usageAsCollateralEnabledOnUser bool, scaledVariableDebt *big.Int) *UiUserReserveData {
	return &UiUserReserveData{
		UnderlyingAsset:                underlyingAsset,
		ScaledATokenBalance:            scaledATokenBalance,
		UsageAsCollateralEnabledOnUser: usageAsCollateralEnabledOnUser,
		ScaledVariableDebt:             scaledVariableDebt,
	}
}

// UiUserReservesData is getUserReservesData's reply: the user's reserves in getReservesList order and its eMode category.
type UiUserReservesData struct {
	Reserves      []UiUserReserveData
	EModeCategory uint8
}

func NewUiUserReservesData(reserves []UiUserReserveData, eModeCategory uint8) *UiUserReservesData {
	return &UiUserReservesData{
		Reserves:      reserves,
		EModeCategory: eModeCategory,
	}
}

// EModeCategory mirrors DataTypes.EModeCategory, with ltv, threshold and bonus in basis points.
type EModeCategory struct {
	LTV                  uint16
	LiquidationThreshold uint16
	LiquidationBonus     uint16
	CollateralBitmap     *EModeBitmap
	Isolated             bool
	Label                string
	BorrowableBitmap     *EModeBitmap
	LtvzeroBitmap        *EModeBitmap
}

func NewEModeCategory(ltv, liquidationThreshold, liquidationBonus uint16, collateralBitmap *EModeBitmap, isolated bool, label string, borrowableBitmap, ltvzeroBitmap *EModeBitmap) *EModeCategory {
	return &EModeCategory{
		LTV:                  ltv,
		LiquidationThreshold: liquidationThreshold,
		LiquidationBonus:     liquidationBonus,
		CollateralBitmap:     collateralBitmap,
		Isolated:             isolated,
		Label:                label,
		BorrowableBitmap:     borrowableBitmap,
		LtvzeroBitmap:        ltvzeroBitmap,
	}
}

// UiEMode mirrors IUiPoolDataProviderV3.Emode, one configured category from getEModes.
type UiEMode struct {
	ID    uint8
	EMode EModeCategory
}

func NewUiEMode(id uint8, eMode EModeCategory) *UiEMode {
	return &UiEMode{
		ID:    id,
		EMode: eMode,
	}
}
