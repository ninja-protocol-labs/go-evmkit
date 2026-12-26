package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IHubReader = (*HubReader)(nil)

// IHubReader is the read surface of IHub.
type IHubReader interface {
	GetMaxAllowedSpokeCap(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*big.Int, error)
	GetMaxAllowedUnderlyingDecimals(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (uint8, error)
	GetMaxRiskPremiumThreshold(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*big.Int, error)
	GetMinAllowedUnderlyingDecimals(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (uint8, error)
	GetAuthority(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*types.Address, error)
	GetAssetCount(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*big.Int, error)
	GetAsset(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*HubAsset, error)
	GetAssetConfig(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*HubAssetConfig, error)
	GetAssetID(ctx context.Context, opts *bind.CallOptions, req *HubUnderlyingRequest) (*big.Int, error)
	IsUnderlyingListed(ctx context.Context, opts *bind.CallOptions, req *HubUnderlyingRequest) (bool, error)
	GetAssetUnderlyingAndDecimals(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*UnderlyingAndDecimals, error)
	GetAddedAssets(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAddedShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetAccruedFees(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetDeficitRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetDrawnIndex(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetDrawnRate(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetDrawnShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetLiquidity(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*Debt, error)
	GetAssetPremiumData(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*PremiumData, error)
	GetAssetPremiumRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetSwept(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetAssetTotalOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetSpokeCount(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error)
	GetSpokeAddress(ctx context.Context, opts *bind.CallOptions, req *GetSpokeAddressRequest) (*types.Address, error)
	IsSpokeListed(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (bool, error)
	GetSpoke(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*HubSpoke, error)
	GetSpokeConfig(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*HubSpokeConfig, error)
	GetSpokeAddedAssets(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error)
	GetSpokeAddedShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error)
	GetSpokeDeficitRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error)
	GetSpokeDrawnShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error)
	GetSpokeOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*Debt, error)
	GetSpokePremiumData(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*PremiumData, error)
	GetSpokePremiumRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error)
	GetSpokeTotalOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error)
	PreviewAddByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewAddByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewRemoveByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewRemoveByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewDrawByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewDrawByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewRestoreByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
	PreviewRestoreByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error)
}

// HubReader implements IHubReader over a Client.
type HubReader struct {
	c rpc.Client
}

// NewHubReader returns a HubReader calling contracts via c.
func NewHubReader(c rpc.Client) *HubReader {
	return &HubReader{
		c: c,
	}
}

// GetMaxAllowedSpokeCap returns the largest add or draw cap a spoke may get, in whole asset units.
func (r *HubReader) GetMaxAllowedSpokeCap(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: maxAllowedSpokeCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxAllowedSpokeCap())
	if err != nil {
		return nil, fmt.Errorf("aavev4: maxAllowedSpokeCap: %w", MapRevertError(err))
	}

	out, err := DecodeMaxAllowedSpokeCap(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: maxAllowedSpokeCap: %w", err)
	}

	return out, nil
}

// GetMaxAllowedUnderlyingDecimals returns the most decimals a listed underlying may have.
func (r *HubReader) GetMaxAllowedUnderlyingDecimals(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("aavev4: maxAllowedUnderlyingDecimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxAllowedUnderlyingDecimals())
	if err != nil {
		return 0, fmt.Errorf("aavev4: maxAllowedUnderlyingDecimals: %w", MapRevertError(err))
	}

	out, err := DecodeMaxAllowedUnderlyingDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: maxAllowedUnderlyingDecimals: %w", err)
	}

	return out, nil
}

// GetMaxRiskPremiumThreshold returns the largest risk premium threshold a spoke may get, in BPS.
func (r *HubReader) GetMaxRiskPremiumThreshold(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: maxRiskPremiumThreshold: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxRiskPremiumThreshold())
	if err != nil {
		return nil, fmt.Errorf("aavev4: maxRiskPremiumThreshold: %w", MapRevertError(err))
	}

	out, err := DecodeMaxRiskPremiumThreshold(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: maxRiskPremiumThreshold: %w", err)
	}

	return out, nil
}

