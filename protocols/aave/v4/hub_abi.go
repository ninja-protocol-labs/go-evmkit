package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IHub's read surface.
var (
	maxAllowedSpokeCapFn            = abi.NewFunction("MAX_ALLOWED_SPOKE_CAP", nil, abi.NewTypes(abi.Uint40))
	maxAllowedUnderlyingDecimalsFn  = abi.NewFunction("MAX_ALLOWED_UNDERLYING_DECIMALS", nil, abi.NewTypes(abi.Uint8))
	maxRiskPremiumThresholdFn       = abi.NewFunction("MAX_RISK_PREMIUM_THRESHOLD", nil, abi.NewTypes(abi.Uint24))
	minAllowedUnderlyingDecimalsFn  = abi.NewFunction("MIN_ALLOWED_UNDERLYING_DECIMALS", nil, abi.NewTypes(abi.Uint8))
	authorityFn                     = abi.NewFunction("authority", nil, abi.NewTypes(abi.Address))
	getAssetCountFn                 = abi.NewFunction("getAssetCount", nil, abi.NewTypes(abi.Uint256))
	getAssetFn                      = abi.NewFunction("getAsset", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Tuple(abi.Uint120, abi.Uint120, abi.Uint8, abi.Uint120, abi.Uint120, abi.Int200, abi.Uint120, abi.Uint120, abi.Uint16, abi.Uint120, abi.Uint96, abi.Uint40, abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint200)))
	getAssetConfigFn                = abi.NewFunction("getAssetConfig", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Tuple(abi.Address, abi.Uint16, abi.Address, abi.Address)))
	getAssetIDFn                    = abi.NewFunction("getAssetId", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	isUnderlyingListedFn            = abi.NewFunction("isUnderlyingListed", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	getAssetUnderlyingAndDecimalsFn = abi.NewFunction("getAssetUnderlyingAndDecimals", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address, abi.Uint8))
	getAddedAssetsFn                = abi.NewFunction("getAddedAssets", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAddedSharesFn                = abi.NewFunction("getAddedShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetAccruedFeesFn           = abi.NewFunction("getAssetAccruedFees", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetDeficitRayFn            = abi.NewFunction("getAssetDeficitRay", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetDrawnIndexFn            = abi.NewFunction("getAssetDrawnIndex", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetDrawnRateFn             = abi.NewFunction("getAssetDrawnRate", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetDrawnSharesFn           = abi.NewFunction("getAssetDrawnShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetLiquidityFn             = abi.NewFunction("getAssetLiquidity", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetOwedFn                  = abi.NewFunction("getAssetOwed", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	getAssetPremiumDataFn           = abi.NewFunction("getAssetPremiumData", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Int256))
	getAssetPremiumRayFn            = abi.NewFunction("getAssetPremiumRay", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetSweptFn                 = abi.NewFunction("getAssetSwept", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getAssetTotalOwedFn             = abi.NewFunction("getAssetTotalOwed", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getSpokeCountFn                 = abi.NewFunction("getSpokeCount", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getSpokeAddressFn               = abi.NewFunction("getSpokeAddress", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Address))
	isSpokeListedFn                 = abi.NewFunction("isSpokeListed", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Bool))
	getSpokeFn                      = abi.NewFunction("getSpoke", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Tuple(abi.Uint120, abi.Uint120, abi.Int200, abi.Uint120, abi.Uint40, abi.Uint40, abi.Uint24, abi.Bool, abi.Bool, abi.Uint200)))
	getSpokeConfigFn                = abi.NewFunction("getSpokeConfig", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Tuple(abi.Uint40, abi.Uint40, abi.Uint24, abi.Bool, abi.Bool)))
	getSpokeAddedAssetsFn           = abi.NewFunction("getSpokeAddedAssets", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getSpokeAddedSharesFn           = abi.NewFunction("getSpokeAddedShares", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getSpokeDeficitRayFn            = abi.NewFunction("getSpokeDeficitRay", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getSpokeDrawnSharesFn           = abi.NewFunction("getSpokeDrawnShares", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getSpokeOwedFn                  = abi.NewFunction("getSpokeOwed", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	getSpokePremiumDataFn           = abi.NewFunction("getSpokePremiumData", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Int256))
	getSpokePremiumRayFn            = abi.NewFunction("getSpokePremiumRay", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	getSpokeTotalOwedFn             = abi.NewFunction("getSpokeTotalOwed", abi.NewTypes(abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256))
	previewAddByAssetsFn            = abi.NewFunction("previewAddByAssets", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewAddBySharesFn            = abi.NewFunction("previewAddByShares", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewRemoveByAssetsFn         = abi.NewFunction("previewRemoveByAssets", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewRemoveBySharesFn         = abi.NewFunction("previewRemoveByShares", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewDrawByAssetsFn           = abi.NewFunction("previewDrawByAssets", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewDrawBySharesFn           = abi.NewFunction("previewDrawByShares", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewRestoreByAssetsFn        = abi.NewFunction("previewRestoreByAssets", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	previewRestoreBySharesFn        = abi.NewFunction("previewRestoreByShares", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
)

// EncodeMaxAllowedSpokeCap returns the calldata for MAX_ALLOWED_SPOKE_CAP().
func EncodeMaxAllowedSpokeCap() []byte {
	return maxAllowedSpokeCapFn.SelectorBytes()
}

// DecodeMaxAllowedSpokeCap decodes the return data of MAX_ALLOWED_SPOKE_CAP.
func DecodeMaxAllowedSpokeCap(data []byte) (*big.Int, error) {
	out, err := maxAllowedSpokeCapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeMaxAllowedSpokeCap: %w", err)
	}
	return out, nil
}

// EncodeMaxAllowedUnderlyingDecimals returns the calldata for MAX_ALLOWED_UNDERLYING_DECIMALS().
func EncodeMaxAllowedUnderlyingDecimals() []byte {
	return maxAllowedUnderlyingDecimalsFn.SelectorBytes()
}

// DecodeMaxAllowedUnderlyingDecimals decodes the return data of MAX_ALLOWED_UNDERLYING_DECIMALS.
func DecodeMaxAllowedUnderlyingDecimals(data []byte) (uint8, error) {
	out, err := maxAllowedUnderlyingDecimalsFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: decodeMaxAllowedUnderlyingDecimals: %w", err)
	}
	return out, nil
}

// EncodeMaxRiskPremiumThreshold returns the calldata for MAX_RISK_PREMIUM_THRESHOLD().
func EncodeMaxRiskPremiumThreshold() []byte {
	return maxRiskPremiumThresholdFn.SelectorBytes()
}

// DecodeMaxRiskPremiumThreshold decodes the return data of MAX_RISK_PREMIUM_THRESHOLD.
func DecodeMaxRiskPremiumThreshold(data []byte) (*big.Int, error) {
	out, err := maxRiskPremiumThresholdFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeMaxRiskPremiumThreshold: %w", err)
	}
	return out, nil
}

// EncodeMinAllowedUnderlyingDecimals returns the calldata for MIN_ALLOWED_UNDERLYING_DECIMALS().
func EncodeMinAllowedUnderlyingDecimals() []byte {
	return minAllowedUnderlyingDecimalsFn.SelectorBytes()
}

// DecodeMinAllowedUnderlyingDecimals decodes the return data of MIN_ALLOWED_UNDERLYING_DECIMALS.
func DecodeMinAllowedUnderlyingDecimals(data []byte) (uint8, error) {
	out, err := minAllowedUnderlyingDecimalsFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: decodeMinAllowedUnderlyingDecimals: %w", err)
	}
	return out, nil
}

// EncodeAuthority returns the calldata for authority().
func EncodeAuthority() []byte {
	return authorityFn.SelectorBytes()
}

// DecodeAuthority decodes the return data of authority.
func DecodeAuthority(data []byte) (*types.Address, error) {
	out, err := authorityFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeAuthority: %w", err)
	}
	return out, nil
}

// EncodeGetAssetCount returns the calldata for getAssetCount().
func EncodeGetAssetCount() []byte {
	return getAssetCountFn.SelectorBytes()
}

// DecodeGetAssetCount decodes the return data of getAssetCount.
func DecodeGetAssetCount(data []byte) (*big.Int, error) {
	out, err := getAssetCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetCount: %w", err)
	}
	return out, nil
}

// EncodeGetAsset returns the calldata for getAsset(assetId).
func EncodeGetAsset(assetID *big.Int) ([]byte, error) {
	data, err := getAssetFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAsset: %w", err)
	}
	return data, nil
}

// DecodeGetAsset decodes the return data of getAsset.
func DecodeGetAsset(data []byte) (*HubAsset, error) {
	fields, err := getAssetFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: %w", err)
	}
	if len(fields) != 17 {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: expected 17 fields, got %d", len(fields))
	}

	liquidity, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for liquidity: %T", fields[0])
	}
	realizedFees, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for realizedFees: %T", fields[1])
	}
	decimals, ok := fields[2].(uint8)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for decimals: %T", fields[2])
	}
	addedShares, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for addedShares: %T", fields[3])
	}
	swept, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for swept: %T", fields[4])
	}
	premiumOffsetRay, ok := fields[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for premiumOffsetRay: %T", fields[5])
	}
	drawnShares, ok := fields[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for drawnShares: %T", fields[6])
	}
	premiumShares, ok := fields[7].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for premiumShares: %T", fields[7])
	}
	liquidityFee, ok := fields[8].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for liquidityFee: %T", fields[8])
	}
	drawnIndex, ok := fields[9].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for drawnIndex: %T", fields[9])
	}
	drawnRate, ok := fields[10].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for drawnRate: %T", fields[10])
	}
	lastUpdateTimestamp, ok := fields[11].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for lastUpdateTimestamp: %T", fields[11])
	}
	underlying, ok := fields[12].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for underlying: %T", fields[12])
	}
	irStrategy, ok := fields[13].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for irStrategy: %T", fields[13])
	}
	reinvestmentController, ok := fields[14].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for reinvestmentController: %T", fields[14])
	}
	feeReceiver, ok := fields[15].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for feeReceiver: %T", fields[15])
	}
	deficitRay, ok := fields[16].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAsset: unexpected decoded type for deficitRay: %T", fields[16])
	}

	return &HubAsset{
		Liquidity:              liquidity,
		RealizedFees:           realizedFees,
		Decimals:               decimals,
		AddedShares:            addedShares,
		Swept:                  swept,
		PremiumOffsetRay:       premiumOffsetRay,
		DrawnShares:            drawnShares,
		PremiumShares:          premiumShares,
		LiquidityFee:           liquidityFee,
		DrawnIndex:             drawnIndex,
		DrawnRate:              drawnRate,
		LastUpdateTimestamp:    lastUpdateTimestamp,
		Underlying:             underlying,
		IRStrategy:             irStrategy,
		ReinvestmentController: reinvestmentController,
		FeeReceiver:            feeReceiver,
		DeficitRay:             deficitRay,
	}, nil
}

