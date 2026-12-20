package v3

import (
	"bytes"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IPoolDataProvider, where ADDRESSES_PROVIDER shares addressesProviderFn with the Pool.
var (
	dpPoolFn                           = abi.NewFunction("POOL", nil, abi.NewTypes(abi.Address))
	dpGetAllReservesTokensFn           = abi.NewFunction("getAllReservesTokens", nil, abi.NewTypes(abi.Slice(abi.Tuple(abi.String, abi.Address))))
	dpGetAllATokensFn                  = abi.NewFunction("getAllATokens", nil, abi.NewTypes(abi.Slice(abi.Tuple(abi.String, abi.Address))))
	dpGetReserveConfigurationDataFn    = abi.NewFunction("getReserveConfigurationData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bool, abi.Bool, abi.Bool, abi.Bool, abi.Bool))
	dpGetReserveCapsFn                 = abi.NewFunction("getReserveCaps", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	dpGetPausedFn                      = abi.NewFunction("getPaused", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	dpGetSiloedBorrowingFn             = abi.NewFunction("getSiloedBorrowing", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	dpGetLiquidationProtocolFeeFn      = abi.NewFunction("getLiquidationProtocolFee", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	dpGetUnbackedMintCapFn             = abi.NewFunction("getUnbackedMintCap", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	dpGetDebtCeilingFn                 = abi.NewFunction("getDebtCeiling", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	dpGetDebtCeilingDecimalsFn         = abi.NewFunction("getDebtCeilingDecimals", nil, abi.NewTypes(abi.Uint256))
	dpGetReserveDataFn                 = abi.NewFunction("getReserveData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint40))
	dpGetATokenTotalSupplyFn           = abi.NewFunction("getATokenTotalSupply", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	dpGetTotalDebtFn                   = abi.NewFunction("getTotalDebt", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	dpGetUserReserveDataFn             = abi.NewFunction("getUserReserveData", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint40, abi.Bool))
	dpGetReserveTokensAddressesFn      = abi.NewFunction("getReserveTokensAddresses", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address, abi.Address, abi.Address))
	dpGetInterestRateStrategyAddressFn = abi.NewFunction("getInterestRateStrategyAddress", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	dpGetFlashLoanEnabledFn            = abi.NewFunction("getFlashLoanEnabled", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	dpGetIsVirtualAccActiveFn          = abi.NewFunction("getIsVirtualAccActive", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	dpGetVirtualUnderlyingBalanceFn    = abi.NewFunction("getVirtualUnderlyingBalance", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	dpGetReserveDeficitFn              = abi.NewFunction("getReserveDeficit", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
)

// EncodeProtocolPool returns the calldata for POOL().
func EncodeProtocolPool() []byte {
	return dpPoolFn.SelectorBytes()
}

// DecodeProtocolPool decodes the return data of POOL.
func DecodeProtocolPool(data []byte) (*types.Address, error) {
	out, err := dpPoolFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeProtocolPool: %w", err)
	}
	return out, nil
}

// EncodeGetAllReservesTokens returns the calldata for getAllReservesTokens().
func EncodeGetAllReservesTokens() []byte {
	return dpGetAllReservesTokensFn.SelectorBytes()
}

// DecodeGetAllReservesTokens decodes the return data of getAllReservesTokens, rejecting any reply that is not its canonical ABI encoding.
func DecodeGetAllReservesTokens(data []byte) ([]TokenData, error) {
	if len(data) < 64 {
		return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(32)) {
		return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: array offset %s, want 32", offset)
	}
	if n := new(big.Int).SetBytes(data[32:64]); ops.BigGt(n, big.NewInt(MaxReservesCount)) {
		return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: %s entries, more than the %d reserves a market can list", n, MaxReservesCount)
	}
	elems, err := dpGetAllReservesTokensFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: %w", err)
	}
	if again, err := dpGetAllReservesTokensFn.EncodeReturn(elems); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: reply of %d bytes is not the canonical encoding of its %d entries", len(data), len(elems))
	}
	tokens := make([]TokenData, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 2 {
			return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: tokens[%d]: unexpected decoded type: %T", i, e)
		}
		symbol, ok := fields[0].(string)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: tokens[%d]: unexpected decoded type for symbol: %T", i, fields[0])
		}
		token, ok := fields[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeGetAllReservesTokens: tokens[%d]: unexpected decoded type for tokenAddress: %T", i, fields[1])
		}
		tokens[i] = *NewTokenData(symbol, token)
	}
	return tokens, nil
}

// EncodeGetAllATokens returns the calldata for getAllATokens().
func EncodeGetAllATokens() []byte {
	return dpGetAllATokensFn.SelectorBytes()
}

// DecodeGetAllATokens decodes the return data of getAllATokens, rejecting any reply that is not its canonical ABI encoding.
func DecodeGetAllATokens(data []byte) ([]TokenData, error) {
	if len(data) < 64 {
		return nil, fmt.Errorf("aavev3: decodeGetAllATokens: %d bytes, want at least 64", len(data))
	}
	if offset := new(big.Int).SetBytes(data[:32]); !ops.BigEq(offset, big.NewInt(32)) {
		return nil, fmt.Errorf("aavev3: decodeGetAllATokens: array offset %s, want 32", offset)
	}
	if n := new(big.Int).SetBytes(data[32:64]); ops.BigGt(n, big.NewInt(MaxReservesCount)) {
		return nil, fmt.Errorf("aavev3: decodeGetAllATokens: %s entries, more than the %d reserves a market can list", n, MaxReservesCount)
	}
	elems, err := dpGetAllATokensFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetAllATokens: %w", err)
	}
	if again, err := dpGetAllATokensFn.EncodeReturn(elems); err != nil || !bytes.Equal(again, data) {
		return nil, fmt.Errorf("aavev3: decodeGetAllATokens: reply of %d bytes is not the canonical encoding of its %d entries", len(data), len(elems))
	}
	tokens := make([]TokenData, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 2 {
			return nil, fmt.Errorf("aavev3: decodeGetAllATokens: tokens[%d]: unexpected decoded type: %T", i, e)
		}
		symbol, ok := fields[0].(string)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeGetAllATokens: tokens[%d]: unexpected decoded type for symbol: %T", i, fields[0])
		}
		token, ok := fields[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: decodeGetAllATokens: tokens[%d]: unexpected decoded type for tokenAddress: %T", i, fields[1])
		}
		tokens[i] = *NewTokenData(symbol, token)
	}
	return tokens, nil
}

// EncodeGetReserveConfigurationData returns the calldata for getReserveConfigurationData(asset).
func EncodeGetReserveConfigurationData(asset *types.Address) ([]byte, error) {
	data, err := dpGetReserveConfigurationDataFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveConfigurationData: %w", err)
	}
	return data, nil
}

// DecodeGetReserveConfigurationData decodes the return data of getReserveConfigurationData.
func DecodeGetReserveConfigurationData(data []byte) (*ReserveConfigurationData, error) {
	vals, err := dpGetReserveConfigurationDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: %w", err)
	}
	if len(vals) != 10 {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: expected 10 return values, got %d", len(vals))
	}

	decimals, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for decimals: %T", vals[0])
	}
	ltv, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for ltv: %T", vals[1])
	}
	liquidationThreshold, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for liquidationThreshold: %T", vals[2])
	}
	liquidationBonus, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for liquidationBonus: %T", vals[3])
	}
	reserveFactor, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for reserveFactor: %T", vals[4])
	}
	usageAsCollateralEnabled, ok := vals[5].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for usageAsCollateralEnabled: %T", vals[5])
	}
	borrowingEnabled, ok := vals[6].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for borrowingEnabled: %T", vals[6])
	}
	stableBorrowRateEnabled, ok := vals[7].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for stableBorrowRateEnabled: %T", vals[7])
	}
	isActive, ok := vals[8].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for isActive: %T", vals[8])
	}
	isFrozen, ok := vals[9].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveConfigurationData: unexpected decoded type for isFrozen: %T", vals[9])
	}

	return NewReserveConfigurationData(decimals, ltv, liquidationThreshold, liquidationBonus, reserveFactor, usageAsCollateralEnabled, borrowingEnabled, stableBorrowRateEnabled, isActive, isFrozen), nil
}

