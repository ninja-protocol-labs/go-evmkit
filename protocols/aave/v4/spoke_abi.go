package v4

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// Function signatures from ISpoke's user-facing read surface.
var (
	getReserveCountFn          = abi.NewFunction("getReserveCount", nil, abi.NewTypes(abi.Uint256))
	getReserveFn               = abi.NewFunction("getReserve", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Uint16, abi.Uint8, abi.Uint24, abi.Uint8, abi.Uint32)))
	getReserveConfigFn         = abi.NewFunction("getReserveConfig", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Tuple(abi.Uint24, abi.Bool, abi.Bool, abi.Bool, abi.Bool)))
	getDynamicReserveConfigFn  = abi.NewFunction("getDynamicReserveConfig", abi.NewTypes(abi.Uint256, abi.Uint32), abi.NewTypes(abi.Tuple(abi.Uint16, abi.Uint32, abi.Uint16)))
	getReserveIDFn             = abi.NewFunction("getReserveId", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	getReserveSuppliedAssetsFn = abi.NewFunction("getReserveSuppliedAssets", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getReserveSuppliedSharesFn = abi.NewFunction("getReserveSuppliedShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getReserveDebtFn           = abi.NewFunction("getReserveDebt", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	getReserveTotalDebtFn      = abi.NewFunction("getReserveTotalDebt", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getLiquidationConfigFn     = abi.NewFunction("getLiquidationConfig", nil, abi.NewTypes(abi.Tuple(abi.Uint128, abi.Uint64, abi.Uint16)))
	getLiquidationLogicFn      = abi.NewFunction("getLiquidationLogic", nil, abi.NewTypes(abi.Address))
	getLiquidationBonusFn      = abi.NewFunction("getLiquidationBonus", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	getUserAccountDataFn       = abi.NewFunction("getUserAccountData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)))
	getUserSuppliedAssetsFn    = abi.NewFunction("getUserSuppliedAssets", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getUserSuppliedSharesFn    = abi.NewFunction("getUserSuppliedShares", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getUserDebtFn              = abi.NewFunction("getUserDebt", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	getUserTotalDebtFn         = abi.NewFunction("getUserTotalDebt", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getUserPremiumDebtRayFn    = abi.NewFunction("getUserPremiumDebtRay", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getUserPositionFn          = abi.NewFunction("getUserPosition", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Tuple(abi.Uint120, abi.Uint120, abi.Int200, abi.Uint120, abi.Uint32)))
	getUserReserveStatusFn     = abi.NewFunction("getUserReserveStatus", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Bool, abi.Bool))
	getUserLastRiskPremiumFn   = abi.NewFunction("getUserLastRiskPremium", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	isPositionManagerFn        = abi.NewFunction("isPositionManager", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
	isPositionManagerActiveFn  = abi.NewFunction("isPositionManagerActive", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	oracleFn                   = abi.NewFunction("ORACLE", nil, abi.NewTypes(abi.Address))
	maxUserReservesLimitFn     = abi.NewFunction("MAX_USER_RESERVES_LIMIT", nil, abi.NewTypes(abi.Uint16))
)

// Function signatures from ISpoke's user-facing write surface.
var (
	supplyFn                 = abi.NewFunction("supply", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	withdrawFn               = abi.NewFunction("withdraw", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	borrowFn                 = abi.NewFunction("borrow", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	repayFn                  = abi.NewFunction("repay", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	setUsingAsCollateralFn   = abi.NewFunction("setUsingAsCollateral", abi.NewTypes(abi.Uint256, abi.Bool, abi.Address), nil)
	setUserPositionManagerFn = abi.NewFunction("setUserPositionManager", abi.NewTypes(abi.Address, abi.Bool), nil)
)

// Function signatures from IIntentConsumer, shared by the Spoke and the EIP-712 position managers, and the Spoke's signed position manager update.
var (
	domainSeparatorFn                 = abi.NewFunction("DOMAIN_SEPARATOR", nil, abi.NewTypes(abi.Bytes32))
	noncesFn                          = abi.NewFunction("nonces", abi.NewTypes(abi.Address, abi.Uint192), abi.NewTypes(abi.Uint256))
	useNonceFn                        = abi.NewFunction("useNonce", abi.NewTypes(abi.Uint192), abi.NewTypes(abi.Uint256))
	setUserPositionManagersTypehashFn = abi.NewFunction("SET_USER_POSITION_MANAGERS_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	setUserPositionManagersWithSigFn  = abi.NewFunction("setUserPositionManagersWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Slice(abi.Tuple(abi.Address, abi.Bool)), abi.Uint256, abi.Uint256), abi.Bytes), nil)
)

// premiumDeltaTuple mirrors IHubBase.PremiumDelta.
var premiumDeltaTuple = abi.Tuple(abi.Int256, abi.Int256, abi.Uint256)

// Events from ISpoke.
var (
	supplyEvent = abi.NewEvent("Supply", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	withdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	borrowEvent = abi.NewEvent("Borrow", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	repayEvent = abi.NewEvent("Repay", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: premiumDeltaTuple},
	}, false)
	setUsingAsCollateralEvent = abi.NewEvent("SetUsingAsCollateral", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	setUserPositionManagerEvent = abi.NewEvent("SetUserPositionManager", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	liquidationCallEvent = abi.NewEvent("LiquidationCall", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Bool},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: premiumDeltaTuple},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// EncodeGetReserveCount returns the calldata for getReserveCount().
func EncodeGetReserveCount() []byte {
	return getReserveCountFn.SelectorBytes()
}

// DecodeGetReserveCount decodes the return data of getReserveCount.
func DecodeGetReserveCount(data []byte) (*big.Int, error) {
	out, err := getReserveCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveCount: %w", err)
	}
	return out, nil
}

// EncodeGetReserveSuppliedAssets returns the calldata for getReserveSuppliedAssets(reserveId).
func EncodeGetReserveSuppliedAssets(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveSuppliedAssetsFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveSuppliedAssets: %w", err)
	}
	return data, nil
}

// DecodeGetReserveSuppliedAssets decodes the return data of getReserveSuppliedAssets.
func DecodeGetReserveSuppliedAssets(data []byte) (*big.Int, error) {
	out, err := getReserveSuppliedAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveSuppliedAssets: %w", err)
	}
	return out, nil
}

// EncodeGetReserveSuppliedShares returns the calldata for getReserveSuppliedShares(reserveId).
func EncodeGetReserveSuppliedShares(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveSuppliedSharesFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveSuppliedShares: %w", err)
	}
	return data, nil
}

// DecodeGetReserveSuppliedShares decodes the return data of getReserveSuppliedShares.
func DecodeGetReserveSuppliedShares(data []byte) (*big.Int, error) {
	out, err := getReserveSuppliedSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveSuppliedShares: %w", err)
	}
	return out, nil
}

// EncodeGetReserveTotalDebt returns the calldata for getReserveTotalDebt(reserveId).
func EncodeGetReserveTotalDebt(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveTotalDebtFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveTotalDebt: %w", err)
	}
	return data, nil
}

// DecodeGetReserveTotalDebt decodes the return data of getReserveTotalDebt.
func DecodeGetReserveTotalDebt(data []byte) (*big.Int, error) {
	out, err := getReserveTotalDebtFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveTotalDebt: %w", err)
	}
	return out, nil
}

// EncodeGetReserveID returns the calldata for getReserveId(hub, assetId).
func EncodeGetReserveID(hub *types.Address, assetID *big.Int) ([]byte, error) {
	data, err := getReserveIDFn.EncodeCall(hub, assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveID: %w", err)
	}
	return data, nil
}

// DecodeGetReserveID decodes the return data of getReserveId.
func DecodeGetReserveID(data []byte) (*big.Int, error) {
	out, err := getReserveIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveID: %w", err)
	}
	return out, nil
}

// EncodeGetLiquidationLogic returns the calldata for getLiquidationLogic().
func EncodeGetLiquidationLogic() []byte {
	return getLiquidationLogicFn.SelectorBytes()
}

// DecodeGetLiquidationLogic decodes the return data of getLiquidationLogic.
func DecodeGetLiquidationLogic(data []byte) (*types.Address, error) {
	out, err := getLiquidationLogicFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationLogic: %w", err)
	}
	return out, nil
}

// EncodeGetLiquidationBonus returns the calldata for getLiquidationBonus(reserveId, user, healthFactor).
func EncodeGetLiquidationBonus(reserveID *big.Int, user *types.Address, healthFactor *big.Int) ([]byte, error) {
	data, err := getLiquidationBonusFn.EncodeCall(reserveID, user, healthFactor)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetLiquidationBonus: %w", err)
	}
	return data, nil
}

// DecodeGetLiquidationBonus decodes the return data of getLiquidationBonus.
func DecodeGetLiquidationBonus(data []byte) (*big.Int, error) {
	out, err := getLiquidationBonusFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationBonus: %w", err)
	}
	return out, nil
}

// EncodeGetUserSuppliedAssets returns the calldata for getUserSuppliedAssets(reserveId, user).
func EncodeGetUserSuppliedAssets(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserSuppliedAssetsFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserSuppliedAssets: %w", err)
	}
	return data, nil
}

// DecodeGetUserSuppliedAssets decodes the return data of getUserSuppliedAssets.
func DecodeGetUserSuppliedAssets(data []byte) (*big.Int, error) {
	out, err := getUserSuppliedAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserSuppliedAssets: %w", err)
	}
	return out, nil
}

// EncodeGetUserSuppliedShares returns the calldata for getUserSuppliedShares(reserveId, user).
func EncodeGetUserSuppliedShares(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserSuppliedSharesFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserSuppliedShares: %w", err)
	}
	return data, nil
}

