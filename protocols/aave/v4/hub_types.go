package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// HubRequest is the input of a Hub's parameterless getters on Contract.
type HubRequest struct {
	Contract *types.Address
}

func NewHubRequest(contract *types.Address) *HubRequest {
	return &HubRequest{
		Contract: contract,
	}
}

func (r *HubRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// HubAssetRequest is the input of a Hub's per-asset getters for AssetID on Contract.
type HubAssetRequest struct {
	Contract *types.Address
	AssetID  *big.Int
}

func NewHubAssetRequest(contract *types.Address, assetID *big.Int) *HubAssetRequest {
	return &HubAssetRequest{
		Contract: contract,
		AssetID:  assetID,
	}
}

func (r *HubAssetRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.AssetID == nil {
		return fmt.Errorf("%w: assetId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.AssetID, 256) {
		return fmt.Errorf("%w: assetId is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// HubAssetSpokeRequest is the input of a Hub's per-spoke getters for Spoke under AssetID on Contract.
type HubAssetSpokeRequest struct {
	Contract *types.Address
	AssetID  *big.Int
	Spoke    *types.Address
}

func NewHubAssetSpokeRequest(contract *types.Address, assetID *big.Int, spoke *types.Address) *HubAssetSpokeRequest {
	return &HubAssetSpokeRequest{
		Contract: contract,
		AssetID:  assetID,
		Spoke:    spoke,
	}
}

func (r *HubAssetSpokeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.AssetID == nil {
		return fmt.Errorf("%w: assetId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.AssetID, 256) {
		return fmt.Errorf("%w: assetId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Spoke == nil {
		return fmt.Errorf("%w: spoke is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// HubUnderlyingRequest is the input of getAssetId and isUnderlyingListed for Underlying on Contract.
type HubUnderlyingRequest struct {
	Contract   *types.Address
	Underlying *types.Address
}

func NewHubUnderlyingRequest(contract, underlying *types.Address) *HubUnderlyingRequest {
	return &HubUnderlyingRequest{
		Contract:   contract,
		Underlying: underlying,
	}
}

func (r *HubUnderlyingRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Underlying == nil {
		return fmt.Errorf("%w: underlying is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetSpokeAddressRequest is the input of getSpokeAddress for spoke Index under AssetID on Contract.
type GetSpokeAddressRequest struct {
	Contract *types.Address
	AssetID  *big.Int
	Index    *big.Int
}

func NewGetSpokeAddressRequest(contract *types.Address, assetID, index *big.Int) *GetSpokeAddressRequest {
	return &GetSpokeAddressRequest{
		Contract: contract,
		AssetID:  assetID,
		Index:    index,
	}
}

func (r *GetSpokeAddressRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.AssetID == nil {
		return fmt.Errorf("%w: assetId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.AssetID, 256) {
		return fmt.Errorf("%w: assetId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// HubPreviewRequest is the input of a Hub's preview getters converting Amount assets or shares of AssetID on Contract.
type HubPreviewRequest struct {
	Contract *types.Address
	AssetID  *big.Int
	Amount   *big.Int
}

func NewHubPreviewRequest(contract *types.Address, assetID, amount *big.Int) *HubPreviewRequest {
	return &HubPreviewRequest{
		Contract: contract,
		AssetID:  assetID,
		Amount:   amount,
	}
}

func (r *HubPreviewRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.AssetID == nil {
		return fmt.Errorf("%w: assetId is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.AssetID, 256) {
		return fmt.Errorf("%w: assetId is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// HubAsset is getAsset's struct, where PremiumOffsetRay is signed and DrawnIndex, DrawnRate and LastUpdateTimestamp may lag.
type HubAsset struct {
	Liquidity              *big.Int
	RealizedFees           *big.Int
	Decimals               uint8
	AddedShares            *big.Int
	Swept                  *big.Int
	PremiumOffsetRay       *big.Int
	DrawnShares            *big.Int
	PremiumShares          *big.Int
	LiquidityFee           uint16
	DrawnIndex             *big.Int
	DrawnRate              *big.Int
	LastUpdateTimestamp    *big.Int
	Underlying             *types.Address
	IRStrategy             *types.Address
	ReinvestmentController *types.Address
	FeeReceiver            *types.Address
	DeficitRay             *big.Int
}

// Validate checks that every amount is set and fits its uint120, int200, uint200, uint96 or uint40 slot, as IHub.Asset stores them.
func (a *HubAsset) Validate() error {
	if a == nil {
		return fmt.Errorf("%w: asset is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(a.Liquidity, 120) {
		return fmt.Errorf("%w: liquidity %v is not a uint120", bind.ErrInvalidRequest, a.Liquidity)
	}

	if !ops.IsUint(a.RealizedFees, 120) {
		return fmt.Errorf("%w: realized fees %v are not a uint120", bind.ErrInvalidRequest, a.RealizedFees)
	}

	if !ops.IsUint(a.AddedShares, 120) {
		return fmt.Errorf("%w: added shares %v are not a uint120", bind.ErrInvalidRequest, a.AddedShares)
	}

	if !ops.IsUint(a.Swept, 120) {
		return fmt.Errorf("%w: swept %v is not a uint120", bind.ErrInvalidRequest, a.Swept)
	}

	if !ops.IsInt(a.PremiumOffsetRay, 200) {
		return fmt.Errorf("%w: premium offset %v is not an int200", bind.ErrInvalidRequest, a.PremiumOffsetRay)
	}

	if !ops.IsUint(a.DrawnShares, 120) {
		return fmt.Errorf("%w: drawn shares %v are not a uint120", bind.ErrInvalidRequest, a.DrawnShares)
	}

	if !ops.IsUint(a.PremiumShares, 120) {
		return fmt.Errorf("%w: premium shares %v are not a uint120", bind.ErrInvalidRequest, a.PremiumShares)
	}

	if !ops.IsUint(a.DrawnIndex, 120) {
		return fmt.Errorf("%w: drawn index %v is not a uint120", bind.ErrInvalidRequest, a.DrawnIndex)
	}

	if !ops.IsUint(a.DrawnRate, 96) {
		return fmt.Errorf("%w: drawn rate %v is not a uint96", bind.ErrInvalidRequest, a.DrawnRate)
	}

	if !ops.IsUint(a.LastUpdateTimestamp, 40) {
		return fmt.Errorf("%w: last update %v is not a uint40", bind.ErrInvalidRequest, a.LastUpdateTimestamp)
	}

	if !ops.IsUint(a.DeficitRay, 200) {
		return fmt.Errorf("%w: deficit %v is not a uint200", bind.ErrInvalidRequest, a.DeficitRay)
	}

	return nil
}

// HubAssetConfig is getAssetConfig's struct, with LiquidityFee in BPS.
type HubAssetConfig struct {
	FeeReceiver            *types.Address
	LiquidityFee           uint16
	IRStrategy             *types.Address
	ReinvestmentController *types.Address
}

// HubSpoke is getSpoke's struct, where caps are whole asset units and PremiumOffsetRay is signed.
type HubSpoke struct {
	DrawnShares          *big.Int
	PremiumShares        *big.Int
	PremiumOffsetRay     *big.Int
	AddedShares          *big.Int
	AddCap               *big.Int
	DrawCap              *big.Int
	RiskPremiumThreshold *big.Int
	Active               bool
	Halted               bool
	DeficitRay           *big.Int
}

// HubSpokeConfig is getSpokeConfig's struct, where caps are whole asset units and RiskPremiumThreshold is BPS.
type HubSpokeConfig struct {
	AddCap               *big.Int
	DrawCap              *big.Int
	RiskPremiumThreshold *big.Int
	Active               bool
	Halted               bool
}

// PremiumData is the premium shares and signed RAY-scaled premium offset from getAssetPremiumData or getSpokePremiumData.
type PremiumData struct {
	Shares    *big.Int
	OffsetRay *big.Int
}

func NewPremiumData(shares, offsetRay *big.Int) *PremiumData {
	return &PremiumData{
		Shares:    shares,
		OffsetRay: offsetRay,
	}
}

// UnderlyingAndDecimals is getAssetUnderlyingAndDecimals's pair.
type UnderlyingAndDecimals struct {
	Underlying *types.Address
	Decimals   uint8
}

func NewUnderlyingAndDecimals(underlying *types.Address, decimals uint8) *UnderlyingAndDecimals {
	return &UnderlyingAndDecimals{
		Underlying: underlying,
		Decimals:   decimals,
	}
}