// EncodeGetReserveCaps returns the calldata for getReserveCaps(asset).
func EncodeGetReserveCaps(asset *types.Address) ([]byte, error) {
	data, err := dpGetReserveCapsFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveCaps: %w", err)
	}
	return data, nil
}

// DecodeGetReserveCaps decodes the return data of getReserveCaps.
func DecodeGetReserveCaps(data []byte) (*ReserveCaps, error) {
	vals, err := dpGetReserveCapsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveCaps: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev3: decodeGetReserveCaps: expected 2 return values, got %d", len(vals))
	}

	borrowCap, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveCaps: unexpected decoded type for borrowCap: %T", vals[0])
	}
	supplyCap, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveCaps: unexpected decoded type for supplyCap: %T", vals[1])
	}

	return NewReserveCaps(borrowCap, supplyCap), nil
}

// EncodeGetPaused returns the calldata for getPaused(asset).
func EncodeGetPaused(asset *types.Address) ([]byte, error) {
	data, err := dpGetPausedFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetPaused: %w", err)
	}
	return data, nil
}

// DecodeGetPaused decodes the return data of getPaused.
func DecodeGetPaused(data []byte) (bool, error) {
	out, err := dpGetPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev3: decodeGetPaused: %w", err)
	}
	return out, nil
}