// GetMinAllowedUnderlyingDecimals returns the fewest decimals a listed underlying may have.
func (r *HubReader) GetMinAllowedUnderlyingDecimals(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("aavev4: minAllowedUnderlyingDecimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinAllowedUnderlyingDecimals())
	if err != nil {
		return 0, fmt.Errorf("aavev4: minAllowedUnderlyingDecimals: %w", MapRevertError(err))
	}

	out, err := DecodeMinAllowedUnderlyingDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("aavev4: minAllowedUnderlyingDecimals: %w", err)
	}

	return out, nil
}

// GetAuthority returns the AccessManager guarding req.Contract.
func (r *HubReader) GetAuthority(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: authority: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAuthority())
	if err != nil {
		return nil, fmt.Errorf("aavev4: authority: %w", MapRevertError(err))
	}

	out, err := DecodeAuthority(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: authority: %w", err)
	}

	return out, nil
}

// GetAssetCount returns how many assets req.Contract lists, with IDs from 0.
func (r *HubReader) GetAssetCount(ctx context.Context, opts *bind.CallOptions, req *HubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetCount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetAssetCount())
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetCount: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetCount(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetCount: %w", err)
	}

	return out, nil
}

// GetAsset returns asset req.AssetID as stored, so the index, rate and timestamp may lag.
func (r *HubReader) GetAsset(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*HubAsset, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAsset: %w", err)
	}

	calldata, err := EncodeGetAsset(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAsset: %w", MapRevertError(err))
	}

	out, err := DecodeGetAsset(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAsset: %w", err)
	}

	return out, nil
}

// GetAssetConfig returns the fee and strategy config of asset req.AssetID.
func (r *HubReader) GetAssetConfig(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*HubAssetConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetConfig: %w", err)
	}

	calldata, err := EncodeGetAssetConfig(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetConfig: %w", err)
	}

	return out, nil
}

// GetAssetID returns the asset ID of req.Underlying, reverting with ErrAssetNotListed if unlisted.
func (r *HubReader) GetAssetID(ctx context.Context, opts *bind.CallOptions, req *HubUnderlyingRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetId: %w", err)
	}

	calldata, err := EncodeGetAssetID(req.Underlying)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetId: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetID(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetId: %w", err)
	}

	return out, nil
}

// IsUnderlyingListed reports whether req.Underlying is listed on req.Contract.
func (r *HubReader) IsUnderlyingListed(ctx context.Context, opts *bind.CallOptions, req *HubUnderlyingRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isUnderlyingListed: %w", err)
	}

	calldata, err := EncodeIsUnderlyingListed(req.Underlying)
	if err != nil {
		return false, fmt.Errorf("aavev4: isUnderlyingListed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isUnderlyingListed: %w", MapRevertError(err))
	}

	out, err := DecodeIsUnderlyingListed(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isUnderlyingListed: %w", err)
	}

	return out, nil
}

// GetAssetUnderlyingAndDecimals returns the underlying token and decimals of asset req.AssetID.
func (r *HubReader) GetAssetUnderlyingAndDecimals(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*UnderlyingAndDecimals, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetUnderlyingAndDecimals: %w", err)
	}

	calldata, err := EncodeGetAssetUnderlyingAndDecimals(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetUnderlyingAndDecimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetUnderlyingAndDecimals: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetUnderlyingAndDecimals(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetUnderlyingAndDecimals: %w", err)
	}

	return out, nil
}

// GetAddedAssets returns the assets supplied to asset req.AssetID, interest included.
func (r *HubReader) GetAddedAssets(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAddedAssets: %w", err)
	}

	calldata, err := EncodeGetAddedAssets(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAddedAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAddedAssets: %w", MapRevertError(err))
	}

	out, err := DecodeGetAddedAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAddedAssets: %w", err)
	}

	return out, nil
}

