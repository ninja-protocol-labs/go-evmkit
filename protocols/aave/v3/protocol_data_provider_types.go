package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// DataProviderRequest is the input of ProtocolDataProvider's parameterless getters on Contract.
type DataProviderRequest struct {
	Contract *types.Address
}

func NewDataProviderRequest(contract *types.Address) *DataProviderRequest {
	return &DataProviderRequest{
		Contract: contract,
	}
}

func (r *DataProviderRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DataProviderAssetRequest is the input of ProtocolDataProvider's per-reserve getters for Asset on Contract.
type DataProviderAssetRequest struct {
	Contract *types.Address
	Asset    *types.Address
}

func NewDataProviderAssetRequest(contract, asset *types.Address) *DataProviderAssetRequest {
	return &DataProviderAssetRequest{
		Contract: contract,
		Asset:    asset,
	}
}

func (r *DataProviderAssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetUserReserveDataRequest is getUserReserveData(asset, user)'s input on Contract.
type GetUserReserveDataRequest struct {
	Contract *types.Address
	Asset    *types.Address
	User     *types.Address
}

func NewGetUserReserveDataRequest(contract, asset, user *types.Address) *GetUserReserveDataRequest {
	return &GetUserReserveDataRequest{
		Contract: contract,
		Asset:    asset,
		User:     user,
	}
}

func (r *GetUserReserveDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// TokenData is one entry of getAllReservesTokens or getAllATokens.
type TokenData struct {
	Symbol       string
	TokenAddress *types.Address
}

func NewTokenData(symbol string, tokenAddress *types.Address) *TokenData {
	return &TokenData{
		Symbol:       symbol,
		TokenAddress: tokenAddress,
	}
}

// ReserveConfigurationData is getReserveConfigurationData's result with LTV, threshold, bonus and reserve factor in bps, and StableBorrowRateEnabled false since v3.2.
type ReserveConfigurationData struct {
	Decimals                 *big.Int
	LTV                      *big.Int
	LiquidationThreshold     *big.Int
	LiquidationBonus         *big.Int
	ReserveFactor            *big.Int
	UsageAsCollateralEnabled bool
	BorrowingEnabled         bool
	StableBorrowRateEnabled  bool
	IsActive                 bool
	IsFrozen                 bool
}

func NewReserveConfigurationData(decimals, ltv, liquidationThreshold, liquidationBonus, reserveFactor *big.Int, usageAsCollateralEnabled, borrowingEnabled, stableBorrowRateEnabled, isActive, isFrozen bool) *ReserveConfigurationData {
	return &ReserveConfigurationData{
		Decimals:                 decimals,
		LTV:                      ltv,
		LiquidationThreshold:     liquidationThreshold,
		LiquidationBonus:         liquidationBonus,
		ReserveFactor:            reserveFactor,
		UsageAsCollateralEnabled: usageAsCollateralEnabled,
		BorrowingEnabled:         borrowingEnabled,
		StableBorrowRateEnabled:  stableBorrowRateEnabled,
		IsActive:                 isActive,
		IsFrozen:                 isFrozen,
	}
}

// ReserveCaps is getReserveCaps's result in whole tokens, where 0 means no cap.
type ReserveCaps struct {
	BorrowCap *big.Int
	SupplyCap *big.Int
}

func NewReserveCaps(borrowCap, supplyCap *big.Int) *ReserveCaps {
	return &ReserveCaps{
		BorrowCap: borrowCap,
		SupplyCap: supplyCap,
	}
}

// ProtocolReserveData is the ProtocolDataProvider's getReserveData result with rates and indexes in RAY, and Unbacked and the stable fields 0 since v3.2-v3.4.
type ProtocolReserveData struct {
	Unbacked                *big.Int
	AccruedToTreasuryScaled *big.Int
	TotalAToken             *big.Int
	TotalStableDebt         *big.Int
	TotalVariableDebt       *big.Int
	LiquidityRate           *big.Int
	VariableBorrowRate      *big.Int
	StableBorrowRate        *big.Int
	AverageStableBorrowRate *big.Int
	LiquidityIndex          *big.Int
	VariableBorrowIndex     *big.Int
	LastUpdateTimestamp     uint64
}

func NewProtocolReserveData(unbacked, accruedToTreasuryScaled, totalAToken, totalStableDebt, totalVariableDebt, liquidityRate, variableBorrowRate, stableBorrowRate, averageStableBorrowRate, liquidityIndex, variableBorrowIndex *big.Int, lastUpdateTimestamp uint64) *ProtocolReserveData {
	return &ProtocolReserveData{
		Unbacked:                unbacked,
		AccruedToTreasuryScaled: accruedToTreasuryScaled,
		TotalAToken:             totalAToken,
		TotalStableDebt:         totalStableDebt,
		TotalVariableDebt:       totalVariableDebt,
		LiquidityRate:           liquidityRate,
		VariableBorrowRate:      variableBorrowRate,
		StableBorrowRate:        stableBorrowRate,
		AverageStableBorrowRate: averageStableBorrowRate,
		LiquidityIndex:          liquidityIndex,
		VariableBorrowIndex:     variableBorrowIndex,
		LastUpdateTimestamp:     lastUpdateTimestamp,
	}
}

// UserReserveData is getUserReserveData's result with balances in token units, LiquidityRate in RAY, and the stable fields 0 since v3.2.
type UserReserveData struct {
	CurrentATokenBalance     *big.Int
	CurrentStableDebt        *big.Int
	CurrentVariableDebt      *big.Int
	PrincipalStableDebt      *big.Int
	ScaledVariableDebt       *big.Int
	StableBorrowRate         *big.Int
	LiquidityRate            *big.Int
	StableRateLastUpdated    uint64
	UsageAsCollateralEnabled bool
}

func NewUserReserveData(currentATokenBalance, currentStableDebt, currentVariableDebt, principalStableDebt, scaledVariableDebt, stableBorrowRate, liquidityRate *big.Int, stableRateLastUpdated uint64, usageAsCollateralEnabled bool) *UserReserveData {
	return &UserReserveData{
		CurrentATokenBalance:     currentATokenBalance,
		CurrentStableDebt:        currentStableDebt,
		CurrentVariableDebt:      currentVariableDebt,
		PrincipalStableDebt:      principalStableDebt,
		ScaledVariableDebt:       scaledVariableDebt,
		StableBorrowRate:         stableBorrowRate,
		LiquidityRate:            liquidityRate,
		StableRateLastUpdated:    stableRateLastUpdated,
		UsageAsCollateralEnabled: usageAsCollateralEnabled,
	}
}

// ReserveTokensAddresses is getReserveTokensAddresses's result, where StableDebtTokenAddress is the zero address since v3.2.
type ReserveTokensAddresses struct {
	ATokenAddress            *types.Address
	StableDebtTokenAddress   *types.Address
	VariableDebtTokenAddress *types.Address
}

func NewReserveTokensAddresses(aTokenAddress, stableDebtTokenAddress, variableDebtTokenAddress *types.Address) *ReserveTokensAddresses {
	return &ReserveTokensAddresses{
		ATokenAddress:            aTokenAddress,
		StableDebtTokenAddress:   stableDebtTokenAddress,
		VariableDebtTokenAddress: variableDebtTokenAddress,
	}
}