// EncodeGetSiloedBorrowing returns the calldata for getSiloedBorrowing(asset).
func EncodeGetSiloedBorrowing(asset *types.Address) ([]byte, error) {
	data, err := dpGetSiloedBorrowingFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetSiloedBorrowing: %w", err)
	}
	return data, nil
}

// DecodeGetSiloedBorrowing decodes the return data of getSiloedBorrowing.
func DecodeGetSiloedBorrowing(data []byte) (bool, error) {
	out, err := dpGetSiloedBorrowingFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev3: decodeGetSiloedBorrowing: %w", err)
	}
	return out, nil
}

// EncodeGetLiquidationProtocolFee returns the calldata for getLiquidationProtocolFee(asset).
func EncodeGetLiquidationProtocolFee(asset *types.Address) ([]byte, error) {
	data, err := dpGetLiquidationProtocolFeeFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetLiquidationProtocolFee: %w", err)
	}
	return data, nil
}

// DecodeGetLiquidationProtocolFee decodes the return data of getLiquidationProtocolFee.
func DecodeGetLiquidationProtocolFee(data []byte) (*big.Int, error) {
	out, err := dpGetLiquidationProtocolFeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetLiquidationProtocolFee: %w", err)
	}
	return out, nil
}

// EncodeGetUnbackedMintCap returns the calldata for getUnbackedMintCap(asset).
func EncodeGetUnbackedMintCap(asset *types.Address) ([]byte, error) {
	data, err := dpGetUnbackedMintCapFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetUnbackedMintCap: %w", err)
	}
	return data, nil
}

// DecodeGetUnbackedMintCap decodes the return data of getUnbackedMintCap.
func DecodeGetUnbackedMintCap(data []byte) (*big.Int, error) {
	out, err := dpGetUnbackedMintCapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetUnbackedMintCap: %w", err)
	}
	return out, nil
}

// EncodeGetDebtCeiling returns the calldata for getDebtCeiling(asset).
func EncodeGetDebtCeiling(asset *types.Address) ([]byte, error) {
	data, err := dpGetDebtCeilingFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetDebtCeiling: %w", err)
	}
	return data, nil
}

// DecodeGetDebtCeiling decodes the return data of getDebtCeiling.
func DecodeGetDebtCeiling(data []byte) (*big.Int, error) {
	out, err := dpGetDebtCeilingFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetDebtCeiling: %w", err)
	}
	return out, nil
}

// EncodeGetDebtCeilingDecimals returns the calldata for getDebtCeilingDecimals().
func EncodeGetDebtCeilingDecimals() []byte {
	return dpGetDebtCeilingDecimalsFn.SelectorBytes()
}

// DecodeGetDebtCeilingDecimals decodes the return data of getDebtCeilingDecimals.
func DecodeGetDebtCeilingDecimals(data []byte) (*big.Int, error) {
	out, err := dpGetDebtCeilingDecimalsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetDebtCeilingDecimals: %w", err)
	}
	return out, nil
}

// EncodeProtocolGetReserveData returns the calldata for getReserveData(asset).
func EncodeProtocolGetReserveData(asset *types.Address) ([]byte, error) {
	data, err := dpGetReserveDataFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeProtocolGetReserveData: %w", err)
	}
	return data, nil
}