// DecodeGetUserSuppliedShares decodes the return data of getUserSuppliedShares.
func DecodeGetUserSuppliedShares(data []byte) (*big.Int, error) {
	out, err := getUserSuppliedSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserSuppliedShares: %w", err)
	}
	return out, nil
}

// EncodeGetUserTotalDebt returns the calldata for getUserTotalDebt(reserveId, user).
func EncodeGetUserTotalDebt(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserTotalDebtFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserTotalDebt: %w", err)
	}
	return data, nil
}

// DecodeGetUserTotalDebt decodes the return data of getUserTotalDebt.
func DecodeGetUserTotalDebt(data []byte) (*big.Int, error) {
	out, err := getUserTotalDebtFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserTotalDebt: %w", err)
	}
	return out, nil
}

// EncodeGetUserPremiumDebtRay returns the calldata for getUserPremiumDebtRay(reserveId, user).
func EncodeGetUserPremiumDebtRay(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserPremiumDebtRayFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserPremiumDebtRay: %w", err)
	}
	return data, nil
}

// DecodeGetUserPremiumDebtRay decodes the return data of getUserPremiumDebtRay.
func DecodeGetUserPremiumDebtRay(data []byte) (*big.Int, error) {
	out, err := getUserPremiumDebtRayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserPremiumDebtRay: %w", err)
	}
	return out, nil
}

// EncodeGetUserLastRiskPremium returns the calldata for getUserLastRiskPremium(user).
func EncodeGetUserLastRiskPremium(user *types.Address) ([]byte, error) {
	data, err := getUserLastRiskPremiumFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserLastRiskPremium: %w", err)
	}
	return data, nil
}

// DecodeGetUserLastRiskPremium decodes the return data of getUserLastRiskPremium.
func DecodeGetUserLastRiskPremium(data []byte) (*big.Int, error) {
	out, err := getUserLastRiskPremiumFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserLastRiskPremium: %w", err)
	}
	return out, nil
}

// EncodeIsPositionManager returns the calldata for isPositionManager(user, positionManager).
func EncodeIsPositionManager(user, positionManager *types.Address) ([]byte, error) {
	data, err := isPositionManagerFn.EncodeCall(user, positionManager)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeIsPositionManager: %w", err)
	}
	return data, nil
}

// DecodeIsPositionManager decodes the return data of isPositionManager.
func DecodeIsPositionManager(data []byte) (bool, error) {
	out, err := isPositionManagerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev4: decodeIsPositionManager: %w", err)
	}
	return out, nil
}