// GetAddedShares returns the supply shares of asset req.AssetID.
func (r *HubReader) GetAddedShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAddedShares: %w", err)
	}

	calldata, err := EncodeGetAddedShares(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAddedShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAddedShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetAddedShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAddedShares: %w", err)
	}

	return out, nil
}

// GetAssetAccruedFees returns the realized plus unrealized fees of asset req.AssetID.
func (r *HubReader) GetAssetAccruedFees(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetAccruedFees: %w", err)
	}

	calldata, err := EncodeGetAssetAccruedFees(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetAccruedFees: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetAccruedFees: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetAccruedFees(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetAccruedFees: %w", err)
	}

	return out, nil
}

// GetAssetDeficitRay returns the bad debt of asset req.AssetID, scaled by RAY.
func (r *HubReader) GetAssetDeficitRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDeficitRay: %w", err)
	}

	calldata, err := EncodeGetAssetDeficitRay(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDeficitRay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDeficitRay: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetDeficitRay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDeficitRay: %w", err)
	}

	return out, nil
}

// GetAssetDrawnIndex returns the drawn index of asset req.AssetID accrued to now, in RAY.
func (r *HubReader) GetAssetDrawnIndex(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnIndex: %w", err)
	}

	calldata, err := EncodeGetAssetDrawnIndex(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnIndex: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetDrawnIndex(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnIndex: %w", err)
	}

	return out, nil
}

// GetAssetDrawnRate returns the current drawn rate of asset req.AssetID, in RAY per year.
func (r *HubReader) GetAssetDrawnRate(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnRate: %w", err)
	}

	calldata, err := EncodeGetAssetDrawnRate(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnRate: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetDrawnRate(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnRate: %w", err)
	}

	return out, nil
}

// GetAssetDrawnShares returns the drawn shares of asset req.AssetID.
func (r *HubReader) GetAssetDrawnShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnShares: %w", err)
	}

	calldata, err := EncodeGetAssetDrawnShares(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetDrawnShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetDrawnShares: %w", err)
	}

	return out, nil
}

// GetAssetLiquidity returns the idle liquidity of asset req.AssetID.
func (r *HubReader) GetAssetLiquidity(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetLiquidity: %w", err)
	}

	calldata, err := EncodeGetAssetLiquidity(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetLiquidity: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetLiquidity: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetLiquidity(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetLiquidity: %w", err)
	}

	return out, nil
}

// GetAssetOwed returns the drawn and premium debt owed to asset req.AssetID.
func (r *HubReader) GetAssetOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*Debt, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetOwed: %w", err)
	}

	calldata, err := EncodeGetAssetOwed(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetOwed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetOwed: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetOwed(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetOwed: %w", err)
	}

	return out, nil
}

// GetAssetPremiumData returns the premium shares and signed premium offset of asset req.AssetID.
func (r *HubReader) GetAssetPremiumData(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*PremiumData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumData: %w", err)
	}

	calldata, err := EncodeGetAssetPremiumData(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumData: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetPremiumData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumData: %w", err)
	}

	return out, nil
}

// GetAssetPremiumRay returns the premium debt of asset req.AssetID, scaled by RAY.
func (r *HubReader) GetAssetPremiumRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumRay: %w", err)
	}

	calldata, err := EncodeGetAssetPremiumRay(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumRay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumRay: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetPremiumRay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetPremiumRay: %w", err)
	}

	return out, nil
}

// GetAssetSwept returns the liquidity of asset req.AssetID moved to its reinvestment controller.
func (r *HubReader) GetAssetSwept(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetSwept: %w", err)
	}

	calldata, err := EncodeGetAssetSwept(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetSwept: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetSwept: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetSwept(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetSwept: %w", err)
	}

	return out, nil
}

// GetAssetTotalOwed returns the drawn plus premium debt owed to asset req.AssetID.
func (r *HubReader) GetAssetTotalOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getAssetTotalOwed: %w", err)
	}

	calldata, err := EncodeGetAssetTotalOwed(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetTotalOwed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetTotalOwed: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetTotalOwed(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getAssetTotalOwed: %w", err)
	}

	return out, nil
}