// DecodeProtocolGetReserveData decodes the return data of getReserveData.
func DecodeProtocolGetReserveData(data []byte) (*ProtocolReserveData, error) {
	vals, err := dpGetReserveDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: %w", err)
	}
	if len(vals) != 12 {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: expected 12 return values, got %d", len(vals))
	}

	unbacked, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for unbacked: %T", vals[0])
	}
	accruedToTreasuryScaled, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for accruedToTreasuryScaled: %T", vals[1])
	}
	totalAToken, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for totalAToken: %T", vals[2])
	}
	totalStableDebt, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for totalStableDebt: %T", vals[3])
	}
	totalVariableDebt, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for totalVariableDebt: %T", vals[4])
	}
	liquidityRate, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for liquidityRate: %T", vals[5])
	}
	variableBorrowRate, ok := vals[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for variableBorrowRate: %T", vals[6])
	}
	stableBorrowRate, ok := vals[7].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for stableBorrowRate: %T", vals[7])
	}
	averageStableBorrowRate, ok := vals[8].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for averageStableBorrowRate: %T", vals[8])
	}
	liquidityIndex, ok := vals[9].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for liquidityIndex: %T", vals[9])
	}
	variableBorrowIndex, ok := vals[10].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for variableBorrowIndex: %T", vals[10])
	}
	lastUpdateTimestamp, ok := vals[11].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeProtocolGetReserveData: unexpected decoded type for lastUpdateTimestamp: %T", vals[11])
	}

	return NewProtocolReserveData(unbacked, accruedToTreasuryScaled, totalAToken, totalStableDebt, totalVariableDebt, liquidityRate, variableBorrowRate, stableBorrowRate, averageStableBorrowRate, liquidityIndex, variableBorrowIndex, lastUpdateTimestamp.Uint64()), nil
}

// EncodeGetATokenTotalSupply returns the calldata for getATokenTotalSupply(asset).
func EncodeGetATokenTotalSupply(asset *types.Address) ([]byte, error) {
	data, err := dpGetATokenTotalSupplyFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetATokenTotalSupply: %w", err)
	}
	return data, nil
}

// DecodeGetATokenTotalSupply decodes the return data of getATokenTotalSupply.
func DecodeGetATokenTotalSupply(data []byte) (*big.Int, error) {
	out, err := dpGetATokenTotalSupplyFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetATokenTotalSupply: %w", err)
	}
	return out, nil
}

// EncodeGetTotalDebt returns the calldata for getTotalDebt(asset).
func EncodeGetTotalDebt(asset *types.Address) ([]byte, error) {
	data, err := dpGetTotalDebtFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetTotalDebt: %w", err)
	}
	return data, nil
}

// DecodeGetTotalDebt decodes the return data of getTotalDebt.
func DecodeGetTotalDebt(data []byte) (*big.Int, error) {
	out, err := dpGetTotalDebtFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetTotalDebt: %w", err)
	}
	return out, nil
}

// EncodeGetUserReserveData returns the calldata for getUserReserveData(asset, user).
func EncodeGetUserReserveData(asset, user *types.Address) ([]byte, error) {
	data, err := dpGetUserReserveDataFn.EncodeCall(asset, user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetUserReserveData: %w", err)
	}
	return data, nil
}

// DecodeGetUserReserveData decodes the return data of getUserReserveData.
func DecodeGetUserReserveData(data []byte) (*UserReserveData, error) {
	vals, err := dpGetUserReserveDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: %w", err)
	}
	if len(vals) != 9 {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: expected 9 return values, got %d", len(vals))
	}

	currentATokenBalance, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for currentATokenBalance: %T", vals[0])
	}
	currentStableDebt, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for currentStableDebt: %T", vals[1])
	}
	currentVariableDebt, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for currentVariableDebt: %T", vals[2])
	}
	principalStableDebt, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for principalStableDebt: %T", vals[3])
	}
	scaledVariableDebt, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for scaledVariableDebt: %T", vals[4])
	}
	stableBorrowRate, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for stableBorrowRate: %T", vals[5])
	}
	liquidityRate, ok := vals[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for liquidityRate: %T", vals[6])
	}
	stableRateLastUpdated, ok := vals[7].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for stableRateLastUpdated: %T", vals[7])
	}
	usageAsCollateralEnabled, ok := vals[8].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetUserReserveData: unexpected decoded type for usageAsCollateralEnabled: %T", vals[8])
	}

	return NewUserReserveData(currentATokenBalance, currentStableDebt, currentVariableDebt, principalStableDebt, scaledVariableDebt, stableBorrowRate, liquidityRate, stableRateLastUpdated.Uint64(), usageAsCollateralEnabled), nil
}