// EncodeGetAssetConfig returns the calldata for getAssetConfig(assetId).
func EncodeGetAssetConfig(assetID *big.Int) ([]byte, error) {
	data, err := getAssetConfigFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetConfig: %w", err)
	}
	return data, nil
}

// DecodeGetAssetConfig decodes the return data of getAssetConfig.
func DecodeGetAssetConfig(data []byte) (*HubAssetConfig, error) {
	fields, err := getAssetConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetConfig: %w", err)
	}
	if len(fields) != 4 {
		return nil, fmt.Errorf("aavev4: decodeGetAssetConfig: expected 4 fields, got %d", len(fields))
	}

	feeReceiver, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetConfig: unexpected decoded type for feeReceiver: %T", fields[0])
	}
	liquidityFee, ok := fields[1].(uint16)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetConfig: unexpected decoded type for liquidityFee: %T", fields[1])
	}
	irStrategy, ok := fields[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetConfig: unexpected decoded type for irStrategy: %T", fields[2])
	}
	reinvestmentController, ok := fields[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetConfig: unexpected decoded type for reinvestmentController: %T", fields[3])
	}

	return &HubAssetConfig{
		FeeReceiver:            feeReceiver,
		LiquidityFee:           liquidityFee,
		IRStrategy:             irStrategy,
		ReinvestmentController: reinvestmentController,
	}, nil
}