// EncodeIsPositionManagerActive returns the calldata for isPositionManagerActive(positionManager).
func EncodeIsPositionManagerActive(positionManager *types.Address) ([]byte, error) {
	data, err := isPositionManagerActiveFn.EncodeCall(positionManager)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeIsPositionManagerActive: %w", err)
	}
	return data, nil
}

// DecodeIsPositionManagerActive decodes the return data of isPositionManagerActive.
func DecodeIsPositionManagerActive(data []byte) (bool, error) {
	out, err := isPositionManagerActiveFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev4: decodeIsPositionManagerActive: %w", err)
	}
	return out, nil
}

// EncodeOracle returns the calldata for ORACLE().
func EncodeOracle() []byte {
	return oracleFn.SelectorBytes()
}

// DecodeOracle decodes the return data of ORACLE.
func DecodeOracle(data []byte) (*types.Address, error) {
	out, err := oracleFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeOracle: %w", err)
	}
	return out, nil
}

// EncodeMaxUserReservesLimit returns the calldata for MAX_USER_RESERVES_LIMIT().
func EncodeMaxUserReservesLimit() []byte {
	return maxUserReservesLimitFn.SelectorBytes()
}

// DecodeMaxUserReservesLimit decodes the return data of MAX_USER_RESERVES_LIMIT.
func DecodeMaxUserReservesLimit(data []byte) (uint16, error) {
	out, err := maxUserReservesLimitFn.DecodeSingleReturn[uint16](data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: decodeMaxUserReservesLimit: %w", err)
	}
	return out, nil
}

// EncodeGetReserve returns the calldata for getReserve(reserveId).
func EncodeGetReserve(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserve: %w", err)
	}
	return data, nil
}

// DecodeGetReserve decodes the return data of getReserve.
func DecodeGetReserve(data []byte) (*Reserve, error) {
	fields, err := getReserveFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: %w", err)
	}
	if len(fields) != 7 {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: expected 7 fields, got %d", len(fields))
	}

	underlying, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for underlying: %T", fields[0])
	}
	hub, ok := fields[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for hub: %T", fields[1])
	}
	assetID, ok := fields[2].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for assetId: %T", fields[2])
	}
	decimals, ok := fields[3].(uint8)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for decimals: %T", fields[3])
	}
	collateralRisk, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for collateralRisk: %T", fields[4])
	}
	flags, ok := fields[5].(uint8)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for flags: %T", fields[5])
	}
	dynamicConfigKey, ok := fields[6].(uint32)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserve: unexpected decoded type for dynamicConfigKey: %T", fields[6])
	}

	return NewReserve(underlying, hub, assetID, decimals, collateralRisk, flags, dynamicConfigKey), nil
}

// EncodeGetReserveConfig returns the calldata for getReserveConfig(reserveId).
func EncodeGetReserveConfig(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveConfigFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveConfig: %w", err)
	}
	return data, nil
}

// DecodeGetReserveConfig decodes the return data of getReserveConfig.
func DecodeGetReserveConfig(data []byte) (*ReserveConfig, error) {
	fields, err := getReserveConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: expected 5 fields, got %d", len(fields))
	}

	collateralRisk, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: unexpected decoded type for collateralRisk: %T", fields[0])
	}
	paused, ok := fields[1].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: unexpected decoded type for paused: %T", fields[1])
	}
	frozen, ok := fields[2].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: unexpected decoded type for frozen: %T", fields[2])
	}
	borrowable, ok := fields[3].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: unexpected decoded type for borrowable: %T", fields[3])
	}
	receiveSharesEnabled, ok := fields[4].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveConfig: unexpected decoded type for receiveSharesEnabled: %T", fields[4])
	}

	return NewReserveConfig(collateralRisk, paused, frozen, borrowable, receiveSharesEnabled), nil
}

// EncodeGetDynamicReserveConfig returns the calldata for getDynamicReserveConfig(reserveId, dynamicConfigKey).
func EncodeGetDynamicReserveConfig(reserveID *big.Int, dynamicConfigKey uint32) ([]byte, error) {
	data, err := getDynamicReserveConfigFn.EncodeCall(reserveID, dynamicConfigKey)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetDynamicReserveConfig: %w", err)
	}
	return data, nil
}

// DecodeGetDynamicReserveConfig decodes the return data of getDynamicReserveConfig.
func DecodeGetDynamicReserveConfig(data []byte) (*DynamicReserveConfig, error) {
	fields, err := getDynamicReserveConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetDynamicReserveConfig: %w", err)
	}
	if len(fields) != 3 {
		return nil, fmt.Errorf("aavev4: decodeGetDynamicReserveConfig: expected 3 fields, got %d", len(fields))
	}

	collateralFactor, ok := fields[0].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetDynamicReserveConfig: unexpected decoded type for collateralFactor: %T", fields[0])
	}
	maxLiquidationBonus, ok := fields[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetDynamicReserveConfig: unexpected decoded type for maxLiquidationBonus: %T", fields[1])
	}
	liquidationFee, ok := fields[2].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetDynamicReserveConfig: unexpected decoded type for liquidationFee: %T", fields[2])
	}

	return NewDynamicReserveConfig(collateralFactor, maxLiquidationBonus, liquidationFee), nil
}

// EncodeGetReserveDebt returns the calldata for getReserveDebt(reserveId).
func EncodeGetReserveDebt(reserveID *big.Int) ([]byte, error) {
	data, err := getReserveDebtFn.EncodeCall(reserveID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetReserveDebt: %w", err)
	}
	return data, nil
}

// DecodeGetReserveDebt decodes the drawn and premium debt getReserveDebt returns.
func DecodeGetReserveDebt(data []byte) (*Debt, error) {
	vals, err := getReserveDebtFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetReserveDebt: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetReserveDebt: expected 2 return values, got %d", len(vals))
	}

	drawn, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveDebt: unexpected decoded type for drawn: %T", vals[0])
	}
	premium, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetReserveDebt: unexpected decoded type for premium: %T", vals[1])
	}

	return NewDebt(drawn, premium), nil
}

// EncodeGetLiquidationConfig returns the calldata for getLiquidationConfig().
func EncodeGetLiquidationConfig() []byte {
	return getLiquidationConfigFn.SelectorBytes()
}