// GetSpokeCount returns how many spokes asset req.AssetID lists.
func (r *HubReader) GetSpokeCount(ctx context.Context, opts *bind.CallOptions, req *HubAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeCount: %w", err)
	}

	calldata, err := EncodeGetSpokeCount(req.AssetID)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeCount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeCount: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeCount(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeCount: %w", err)
	}

	return out, nil
}

// GetSpokeAddress returns spoke req.Index of asset req.AssetID.
func (r *HubReader) GetSpokeAddress(ctx context.Context, opts *bind.CallOptions, req *GetSpokeAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddress: %w", err)
	}

	calldata, err := EncodeGetSpokeAddress(req.AssetID, req.Index)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddress: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddress: %w", err)
	}

	return out, nil
}

// IsSpokeListed reports whether req.Spoke is listed for asset req.AssetID.
func (r *HubReader) IsSpokeListed(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isSpokeListed: %w", err)
	}

	calldata, err := EncodeIsSpokeListed(req.AssetID, req.Spoke)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeListed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeListed: %w", MapRevertError(err))
	}

	out, err := DecodeIsSpokeListed(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeListed: %w", err)
	}

	return out, nil
}

// GetSpoke returns the stored data of req.Spoke for asset req.AssetID.
func (r *HubReader) GetSpoke(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*HubSpoke, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpoke: %w", err)
	}

	calldata, err := EncodeGetSpoke(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpoke: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpoke: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpoke(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpoke: %w", err)
	}

	return out, nil
}

// GetSpokeConfig returns the caps and flags of req.Spoke for asset req.AssetID.
func (r *HubReader) GetSpokeConfig(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*HubSpokeConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeConfig: %w", err)
	}

	calldata, err := EncodeGetSpokeConfig(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeConfig: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeConfig(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeConfig: %w", err)
	}

	return out, nil
}

// GetSpokeAddedAssets returns the assets req.Spoke supplied to asset req.AssetID, interest included.
func (r *HubReader) GetSpokeAddedAssets(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedAssets: %w", err)
	}

	calldata, err := EncodeGetSpokeAddedAssets(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedAssets: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeAddedAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedAssets: %w", err)
	}

	return out, nil
}

// GetSpokeAddedShares returns the supply shares of req.Spoke for asset req.AssetID.
func (r *HubReader) GetSpokeAddedShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedShares: %w", err)
	}

	calldata, err := EncodeGetSpokeAddedShares(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeAddedShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeAddedShares: %w", err)
	}

	return out, nil
}

// GetSpokeDeficitRay returns the bad debt req.Spoke reported for asset req.AssetID, scaled by RAY.
func (r *HubReader) GetSpokeDeficitRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDeficitRay: %w", err)
	}

	calldata, err := EncodeGetSpokeDeficitRay(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDeficitRay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDeficitRay: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeDeficitRay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDeficitRay: %w", err)
	}

	return out, nil
}

// GetSpokeDrawnShares returns the drawn shares of req.Spoke for asset req.AssetID.
func (r *HubReader) GetSpokeDrawnShares(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDrawnShares: %w", err)
	}

	calldata, err := EncodeGetSpokeDrawnShares(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDrawnShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDrawnShares: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeDrawnShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeDrawnShares: %w", err)
	}

	return out, nil
}

// GetSpokeOwed returns the drawn and premium debt req.Spoke owes to asset req.AssetID.
func (r *HubReader) GetSpokeOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*Debt, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeOwed: %w", err)
	}

	calldata, err := EncodeGetSpokeOwed(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeOwed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeOwed: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeOwed(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeOwed: %w", err)
	}

	return out, nil
}

// GetSpokePremiumData returns the premium shares and signed premium offset of req.Spoke for asset req.AssetID.
func (r *HubReader) GetSpokePremiumData(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*PremiumData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumData: %w", err)
	}

	calldata, err := EncodeGetSpokePremiumData(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumData: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokePremiumData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumData: %w", err)
	}

	return out, nil
}