// EncodeGetAssetID returns the calldata for getAssetId(underlying).
func EncodeGetAssetID(underlying *types.Address) ([]byte, error) {
	data, err := getAssetIDFn.EncodeCall(underlying)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetID: %w", err)
	}
	return data, nil
}

// DecodeGetAssetID decodes the return data of getAssetId.
func DecodeGetAssetID(data []byte) (*big.Int, error) {
	out, err := getAssetIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetID: %w", err)
	}
	return out, nil
}

// EncodeIsUnderlyingListed returns the calldata for isUnderlyingListed(underlying).
func EncodeIsUnderlyingListed(underlying *types.Address) ([]byte, error) {
	data, err := isUnderlyingListedFn.EncodeCall(underlying)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeIsUnderlyingListed: %w", err)
	}
	return data, nil
}

// DecodeIsUnderlyingListed decodes the return data of isUnderlyingListed.
func DecodeIsUnderlyingListed(data []byte) (bool, error) {
	out, err := isUnderlyingListedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev4: decodeIsUnderlyingListed: %w", err)
	}
	return out, nil
}

// EncodeGetAssetUnderlyingAndDecimals returns the calldata for getAssetUnderlyingAndDecimals(assetId).
func EncodeGetAssetUnderlyingAndDecimals(assetID *big.Int) ([]byte, error) {
	data, err := getAssetUnderlyingAndDecimalsFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetUnderlyingAndDecimals: %w", err)
	}
	return data, nil
}