// DecodeGetLiquidationConfig decodes the return data of getLiquidationConfig.
func DecodeGetLiquidationConfig(data []byte) (*LiquidationConfig, error) {
	fields, err := getLiquidationConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationConfig: %w", err)
	}
	if len(fields) != 3 {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationConfig: expected 3 fields, got %d", len(fields))
	}

	targetHealthFactor, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationConfig: unexpected decoded type for targetHealthFactor: %T", fields[0])
	}
	healthFactorForMaxBonus, ok := fields[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationConfig: unexpected decoded type for healthFactorForMaxBonus: %T", fields[1])
	}
	liquidationBonusFactor, ok := fields[2].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetLiquidationConfig: unexpected decoded type for liquidationBonusFactor: %T", fields[2])
	}

	return NewLiquidationConfig(targetHealthFactor, healthFactorForMaxBonus, liquidationBonusFactor), nil
}

// EncodeGetUserAccountData returns the calldata for getUserAccountData(user).
func EncodeGetUserAccountData(user *types.Address) ([]byte, error) {
	data, err := getUserAccountDataFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserAccountData: %w", err)
	}
	return data, nil
}

// DecodeGetUserAccountData decodes the return data of getUserAccountData.
func DecodeGetUserAccountData(data []byte) (*UserAccountData, error) {
	fields, err := getUserAccountDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserAccountData: %w", err)
	}
	if len(fields) != 7 {
		return nil, fmt.Errorf("aavev4: decodeGetUserAccountData: expected 7 fields, got %d", len(fields))
	}

	values := make([]*big.Int, len(fields))
	for i, name := range []string{"riskPremium", "avgCollateralFactor", "healthFactor", "totalCollateralValue", "totalDebtValueRay", "activeCollateralCount", "borrowCount"} {
		v, ok := fields[i].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev4: decodeGetUserAccountData: unexpected decoded type for %s: %T", name, fields[i])
		}
		values[i] = v
	}

	return NewUserAccountData(values[0], values[1], values[2], values[3], values[4], values[5], values[6]), nil
}

// EncodeGetUserDebt returns the calldata for getUserDebt(reserveId, user).
func EncodeGetUserDebt(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserDebtFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserDebt: %w", err)
	}
	return data, nil
}

// DecodeGetUserDebt decodes the drawn and premium debt getUserDebt returns.
func DecodeGetUserDebt(data []byte) (*Debt, error) {
	vals, err := getUserDebtFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserDebt: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetUserDebt: expected 2 return values, got %d", len(vals))
	}

	drawn, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserDebt: unexpected decoded type for drawn: %T", vals[0])
	}
	premium, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserDebt: unexpected decoded type for premium: %T", vals[1])
	}

	return NewDebt(drawn, premium), nil
}

// EncodeGetUserPosition returns the calldata for getUserPosition(reserveId, user).
func EncodeGetUserPosition(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserPositionFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserPosition: %w", err)
	}
	return data, nil
}

// DecodeGetUserPosition decodes the return data of getUserPosition.
func DecodeGetUserPosition(data []byte) (*UserPosition, error) {
	fields, err := getUserPositionFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: expected 5 fields, got %d", len(fields))
	}

	drawnShares, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: unexpected decoded type for drawnShares: %T", fields[0])
	}
	premiumShares, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: unexpected decoded type for premiumShares: %T", fields[1])
	}
	premiumOffsetRay, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: unexpected decoded type for premiumOffsetRay: %T", fields[2])
	}
	suppliedShares, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: unexpected decoded type for suppliedShares: %T", fields[3])
	}
	dynamicConfigKey, ok := fields[4].(uint32)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserPosition: unexpected decoded type for dynamicConfigKey: %T", fields[4])
	}

	return NewUserPosition(drawnShares, premiumShares, premiumOffsetRay, suppliedShares, dynamicConfigKey), nil
}

// EncodeGetUserReserveStatus returns the calldata for getUserReserveStatus(reserveId, user).
func EncodeGetUserReserveStatus(reserveID *big.Int, user *types.Address) ([]byte, error) {
	data, err := getUserReserveStatusFn.EncodeCall(reserveID, user)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetUserReserveStatus: %w", err)
	}
	return data, nil
}

// DecodeGetUserReserveStatus decodes the collateral and borrowing flags getUserReserveStatus returns.
func DecodeGetUserReserveStatus(data []byte) (*UserReserveStatus, error) {
	vals, err := getUserReserveStatusFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetUserReserveStatus: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetUserReserveStatus: expected 2 return values, got %d", len(vals))
	}

	usingAsCollateral, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserReserveStatus: unexpected decoded type for usingAsCollateral: %T", vals[0])
	}
	borrowing, ok := vals[1].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetUserReserveStatus: unexpected decoded type for borrowing: %T", vals[1])
	}

	return NewUserReserveStatus(usingAsCollateral, borrowing), nil
}

// EncodeSupply returns the calldata for supply(reserveId, amount, onBehalfOf).
func EncodeSupply(reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := supplyFn.EncodeCall(reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSupply: %w", err)
	}
	return data, nil
}