// EncodeGetReserveTokensAddresses returns the calldata for getReserveTokensAddresses(asset).
func EncodeGetReserveTokensAddresses(asset *types.Address) ([]byte, error) {
	data, err := dpGetReserveTokensAddressesFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveTokensAddresses: %w", err)
	}
	return data, nil
}

// DecodeGetReserveTokensAddresses decodes the return data of getReserveTokensAddresses.
func DecodeGetReserveTokensAddresses(data []byte) (*ReserveTokensAddresses, error) {
	vals, err := dpGetReserveTokensAddressesFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveTokensAddresses: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("aavev3: decodeGetReserveTokensAddresses: expected 3 return values, got %d", len(vals))
	}

	aTokenAddress, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveTokensAddresses: unexpected decoded type for aTokenAddress: %T", vals[0])
	}
	stableDebtTokenAddress, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveTokensAddresses: unexpected decoded type for stableDebtTokenAddress: %T", vals[1])
	}
	variableDebtTokenAddress, ok := vals[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetReserveTokensAddresses: unexpected decoded type for variableDebtTokenAddress: %T", vals[2])
	}

	return NewReserveTokensAddresses(aTokenAddress, stableDebtTokenAddress, variableDebtTokenAddress), nil
}

// EncodeGetInterestRateStrategyAddress returns the calldata for getInterestRateStrategyAddress(asset).
func EncodeGetInterestRateStrategyAddress(asset *types.Address) ([]byte, error) {
	data, err := dpGetInterestRateStrategyAddressFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetInterestRateStrategyAddress: %w", err)
	}
	return data, nil
}

// DecodeGetInterestRateStrategyAddress decodes the return data of getInterestRateStrategyAddress.
func DecodeGetInterestRateStrategyAddress(data []byte) (*types.Address, error) {
	out, err := dpGetInterestRateStrategyAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetInterestRateStrategyAddress: %w", err)
	}
	return out, nil
}

// EncodeGetFlashLoanEnabled returns the calldata for getFlashLoanEnabled(asset).
func EncodeGetFlashLoanEnabled(asset *types.Address) ([]byte, error) {
	data, err := dpGetFlashLoanEnabledFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetFlashLoanEnabled: %w", err)
	}
	return data, nil
}

// DecodeGetFlashLoanEnabled decodes the return data of getFlashLoanEnabled.
func DecodeGetFlashLoanEnabled(data []byte) (bool, error) {
	out, err := dpGetFlashLoanEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev3: decodeGetFlashLoanEnabled: %w", err)
	}
	return out, nil
}

// EncodeGetIsVirtualAccActive returns the calldata for getIsVirtualAccActive(asset).
func EncodeGetIsVirtualAccActive(asset *types.Address) ([]byte, error) {
	data, err := dpGetIsVirtualAccActiveFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetIsVirtualAccActive: %w", err)
	}
	return data, nil
}

// DecodeGetIsVirtualAccActive decodes the return data of getIsVirtualAccActive.
func DecodeGetIsVirtualAccActive(data []byte) (bool, error) {
	out, err := dpGetIsVirtualAccActiveFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev3: decodeGetIsVirtualAccActive: %w", err)
	}
	return out, nil
}

// EncodeGetVirtualUnderlyingBalance returns the calldata for getVirtualUnderlyingBalance(asset).
func EncodeGetVirtualUnderlyingBalance(asset *types.Address) ([]byte, error) {
	data, err := dpGetVirtualUnderlyingBalanceFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetVirtualUnderlyingBalance: %w", err)
	}
	return data, nil
}

// DecodeGetVirtualUnderlyingBalance decodes the return data of getVirtualUnderlyingBalance.
func DecodeGetVirtualUnderlyingBalance(data []byte) (*big.Int, error) {
	out, err := dpGetVirtualUnderlyingBalanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetVirtualUnderlyingBalance: %w", err)
	}
	return out, nil
}

// EncodeGetReserveDeficit returns the calldata for getReserveDeficit(asset).
func EncodeGetReserveDeficit(asset *types.Address) ([]byte, error) {
	data, err := dpGetReserveDeficitFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetReserveDeficit: %w", err)
	}
	return data, nil
}

// DecodeGetReserveDeficit decodes the return data of getReserveDeficit.
func DecodeGetReserveDeficit(data []byte) (*big.Int, error) {
	out, err := dpGetReserveDeficitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetReserveDeficit: %w", err)
	}
	return out, nil
}