// DecodeGetAssetUnderlyingAndDecimals decodes the pair getAssetUnderlyingAndDecimals returns.
func DecodeGetAssetUnderlyingAndDecimals(data []byte) (*UnderlyingAndDecimals, error) {
	vals, err := getAssetUnderlyingAndDecimalsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetUnderlyingAndDecimals: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetAssetUnderlyingAndDecimals: expected 2 return values, got %d", len(vals))
	}

	underlying, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetUnderlyingAndDecimals: unexpected decoded type for underlying: %T", vals[0])
	}
	decimals, ok := vals[1].(uint8)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetUnderlyingAndDecimals: unexpected decoded type for decimals: %T", vals[1])
	}

	return NewUnderlyingAndDecimals(underlying, decimals), nil
}

// EncodeGetAddedAssets returns the calldata for getAddedAssets(assetId).
func EncodeGetAddedAssets(assetID *big.Int) ([]byte, error) {
	data, err := getAddedAssetsFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAddedAssets: %w", err)
	}
	return data, nil
}

// DecodeGetAddedAssets decodes the return data of getAddedAssets.
func DecodeGetAddedAssets(data []byte) (*big.Int, error) {
	out, err := getAddedAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAddedAssets: %w", err)
	}
	return out, nil
}

// EncodeGetAddedShares returns the calldata for getAddedShares(assetId).
func EncodeGetAddedShares(assetID *big.Int) ([]byte, error) {
	data, err := getAddedSharesFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAddedShares: %w", err)
	}
	return data, nil
}

// DecodeGetAddedShares decodes the return data of getAddedShares.
func DecodeGetAddedShares(data []byte) (*big.Int, error) {
	out, err := getAddedSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAddedShares: %w", err)
	}
	return out, nil
}

// EncodeGetAssetAccruedFees returns the calldata for getAssetAccruedFees(assetId).
func EncodeGetAssetAccruedFees(assetID *big.Int) ([]byte, error) {
	data, err := getAssetAccruedFeesFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetAccruedFees: %w", err)
	}
	return data, nil
}

// DecodeGetAssetAccruedFees decodes the return data of getAssetAccruedFees.
func DecodeGetAssetAccruedFees(data []byte) (*big.Int, error) {
	out, err := getAssetAccruedFeesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetAccruedFees: %w", err)
	}
	return out, nil
}

// EncodeGetAssetDeficitRay returns the calldata for getAssetDeficitRay(assetId).
func EncodeGetAssetDeficitRay(assetID *big.Int) ([]byte, error) {
	data, err := getAssetDeficitRayFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetDeficitRay: %w", err)
	}
	return data, nil
}

// DecodeGetAssetDeficitRay decodes the return data of getAssetDeficitRay.
func DecodeGetAssetDeficitRay(data []byte) (*big.Int, error) {
	out, err := getAssetDeficitRayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetDeficitRay: %w", err)
	}
	return out, nil
}

// EncodeGetAssetDrawnIndex returns the calldata for getAssetDrawnIndex(assetId).
func EncodeGetAssetDrawnIndex(assetID *big.Int) ([]byte, error) {
	data, err := getAssetDrawnIndexFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetDrawnIndex: %w", err)
	}
	return data, nil
}

// DecodeGetAssetDrawnIndex decodes the return data of getAssetDrawnIndex.
func DecodeGetAssetDrawnIndex(data []byte) (*big.Int, error) {
	out, err := getAssetDrawnIndexFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetDrawnIndex: %w", err)
	}
	return out, nil
}

// EncodeGetAssetDrawnRate returns the calldata for getAssetDrawnRate(assetId).
func EncodeGetAssetDrawnRate(assetID *big.Int) ([]byte, error) {
	data, err := getAssetDrawnRateFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetDrawnRate: %w", err)
	}
	return data, nil
}