// GetSpokePremiumRay returns the premium debt of req.Spoke for asset req.AssetID, scaled by RAY.
func (r *HubReader) GetSpokePremiumRay(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumRay: %w", err)
	}

	calldata, err := EncodeGetSpokePremiumRay(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumRay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumRay: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokePremiumRay(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokePremiumRay: %w", err)
	}

	return out, nil
}

// GetSpokeTotalOwed returns the drawn plus premium debt req.Spoke owes to asset req.AssetID.
func (r *HubReader) GetSpokeTotalOwed(ctx context.Context, opts *bind.CallOptions, req *HubAssetSpokeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeTotalOwed: %w", err)
	}

	calldata, err := EncodeGetSpokeTotalOwed(req.AssetID, req.Spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeTotalOwed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeTotalOwed: %w", MapRevertError(err))
	}

	out, err := DecodeGetSpokeTotalOwed(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: getSpokeTotalOwed: %w", err)
	}

	return out, nil
}

// PreviewAddByAssets returns the supply shares req.Amount assets mint, rounded down.
func (r *HubReader) PreviewAddByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByAssets: %w", err)
	}

	calldata, err := EncodePreviewAddByAssets(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByAssets: %w", MapRevertError(err))
	}

	out, err := DecodePreviewAddByAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByAssets: %w", err)
	}

	return out, nil
}

// PreviewAddByShares returns the assets needed to mint req.Amount supply shares, rounded up.
func (r *HubReader) PreviewAddByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByShares: %w", err)
	}

	calldata, err := EncodePreviewAddByShares(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByShares: %w", MapRevertError(err))
	}

	out, err := DecodePreviewAddByShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewAddByShares: %w", err)
	}

	return out, nil
}

// PreviewRemoveByAssets returns the supply shares burned to remove req.Amount assets, rounded up.
func (r *HubReader) PreviewRemoveByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByAssets: %w", err)
	}

	calldata, err := EncodePreviewRemoveByAssets(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByAssets: %w", MapRevertError(err))
	}

	out, err := DecodePreviewRemoveByAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByAssets: %w", err)
	}

	return out, nil
}

// PreviewRemoveByShares returns the assets req.Amount supply shares remove, rounded down.
func (r *HubReader) PreviewRemoveByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByShares: %w", err)
	}

	calldata, err := EncodePreviewRemoveByShares(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByShares: %w", MapRevertError(err))
	}

	out, err := DecodePreviewRemoveByShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByShares: %w", err)
	}

	return out, nil
}

// PreviewDrawByAssets returns the drawn shares req.Amount borrowed assets add, rounded up.
func (r *HubReader) PreviewDrawByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w", err)
	}

	calldata, err := EncodePreviewDrawByAssets(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w", MapRevertError(err))
	}

	out, err := DecodePreviewDrawByAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w", err)
	}

	return out, nil
}

// PreviewDrawByShares returns the assets req.Amount drawn shares borrow, rounded down.
func (r *HubReader) PreviewDrawByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w", err)
	}

	calldata, err := EncodePreviewDrawByShares(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w", MapRevertError(err))
	}

	out, err := DecodePreviewDrawByShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w", err)
	}

	return out, nil
}

// PreviewRestoreByAssets returns the drawn shares req.Amount repaid assets clear, rounded down.
func (r *HubReader) PreviewRestoreByAssets(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w", err)
	}

	calldata, err := EncodePreviewRestoreByAssets(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w", MapRevertError(err))
	}

	out, err := DecodePreviewRestoreByAssets(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w", err)
	}

	return out, nil
}

// PreviewRestoreByShares returns the assets needed to clear req.Amount drawn shares, rounded up.
func (r *HubReader) PreviewRestoreByShares(ctx context.Context, opts *bind.CallOptions, req *HubPreviewRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w", err)
	}

	calldata, err := EncodePreviewRestoreByShares(req.AssetID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w", MapRevertError(err))
	}

	out, err := DecodePreviewRestoreByShares(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w", err)
	}

	return out, nil
}