// DecodeSupply decodes the shares and amount supply returns.
func DecodeSupply(data []byte) (*ActionResult, error) {
	vals, err := supplyFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeSupply: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeSupply: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupply: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupply: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeWithdraw returns the calldata for withdraw(reserveId, amount, onBehalfOf).
func EncodeWithdraw(reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := withdrawFn.EncodeCall(reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeWithdraw: %w", err)
	}
	return data, nil
}

// DecodeWithdraw decodes the shares and amount withdraw returns.
func DecodeWithdraw(data []byte) (*ActionResult, error) {
	vals, err := withdrawFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeWithdraw: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeWithdraw: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdraw: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdraw: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeBorrow returns the calldata for borrow(reserveId, amount, onBehalfOf).
func EncodeBorrow(reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := borrowFn.EncodeCall(reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeBorrow: %w", err)
	}
	return data, nil
}

// DecodeBorrow decodes the shares and amount borrow returns.
func DecodeBorrow(data []byte) (*ActionResult, error) {
	vals, err := borrowFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeBorrow: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeBorrow: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrow: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrow: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeRepay returns the calldata for repay(reserveId, amount, onBehalfOf).
func EncodeRepay(reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := repayFn.EncodeCall(reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRepay: %w", err)
	}
	return data, nil
}

// DecodeRepay decodes the shares and amount repay returns.
func DecodeRepay(data []byte) (*ActionResult, error) {
	vals, err := repayFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeRepay: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeRepay: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepay: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepay: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeSetUsingAsCollateral returns the calldata for setUsingAsCollateral(reserveId, usingAsCollateral, onBehalfOf).
func EncodeSetUsingAsCollateral(reserveID *big.Int, usingAsCollateral bool, onBehalfOf *types.Address) ([]byte, error) {
	data, err := setUsingAsCollateralFn.EncodeCall(reserveID, usingAsCollateral, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetUsingAsCollateral: %w", err)
	}
	return data, nil
}

// EncodeSetUserPositionManager returns the calldata for setUserPositionManager(positionManager, approve).
func EncodeSetUserPositionManager(positionManager *types.Address, approve bool) ([]byte, error) {
	data, err := setUserPositionManagerFn.EncodeCall(positionManager, approve)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetUserPositionManager: %w", err)
	}
	return data, nil
}

// EncodeDomainSeparator returns the calldata for DOMAIN_SEPARATOR() on the Spoke or an EIP-712 position manager.
func EncodeDomainSeparator() []byte {
	return domainSeparatorFn.SelectorBytes()
}

// DecodeDomainSeparator decodes the return data of DOMAIN_SEPARATOR.
func DecodeDomainSeparator(data []byte) (*types.Hash, error) {
	out, err := domainSeparatorFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeDomainSeparator: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// DecodeTypehash decodes the return data of any *_TYPEHASH getter.
func DecodeTypehash(data []byte) (*types.Hash, error) {
	out, err := setUserPositionManagersTypehashFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTypehash: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeNonces returns the calldata for nonces(owner, key).
func EncodeNonces(owner *types.Address, key *big.Int) ([]byte, error) {
	data, err := noncesFn.EncodeCall(owner, key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeNonces: %w", err)
	}
	return data, nil
}

// DecodeNonces decodes the key-prefixed nonce nonces returns.
func DecodeNonces(data []byte) (*big.Int, error) {
	out, err := noncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeNonces: %w", err)
	}
	return out, nil
}

// EncodeUseNonce returns the calldata for useNonce(key).
func EncodeUseNonce(key *big.Int) ([]byte, error) {
	data, err := useNonceFn.EncodeCall(key)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeUseNonce: %w", err)
	}
	return data, nil
}

// EncodeSetUserPositionManagersTypehash returns the calldata for SET_USER_POSITION_MANAGERS_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSetUserPositionManagersTypehash() []byte {
	return setUserPositionManagersTypehashFn.SelectorBytes()
}

// EncodeSetUserPositionManagersWithSig returns the calldata for setUserPositionManagersWithSig(params, signature).
func EncodeSetUserPositionManagersWithSig(params *SetUserPositionManagersIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSetUserPositionManagersWithSig: params are nil")
	}

	updates := make([]any, 0, len(params.Updates))
	for _, u := range params.Updates {
		if u == nil {
			return nil, fmt.Errorf("aavev4: encodeSetUserPositionManagersWithSig: update is nil")
		}
		updates = append(updates, []any{u.PositionManager, u.Approve})
	}

	data, err := setUserPositionManagersWithSigFn.EncodeCall([]any{params.OnBehalfOf, updates, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetUserPositionManagersWithSig: %w", err)
	}
	return data, nil
}

// Custom errors from ISpoke, including AccessManaged and keyed-nonce errors.
var (
	errAccessManagedInvalidAuthority                 = abi.NewError("AccessManagedInvalidAuthority", abi.NewTypes(abi.Address))
	errAccessManagedRequiredDelay                    = abi.NewError("AccessManagedRequiredDelay", abi.NewTypes(abi.Address, abi.Uint32))
	errAccessManagedUnauthorized                     = abi.NewError("AccessManagedUnauthorized", abi.NewTypes(abi.Address))
	errAssetNotListed                                = abi.NewError("AssetNotListed", abi.NewTypes())
	errCannotReceiveShares                           = abi.NewError("CannotReceiveShares", abi.NewTypes())
	errDynamicConfigKeyUninitialized                 = abi.NewError("DynamicConfigKeyUninitialized", abi.NewTypes())
	errHealthFactorBelowThreshold                    = abi.NewError("HealthFactorBelowThreshold", abi.NewTypes())
	errHealthFactorNotBelowThreshold                 = abi.NewError("HealthFactorNotBelowThreshold", abi.NewTypes())
	errInvalidAccountNonce                           = abi.NewError("InvalidAccountNonce", abi.NewTypes(abi.Address, abi.Uint256))
	errInvalidAddress                                = abi.NewError("InvalidAddress", abi.NewTypes())
	errInvalidAssetDecimals                          = abi.NewError("InvalidAssetDecimals", abi.NewTypes())
	errInvalidAssetId                                = abi.NewError("InvalidAssetId", abi.NewTypes())
	errInvalidCollateralFactor                       = abi.NewError("InvalidCollateralFactor", abi.NewTypes())
	errInvalidCollateralFactorAndMaxLiquidationBonus = abi.NewError("InvalidCollateralFactorAndMaxLiquidationBonus", abi.NewTypes())
	errInvalidCollateralRisk                         = abi.NewError("InvalidCollateralRisk", abi.NewTypes())
	errInvalidDebtToCover                            = abi.NewError("InvalidDebtToCover", abi.NewTypes())
	errInvalidLiquidationConfig                      = abi.NewError("InvalidLiquidationConfig", abi.NewTypes())
	errInvalidLiquidationFee                         = abi.NewError("InvalidLiquidationFee", abi.NewTypes())
	errInvalidMaxUserReservesLimit                   = abi.NewError("InvalidMaxUserReservesLimit", abi.NewTypes())
	errInvalidOracleDecimals                         = abi.NewError("InvalidOracleDecimals", abi.NewTypes())
	errInvalidSignature                              = abi.NewError("InvalidSignature", abi.NewTypes())
	errMaximumDynamicConfigKeyReached                = abi.NewError("MaximumDynamicConfigKeyReached", abi.NewTypes())
	errMaximumUserReservesExceeded                   = abi.NewError("MaximumUserReservesExceeded", abi.NewTypes())
	errMustNotLeaveDust                              = abi.NewError("MustNotLeaveDust", abi.NewTypes())
	errReserveExists                                 = abi.NewError("ReserveExists", abi.NewTypes())
	errReserveFrozen                                 = abi.NewError("ReserveFrozen", abi.NewTypes())
	errReserveNotBorrowable                          = abi.NewError("ReserveNotBorrowable", abi.NewTypes())
	errReserveNotBorrowed                            = abi.NewError("ReserveNotBorrowed", abi.NewTypes())
	errReserveNotEnabledAsCollateral                 = abi.NewError("ReserveNotEnabledAsCollateral", abi.NewTypes())
	errReserveNotListed                              = abi.NewError("ReserveNotListed", abi.NewTypes())
	errReserveNotSupplied                            = abi.NewError("ReserveNotSupplied", abi.NewTypes())
	errReservePaused                                 = abi.NewError("ReservePaused", abi.NewTypes())
	errSelfLiquidation                               = abi.NewError("SelfLiquidation", abi.NewTypes())
	errUnauthorized                                  = abi.NewError("Unauthorized", abi.NewTypes())
)

// ErrAccessManagedInvalidAuthority, etc. mirror the Spoke's custom errors, for errors.Is.
var (
	ErrAccessManagedInvalidAuthority                 = errors.New("access managed invalid authority")
	ErrAccessManagedRequiredDelay                    = errors.New("access managed required delay")
	ErrAccessManagedUnauthorized                     = errors.New("access managed unauthorized")
	ErrAssetNotListed                                = errors.New("asset not listed")
	ErrCannotReceiveShares                           = errors.New("cannot receive shares")
	ErrDynamicConfigKeyUninitialized                 = errors.New("dynamic config key uninitialized")
	ErrHealthFactorBelowThreshold                    = errors.New("health factor below threshold")
	ErrHealthFactorNotBelowThreshold                 = errors.New("health factor not below threshold")
	ErrInvalidAccountNonce                           = errors.New("invalid account nonce")
	ErrInvalidAddress                                = errors.New("invalid address")
	ErrInvalidAssetDecimals                          = errors.New("invalid asset decimals")
	ErrInvalidAssetId                                = errors.New("invalid asset id")
	ErrInvalidCollateralFactor                       = errors.New("invalid collateral factor")
	ErrInvalidCollateralFactorAndMaxLiquidationBonus = errors.New("invalid collateral factor and max liquidation bonus")
	ErrInvalidCollateralRisk                         = errors.New("invalid collateral risk")
	ErrInvalidDebtToCover                            = errors.New("invalid debt to cover")
	ErrInvalidLiquidationConfig                      = errors.New("invalid liquidation config")
	ErrInvalidLiquidationFee                         = errors.New("invalid liquidation fee")
	ErrInvalidMaxUserReservesLimit                   = errors.New("invalid max user reserves limit")
	ErrInvalidOracleDecimals                         = errors.New("invalid oracle decimals")
	ErrInvalidSignature                              = errors.New("invalid signature")
	ErrMaximumDynamicConfigKeyReached                = errors.New("maximum dynamic config key reached")
	ErrMaximumUserReservesExceeded                   = errors.New("maximum user reserves exceeded")
	ErrMustNotLeaveDust                              = errors.New("must not leave dust")
	ErrReserveExists                                 = errors.New("reserve exists")
	ErrReserveFrozen                                 = errors.New("reserve frozen")
	ErrReserveNotBorrowable                          = errors.New("reserve not borrowable")
	ErrReserveNotBorrowed                            = errors.New("reserve not borrowed")
	ErrReserveNotEnabledAsCollateral                 = errors.New("reserve not enabled as collateral")
	ErrReserveNotListed                              = errors.New("reserve not listed")
	ErrReserveNotSupplied                            = errors.New("reserve not supplied")
	ErrReservePaused                                 = errors.New("reserve paused")
	ErrSelfLiquidation                               = errors.New("self liquidation")
	ErrUnauthorized                                  = errors.New("unauthorized")
	ErrUnknown                                       = errors.New("unknown revert")
)

// Custom errors from IHub, skipping those ISpoke already declares.
var (
	errAddCapExceeded                   = abi.NewError("AddCapExceeded", abi.NewTypes(abi.Uint256))
	errDrawCapExceeded                  = abi.NewError("DrawCapExceeded", abi.NewTypes(abi.Uint256))
	errInsufficientLiquidity            = abi.NewError("InsufficientLiquidity", abi.NewTypes(abi.Uint256))
	errInsufficientTransferred          = abi.NewError("InsufficientTransferred", abi.NewTypes(abi.Uint256))
	errInvalidAmount                    = abi.NewError("InvalidAmount", abi.NewTypes())
	errInvalidInterestRateStrategy      = abi.NewError("InvalidInterestRateStrategy", abi.NewTypes())
	errInvalidLiquidityFee              = abi.NewError("InvalidLiquidityFee", abi.NewTypes())
	errInvalidPremiumChange             = abi.NewError("InvalidPremiumChange", abi.NewTypes())
	errInvalidReinvestmentController    = abi.NewError("InvalidReinvestmentController", abi.NewTypes())
	errInvalidShares                    = abi.NewError("InvalidShares", abi.NewTypes())
	errOnlyReinvestmentController       = abi.NewError("OnlyReinvestmentController", abi.NewTypes())
	errSpokeAlreadyListed               = abi.NewError("SpokeAlreadyListed", abi.NewTypes())
	errSpokeHalted                      = abi.NewError("SpokeHalted", abi.NewTypes())
	errSpokeNotActive                   = abi.NewError("SpokeNotActive", abi.NewTypes())
	errSpokeNotListed                   = abi.NewError("SpokeNotListed", abi.NewTypes())
	errSurplusDrawnDeficitReported      = abi.NewError("SurplusDrawnDeficitReported", abi.NewTypes(abi.Uint256))
	errSurplusDrawnRestored             = abi.NewError("SurplusDrawnRestored", abi.NewTypes(abi.Uint256))
	errSurplusPremiumRayDeficitReported = abi.NewError("SurplusPremiumRayDeficitReported", abi.NewTypes(abi.Uint256))
	errSurplusPremiumRayRestored        = abi.NewError("SurplusPremiumRayRestored", abi.NewTypes(abi.Uint256))
	errUnderlyingAlreadyListed          = abi.NewError("UnderlyingAlreadyListed", abi.NewTypes())
)

// ErrAddCapExceeded, etc. mirror the Hub's custom errors, for errors.Is.
var (
	ErrAddCapExceeded                   = errors.New("add cap exceeded")
	ErrDrawCapExceeded                  = errors.New("draw cap exceeded")
	ErrInsufficientLiquidity            = errors.New("insufficient liquidity")
	ErrInsufficientTransferred          = errors.New("insufficient transferred")
	ErrInvalidAmount                    = errors.New("invalid amount")
	ErrInvalidInterestRateStrategy      = errors.New("invalid interest rate strategy")
	ErrInvalidLiquidityFee              = errors.New("invalid liquidity fee")
	ErrInvalidPremiumChange             = errors.New("invalid premium change")
	ErrInvalidReinvestmentController    = errors.New("invalid reinvestment controller")
	ErrInvalidShares                    = errors.New("invalid shares")
	ErrOnlyReinvestmentController       = errors.New("only reinvestment controller")
	ErrSpokeAlreadyListed               = errors.New("spoke already listed")
	ErrSpokeHalted                      = errors.New("spoke halted")
	ErrSpokeNotActive                   = errors.New("spoke not active")
	ErrSpokeNotListed                   = errors.New("spoke not listed")
	ErrSurplusDrawnDeficitReported      = errors.New("surplus drawn deficit reported")
	ErrSurplusDrawnRestored             = errors.New("surplus drawn restored")
	ErrSurplusPremiumRayDeficitReported = errors.New("surplus premium ray deficit reported")
	ErrSurplusPremiumRayRestored        = errors.New("surplus premium ray restored")
	ErrUnderlyingAlreadyListed          = errors.New("underlying already listed")
)

// Custom errors from IAaveOracle.
var (
	errInvalidPrice          = abi.NewError("InvalidPrice", abi.NewTypes(abi.Uint256))
	errInvalidSource         = abi.NewError("InvalidSource", abi.NewTypes(abi.Uint256))
	errInvalidSourceDecimals = abi.NewError("InvalidSourceDecimals", abi.NewTypes(abi.Uint256))
	errOnlyDeployer          = abi.NewError("OnlyDeployer", abi.NewTypes())
	errOnlySpoke             = abi.NewError("OnlySpoke", abi.NewTypes())
	errOracleMismatch        = abi.NewError("OracleMismatch", abi.NewTypes())
	errSpokeAlreadySet       = abi.NewError("SpokeAlreadySet", abi.NewTypes())
)

// Sentinels for the AaveOracle custom errors.
var (
	ErrInvalidPrice          = errors.New("invalid price")
	ErrInvalidSource         = errors.New("invalid source")
	ErrInvalidSourceDecimals = errors.New("invalid source decimals")
	ErrOnlyDeployer          = errors.New("only deployer")
	ErrOnlySpoke             = errors.New("only spoke")
	ErrOracleMismatch        = errors.New("oracle mismatch")
	ErrSpokeAlreadySet       = errors.New("spoke already set")
)

// Custom errors from INativeTokenGateway, skipping InvalidAddress and InvalidAmount already declared above.
var (
	errNativeAmountMismatch  = abi.NewError("NativeAmountMismatch", abi.NewTypes())
	errNotNativeWrappedAsset = abi.NewError("NotNativeWrappedAsset", abi.NewTypes())
	errOnlyRescueGuardian    = abi.NewError("OnlyRescueGuardian", abi.NewTypes())
	errSpokeNotRegistered    = abi.NewError("SpokeNotRegistered", abi.NewTypes())
	errUnsupportedAction     = abi.NewError("UnsupportedAction", abi.NewTypes())
)

// Sentinels for the NativeTokenGateway custom errors.
var (
	ErrNativeAmountMismatch  = errors.New("native amount mismatch")
	ErrNotNativeWrappedAsset = errors.New("not native wrapped asset")
	ErrOnlyRescueGuardian    = errors.New("only rescue guardian")
	ErrSpokeNotRegistered    = errors.New("spoke not registered")
	ErrUnsupportedAction     = errors.New("unsupported action")
)

// Custom errors from the Giver, Taker and Config position managers.
var (
	errDelegateeNotAllowed            = abi.NewError("DelegateeNotAllowed", abi.NewTypes())
	errInsufficientBorrowAllowance    = abi.NewError("InsufficientBorrowAllowance", abi.NewTypes(abi.Uint256, abi.Uint256))
	errInsufficientWithdrawAllowance  = abi.NewError("InsufficientWithdrawAllowance", abi.NewTypes(abi.Uint256, abi.Uint256))
	errRepayOnBehalfMaxUintNotAllowed = abi.NewError("RepayOnBehalfMaxUintNotAllowed", abi.NewTypes())
)

// Sentinels for the position manager custom errors.
var (
	ErrDelegateeNotAllowed            = errors.New("delegatee not allowed")
	ErrInsufficientBorrowAllowance    = errors.New("insufficient borrow allowance")
	ErrInsufficientWithdrawAllowance  = errors.New("insufficient withdraw allowance")
	ErrRepayOnBehalfMaxUintNotAllowed = errors.New("repay on behalf max uint not allowed")
)

var revertErrors = map[abi.Selector]error{
	errAccessManagedInvalidAuthority.Selector():                 ErrAccessManagedInvalidAuthority,
	errAccessManagedRequiredDelay.Selector():                    ErrAccessManagedRequiredDelay,
	errAccessManagedUnauthorized.Selector():                     ErrAccessManagedUnauthorized,
	errAssetNotListed.Selector():                                ErrAssetNotListed,
	errCannotReceiveShares.Selector():                           ErrCannotReceiveShares,
	errDynamicConfigKeyUninitialized.Selector():                 ErrDynamicConfigKeyUninitialized,
	errHealthFactorBelowThreshold.Selector():                    ErrHealthFactorBelowThreshold,
	errHealthFactorNotBelowThreshold.Selector():                 ErrHealthFactorNotBelowThreshold,
	errInvalidAccountNonce.Selector():                           ErrInvalidAccountNonce,
	errInvalidAddress.Selector():                                ErrInvalidAddress,
	errInvalidAssetDecimals.Selector():                          ErrInvalidAssetDecimals,
	errInvalidAssetId.Selector():                                ErrInvalidAssetId,
	errInvalidCollateralFactor.Selector():                       ErrInvalidCollateralFactor,
	errInvalidCollateralFactorAndMaxLiquidationBonus.Selector(): ErrInvalidCollateralFactorAndMaxLiquidationBonus,
	errInvalidCollateralRisk.Selector():                         ErrInvalidCollateralRisk,
	errInvalidDebtToCover.Selector():                            ErrInvalidDebtToCover,
	errInvalidLiquidationConfig.Selector():                      ErrInvalidLiquidationConfig,
	errInvalidLiquidationFee.Selector():                         ErrInvalidLiquidationFee,
	errInvalidMaxUserReservesLimit.Selector():                   ErrInvalidMaxUserReservesLimit,
	errInvalidOracleDecimals.Selector():                         ErrInvalidOracleDecimals,
	errInvalidSignature.Selector():                              ErrInvalidSignature,
	errMaximumDynamicConfigKeyReached.Selector():                ErrMaximumDynamicConfigKeyReached,
	errMaximumUserReservesExceeded.Selector():                   ErrMaximumUserReservesExceeded,
	errMustNotLeaveDust.Selector():                              ErrMustNotLeaveDust,
	errReserveExists.Selector():                                 ErrReserveExists,
	errReserveFrozen.Selector():                                 ErrReserveFrozen,
	errReserveNotBorrowable.Selector():                          ErrReserveNotBorrowable,
	errReserveNotBorrowed.Selector():                            ErrReserveNotBorrowed,
	errReserveNotEnabledAsCollateral.Selector():                 ErrReserveNotEnabledAsCollateral,
	errReserveNotListed.Selector():                              ErrReserveNotListed,
	errReserveNotSupplied.Selector():                            ErrReserveNotSupplied,
	errReservePaused.Selector():                                 ErrReservePaused,
	errSelfLiquidation.Selector():                               ErrSelfLiquidation,
	errUnauthorized.Selector():                                  ErrUnauthorized,
	errAddCapExceeded.Selector():                                ErrAddCapExceeded,
	errDrawCapExceeded.Selector():                               ErrDrawCapExceeded,
	errInsufficientLiquidity.Selector():                         ErrInsufficientLiquidity,
	errInsufficientTransferred.Selector():                       ErrInsufficientTransferred,
	errInvalidAmount.Selector():                                 ErrInvalidAmount,
	errInvalidInterestRateStrategy.Selector():                   ErrInvalidInterestRateStrategy,
	errInvalidLiquidityFee.Selector():                           ErrInvalidLiquidityFee,
	errInvalidPremiumChange.Selector():                          ErrInvalidPremiumChange,
	errInvalidReinvestmentController.Selector():                 ErrInvalidReinvestmentController,
	errInvalidShares.Selector():                                 ErrInvalidShares,
	errOnlyReinvestmentController.Selector():                    ErrOnlyReinvestmentController,
	errSpokeAlreadyListed.Selector():                            ErrSpokeAlreadyListed,
	errSpokeHalted.Selector():                                   ErrSpokeHalted,
	errSpokeNotActive.Selector():                                ErrSpokeNotActive,
	errSpokeNotListed.Selector():                                ErrSpokeNotListed,
	errSurplusDrawnDeficitReported.Selector():                   ErrSurplusDrawnDeficitReported,
	errSurplusDrawnRestored.Selector():                          ErrSurplusDrawnRestored,
	errSurplusPremiumRayDeficitReported.Selector():              ErrSurplusPremiumRayDeficitReported,
	errSurplusPremiumRayRestored.Selector():                     ErrSurplusPremiumRayRestored,
	errUnderlyingAlreadyListed.Selector():                       ErrUnderlyingAlreadyListed,
	errInvalidPrice.Selector():                                  ErrInvalidPrice,
	errInvalidSource.Selector():                                 ErrInvalidSource,
	errInvalidSourceDecimals.Selector():                         ErrInvalidSourceDecimals,
	errOnlyDeployer.Selector():                                  ErrOnlyDeployer,
	errOnlySpoke.Selector():                                     ErrOnlySpoke,
	errOracleMismatch.Selector():                                ErrOracleMismatch,
	errSpokeAlreadySet.Selector():                               ErrSpokeAlreadySet,
	errNativeAmountMismatch.Selector():                          ErrNativeAmountMismatch,
	errNotNativeWrappedAsset.Selector():                         ErrNotNativeWrappedAsset,
	errOnlyRescueGuardian.Selector():                            ErrOnlyRescueGuardian,
	errSpokeNotRegistered.Selector():                            ErrSpokeNotRegistered,
	errUnsupportedAction.Selector():                             ErrUnsupportedAction,
	errDelegateeNotAllowed.Selector():                           ErrDelegateeNotAllowed,
	errInsufficientBorrowAllowance.Selector():                   ErrInsufficientBorrowAllowance,
	errInsufficientWithdrawAllowance.Selector():                 ErrInsufficientWithdrawAllowance,
	errRepayOnBehalfMaxUintNotAllowed.Selector():                ErrRepayOnBehalfMaxUintNotAllowed,
}

// DecodeError maps a Spoke, Hub, AaveOracle, gateway or position manager custom error to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if err, ok := revertErrors[abi.Selector(data[:4])]; ok {
		return err
	}

	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
}

// MapRevertError maps a revert in err to DecodeError's result, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