// DecodeGetAssetDrawnRate decodes the return data of getAssetDrawnRate.
func DecodeGetAssetDrawnRate(data []byte) (*big.Int, error) {
	out, err := getAssetDrawnRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetDrawnRate: %w", err)
	}
	return out, nil
}

// EncodeGetAssetDrawnShares returns the calldata for getAssetDrawnShares(assetId).
func EncodeGetAssetDrawnShares(assetID *big.Int) ([]byte, error) {
	data, err := getAssetDrawnSharesFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetDrawnShares: %w", err)
	}
	return data, nil
}

// DecodeGetAssetDrawnShares decodes the return data of getAssetDrawnShares.
func DecodeGetAssetDrawnShares(data []byte) (*big.Int, error) {
	out, err := getAssetDrawnSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetDrawnShares: %w", err)
	}
	return out, nil
}

// EncodeGetAssetLiquidity returns the calldata for getAssetLiquidity(assetId).
func EncodeGetAssetLiquidity(assetID *big.Int) ([]byte, error) {
	data, err := getAssetLiquidityFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetLiquidity: %w", err)
	}
	return data, nil
}

// DecodeGetAssetLiquidity decodes the return data of getAssetLiquidity.
func DecodeGetAssetLiquidity(data []byte) (*big.Int, error) {
	out, err := getAssetLiquidityFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetLiquidity: %w", err)
	}
	return out, nil
}

// EncodeGetAssetOwed returns the calldata for getAssetOwed(assetId).
func EncodeGetAssetOwed(assetID *big.Int) ([]byte, error) {
	data, err := getAssetOwedFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetOwed: %w", err)
	}
	return data, nil
}

// DecodeGetAssetOwed decodes the pair getAssetOwed returns.
func DecodeGetAssetOwed(data []byte) (*Debt, error) {
	vals, err := getAssetOwedFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetOwed: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetAssetOwed: expected 2 return values, got %d", len(vals))
	}

	drawn, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetOwed: unexpected decoded type for drawn: %T", vals[0])
	}
	premium, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetOwed: unexpected decoded type for premium: %T", vals[1])
	}

	return NewDebt(drawn, premium), nil
}

// EncodeGetAssetPremiumData returns the calldata for getAssetPremiumData(assetId).
func EncodeGetAssetPremiumData(assetID *big.Int) ([]byte, error) {
	data, err := getAssetPremiumDataFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetPremiumData: %w", err)
	}
	return data, nil
}

// DecodeGetAssetPremiumData decodes the pair getAssetPremiumData returns.
func DecodeGetAssetPremiumData(data []byte) (*PremiumData, error) {
	vals, err := getAssetPremiumDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetPremiumData: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetAssetPremiumData: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetPremiumData: unexpected decoded type for shares: %T", vals[0])
	}
	offsetRay, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetAssetPremiumData: unexpected decoded type for offsetRay: %T", vals[1])
	}

	return NewPremiumData(shares, offsetRay), nil
}

// EncodeGetAssetPremiumRay returns the calldata for getAssetPremiumRay(assetId).
func EncodeGetAssetPremiumRay(assetID *big.Int) ([]byte, error) {
	data, err := getAssetPremiumRayFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetPremiumRay: %w", err)
	}
	return data, nil
}

// DecodeGetAssetPremiumRay decodes the return data of getAssetPremiumRay.
func DecodeGetAssetPremiumRay(data []byte) (*big.Int, error) {
	out, err := getAssetPremiumRayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetPremiumRay: %w", err)
	}
	return out, nil
}

// EncodeGetAssetSwept returns the calldata for getAssetSwept(assetId).
func EncodeGetAssetSwept(assetID *big.Int) ([]byte, error) {
	data, err := getAssetSweptFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetSwept: %w", err)
	}
	return data, nil
}

// DecodeGetAssetSwept decodes the return data of getAssetSwept.
func DecodeGetAssetSwept(data []byte) (*big.Int, error) {
	out, err := getAssetSweptFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetSwept: %w", err)
	}
	return out, nil
}

// EncodeGetAssetTotalOwed returns the calldata for getAssetTotalOwed(assetId).
func EncodeGetAssetTotalOwed(assetID *big.Int) ([]byte, error) {
	data, err := getAssetTotalOwedFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetAssetTotalOwed: %w", err)
	}
	return data, nil
}

// DecodeGetAssetTotalOwed decodes the return data of getAssetTotalOwed.
func DecodeGetAssetTotalOwed(data []byte) (*big.Int, error) {
	out, err := getAssetTotalOwedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetAssetTotalOwed: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeCount returns the calldata for getSpokeCount(assetId).
func EncodeGetSpokeCount(assetID *big.Int) ([]byte, error) {
	data, err := getSpokeCountFn.EncodeCall(assetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeCount: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeCount decodes the return data of getSpokeCount.
func DecodeGetSpokeCount(data []byte) (*big.Int, error) {
	out, err := getSpokeCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeCount: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeAddress returns the calldata for getSpokeAddress(assetId, index).
func EncodeGetSpokeAddress(assetID *big.Int, index *big.Int) ([]byte, error) {
	data, err := getSpokeAddressFn.EncodeCall(assetID, index)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeAddress: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeAddress decodes the return data of getSpokeAddress.
func DecodeGetSpokeAddress(data []byte) (*types.Address, error) {
	out, err := getSpokeAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeAddress: %w", err)
	}
	return out, nil
}

// EncodeIsSpokeListed returns the calldata for isSpokeListed(assetId, spoke).
func EncodeIsSpokeListed(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := isSpokeListedFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeIsSpokeListed: %w", err)
	}
	return data, nil
}

// DecodeIsSpokeListed decodes the return data of isSpokeListed.
func DecodeIsSpokeListed(data []byte) (bool, error) {
	out, err := isSpokeListedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev4: decodeIsSpokeListed: %w", err)
	}
	return out, nil
}

// EncodeGetSpoke returns the calldata for getSpoke(assetId, spoke).
func EncodeGetSpoke(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpoke: %w", err)
	}
	return data, nil
}

// DecodeGetSpoke decodes the return data of getSpoke.
func DecodeGetSpoke(data []byte) (*HubSpoke, error) {
	fields, err := getSpokeFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: %w", err)
	}
	if len(fields) != 10 {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: expected 10 fields, got %d", len(fields))
	}

	drawnShares, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for drawnShares: %T", fields[0])
	}
	premiumShares, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for premiumShares: %T", fields[1])
	}
	premiumOffsetRay, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for premiumOffsetRay: %T", fields[2])
	}
	addedShares, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for addedShares: %T", fields[3])
	}
	addCap, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for addCap: %T", fields[4])
	}
	drawCap, ok := fields[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for drawCap: %T", fields[5])
	}
	riskPremiumThreshold, ok := fields[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for riskPremiumThreshold: %T", fields[6])
	}
	active, ok := fields[7].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for active: %T", fields[7])
	}
	halted, ok := fields[8].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for halted: %T", fields[8])
	}
	deficitRay, ok := fields[9].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpoke: unexpected decoded type for deficitRay: %T", fields[9])
	}

	return &HubSpoke{
		DrawnShares:          drawnShares,
		PremiumShares:        premiumShares,
		PremiumOffsetRay:     premiumOffsetRay,
		AddedShares:          addedShares,
		AddCap:               addCap,
		DrawCap:              drawCap,
		RiskPremiumThreshold: riskPremiumThreshold,
		Active:               active,
		Halted:               halted,
		DeficitRay:           deficitRay,
	}, nil
}

// EncodeGetSpokeConfig returns the calldata for getSpokeConfig(assetId, spoke).
func EncodeGetSpokeConfig(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeConfigFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeConfig: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeConfig decodes the return data of getSpokeConfig.
func DecodeGetSpokeConfig(data []byte) (*HubSpokeConfig, error) {
	fields, err := getSpokeConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: expected 5 fields, got %d", len(fields))
	}

	addCap, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: unexpected decoded type for addCap: %T", fields[0])
	}
	drawCap, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: unexpected decoded type for drawCap: %T", fields[1])
	}
	riskPremiumThreshold, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: unexpected decoded type for riskPremiumThreshold: %T", fields[2])
	}
	active, ok := fields[3].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: unexpected decoded type for active: %T", fields[3])
	}
	halted, ok := fields[4].(bool)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeConfig: unexpected decoded type for halted: %T", fields[4])
	}

	return &HubSpokeConfig{
		AddCap:               addCap,
		DrawCap:              drawCap,
		RiskPremiumThreshold: riskPremiumThreshold,
		Active:               active,
		Halted:               halted,
	}, nil
}

// EncodeGetSpokeAddedAssets returns the calldata for getSpokeAddedAssets(assetId, spoke).
func EncodeGetSpokeAddedAssets(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeAddedAssetsFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeAddedAssets: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeAddedAssets decodes the return data of getSpokeAddedAssets.
func DecodeGetSpokeAddedAssets(data []byte) (*big.Int, error) {
	out, err := getSpokeAddedAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeAddedAssets: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeAddedShares returns the calldata for getSpokeAddedShares(assetId, spoke).
func EncodeGetSpokeAddedShares(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeAddedSharesFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeAddedShares: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeAddedShares decodes the return data of getSpokeAddedShares.
func DecodeGetSpokeAddedShares(data []byte) (*big.Int, error) {
	out, err := getSpokeAddedSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeAddedShares: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeDeficitRay returns the calldata for getSpokeDeficitRay(assetId, spoke).
func EncodeGetSpokeDeficitRay(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeDeficitRayFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeDeficitRay: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeDeficitRay decodes the return data of getSpokeDeficitRay.
func DecodeGetSpokeDeficitRay(data []byte) (*big.Int, error) {
	out, err := getSpokeDeficitRayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeDeficitRay: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeDrawnShares returns the calldata for getSpokeDrawnShares(assetId, spoke).
func EncodeGetSpokeDrawnShares(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeDrawnSharesFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeDrawnShares: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeDrawnShares decodes the return data of getSpokeDrawnShares.
func DecodeGetSpokeDrawnShares(data []byte) (*big.Int, error) {
	out, err := getSpokeDrawnSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeDrawnShares: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeOwed returns the calldata for getSpokeOwed(assetId, spoke).
func EncodeGetSpokeOwed(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeOwedFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeOwed: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeOwed decodes the pair getSpokeOwed returns.
func DecodeGetSpokeOwed(data []byte) (*Debt, error) {
	vals, err := getSpokeOwedFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeOwed: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeOwed: expected 2 return values, got %d", len(vals))
	}

	drawn, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeOwed: unexpected decoded type for drawn: %T", vals[0])
	}
	premium, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeOwed: unexpected decoded type for premium: %T", vals[1])
	}

	return NewDebt(drawn, premium), nil
}

// EncodeGetSpokePremiumData returns the calldata for getSpokePremiumData(assetId, spoke).
func EncodeGetSpokePremiumData(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokePremiumDataFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokePremiumData: %w", err)
	}
	return data, nil
}

// DecodeGetSpokePremiumData decodes the pair getSpokePremiumData returns.
func DecodeGetSpokePremiumData(data []byte) (*PremiumData, error) {
	vals, err := getSpokePremiumDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokePremiumData: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeGetSpokePremiumData: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokePremiumData: unexpected decoded type for shares: %T", vals[0])
	}
	offsetRay, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeGetSpokePremiumData: unexpected decoded type for offsetRay: %T", vals[1])
	}

	return NewPremiumData(shares, offsetRay), nil
}

// EncodeGetSpokePremiumRay returns the calldata for getSpokePremiumRay(assetId, spoke).
func EncodeGetSpokePremiumRay(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokePremiumRayFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokePremiumRay: %w", err)
	}
	return data, nil
}

// DecodeGetSpokePremiumRay decodes the return data of getSpokePremiumRay.
func DecodeGetSpokePremiumRay(data []byte) (*big.Int, error) {
	out, err := getSpokePremiumRayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokePremiumRay: %w", err)
	}
	return out, nil
}

// EncodeGetSpokeTotalOwed returns the calldata for getSpokeTotalOwed(assetId, spoke).
func EncodeGetSpokeTotalOwed(assetID *big.Int, spoke *types.Address) ([]byte, error) {
	data, err := getSpokeTotalOwedFn.EncodeCall(assetID, spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeGetSpokeTotalOwed: %w", err)
	}
	return data, nil
}

// DecodeGetSpokeTotalOwed decodes the return data of getSpokeTotalOwed.
func DecodeGetSpokeTotalOwed(data []byte) (*big.Int, error) {
	out, err := getSpokeTotalOwedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeGetSpokeTotalOwed: %w", err)
	}
	return out, nil
}

// EncodePreviewAddByAssets returns the calldata for previewAddByAssets(assetId, assets).
func EncodePreviewAddByAssets(assetID *big.Int, assets *big.Int) ([]byte, error) {
	data, err := previewAddByAssetsFn.EncodeCall(assetID, assets)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewAddByAssets: %w", err)
	}
	return data, nil
}

// DecodePreviewAddByAssets decodes the return data of previewAddByAssets.
func DecodePreviewAddByAssets(data []byte) (*big.Int, error) {
	out, err := previewAddByAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewAddByAssets: %w", err)
	}
	return out, nil
}

// EncodePreviewAddByShares returns the calldata for previewAddByShares(assetId, shares).
func EncodePreviewAddByShares(assetID *big.Int, shares *big.Int) ([]byte, error) {
	data, err := previewAddBySharesFn.EncodeCall(assetID, shares)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewAddByShares: %w", err)
	}
	return data, nil
}

// DecodePreviewAddByShares decodes the return data of previewAddByShares.
func DecodePreviewAddByShares(data []byte) (*big.Int, error) {
	out, err := previewAddBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewAddByShares: %w", err)
	}
	return out, nil
}

// EncodePreviewRemoveByAssets returns the calldata for previewRemoveByAssets(assetId, assets).
func EncodePreviewRemoveByAssets(assetID *big.Int, assets *big.Int) ([]byte, error) {
	data, err := previewRemoveByAssetsFn.EncodeCall(assetID, assets)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewRemoveByAssets: %w", err)
	}
	return data, nil
}

// DecodePreviewRemoveByAssets decodes the return data of previewRemoveByAssets.
func DecodePreviewRemoveByAssets(data []byte) (*big.Int, error) {
	out, err := previewRemoveByAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewRemoveByAssets: %w", err)
	}
	return out, nil
}

// EncodePreviewRemoveByShares returns the calldata for previewRemoveByShares(assetId, shares).
func EncodePreviewRemoveByShares(assetID *big.Int, shares *big.Int) ([]byte, error) {
	data, err := previewRemoveBySharesFn.EncodeCall(assetID, shares)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewRemoveByShares: %w", err)
	}
	return data, nil
}

// DecodePreviewRemoveByShares decodes the return data of previewRemoveByShares.
func DecodePreviewRemoveByShares(data []byte) (*big.Int, error) {
	out, err := previewRemoveBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewRemoveByShares: %w", err)
	}
	return out, nil
}

// EncodePreviewDrawByAssets returns the calldata for previewDrawByAssets(assetId, assets).
func EncodePreviewDrawByAssets(assetID *big.Int, assets *big.Int) ([]byte, error) {
	data, err := previewDrawByAssetsFn.EncodeCall(assetID, assets)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewDrawByAssets: %w", err)
	}
	return data, nil
}

// DecodePreviewDrawByAssets decodes the return data of previewDrawByAssets.
func DecodePreviewDrawByAssets(data []byte) (*big.Int, error) {
	out, err := previewDrawByAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewDrawByAssets: %w", err)
	}
	return out, nil
}

// EncodePreviewDrawByShares returns the calldata for previewDrawByShares(assetId, shares).
func EncodePreviewDrawByShares(assetID *big.Int, shares *big.Int) ([]byte, error) {
	data, err := previewDrawBySharesFn.EncodeCall(assetID, shares)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewDrawByShares: %w", err)
	}
	return data, nil
}

// DecodePreviewDrawByShares decodes the return data of previewDrawByShares.
func DecodePreviewDrawByShares(data []byte) (*big.Int, error) {
	out, err := previewDrawBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewDrawByShares: %w", err)
	}
	return out, nil
}

// EncodePreviewRestoreByAssets returns the calldata for previewRestoreByAssets(assetId, assets).
func EncodePreviewRestoreByAssets(assetID *big.Int, assets *big.Int) ([]byte, error) {
	data, err := previewRestoreByAssetsFn.EncodeCall(assetID, assets)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewRestoreByAssets: %w", err)
	}
	return data, nil
}

// DecodePreviewRestoreByAssets decodes the return data of previewRestoreByAssets.
func DecodePreviewRestoreByAssets(data []byte) (*big.Int, error) {
	out, err := previewRestoreByAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewRestoreByAssets: %w", err)
	}
	return out, nil
}

// EncodePreviewRestoreByShares returns the calldata for previewRestoreByShares(assetId, shares).
func EncodePreviewRestoreByShares(assetID *big.Int, shares *big.Int) ([]byte, error) {
	data, err := previewRestoreBySharesFn.EncodeCall(assetID, shares)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodePreviewRestoreByShares: %w", err)
	}
	return data, nil
}

// DecodePreviewRestoreByShares decodes the return data of previewRestoreByShares.
func DecodePreviewRestoreByShares(data []byte) (*big.Int, error) {
	out, err := previewRestoreBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePreviewRestoreByShares: %w", err)
	}
	return out, nil
}
