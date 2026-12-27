package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

// HubAssetState is a Hub asset accrued to a timestamp, holding the drawn index and added totals every preview reads.
type HubAssetState struct {
	DrawnIndex  *big.Int
	AddedAssets *big.Int
	AddedShares *big.Int
}

// PreviewAddByAssets returns previewAddByAssets: the added shares assets mint, rounded down.
func (s *HubAssetState) PreviewAddByAssets(assets *big.Int) (*big.Int, error) {
	if s == nil {
		return nil, fmt.Errorf("aavev4: previewAddByAssets: %w: state is nil", core.ErrInvalidRequest)
	}
	return ToSharesDown(assets, s.AddedAssets, s.AddedShares)
}

// PreviewAddByShares returns previewAddByShares: the assets shares cost to add, rounded up.
func (s *HubAssetState) PreviewAddByShares(shares *big.Int) (*big.Int, error) {
	if s == nil {
		return nil, fmt.Errorf("aavev4: previewAddByShares: %w: state is nil", core.ErrInvalidRequest)
	}
	return ToAssetsUp(shares, s.AddedAssets, s.AddedShares)
}

// PreviewRemoveByAssets returns previewRemoveByAssets: the added shares removing assets burns, rounded up.
func (s *HubAssetState) PreviewRemoveByAssets(assets *big.Int) (*big.Int, error) {
	if s == nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByAssets: %w: state is nil", core.ErrInvalidRequest)
	}
	return ToSharesUp(assets, s.AddedAssets, s.AddedShares)
}

// PreviewRemoveByShares returns previewRemoveByShares: the assets shares are worth, rounded down, which getUserSuppliedAssets reports.
func (s *HubAssetState) PreviewRemoveByShares(shares *big.Int) (*big.Int, error) {
	if s == nil {
		return nil, fmt.Errorf("aavev4: previewRemoveByShares: %w: state is nil", core.ErrInvalidRequest)
	}
	return ToAssetsDown(shares, s.AddedAssets, s.AddedShares)
}

// PreviewDrawByAssets returns previewDrawByAssets: the drawn shares borrowing assets mints, assets*RAY/index rounded up.
func (s *HubAssetState) PreviewDrawByAssets(assets *big.Int) (*big.Int, error) {
	if s == nil || !ops.IsUint(s.DrawnIndex, 256) {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w: state is nil or its drawn index is not a uint256", core.ErrInvalidRequest)
	}
	if assets == nil || !ops.IsUint(assets, 256) {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w: assets %v are not a uint256", core.ErrInvalidRequest, assets)
	}
	v, ok := ops.MulDivUint256(assets, ray, s.DrawnIndex, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: previewDrawByAssets: %w: %s over index %s overflows or divides by zero", ErrMathReverts, assets, s.DrawnIndex)
	}
	return v, nil
}

// PreviewDrawByShares returns previewDrawByShares: the assets drawn shares are worth, shares*index/RAY rounded down.
func (s *HubAssetState) PreviewDrawByShares(shares *big.Int) (*big.Int, error) {
	if s == nil || !ops.IsUint(s.DrawnIndex, 256) {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w: state is nil or its drawn index is not a uint256", core.ErrInvalidRequest)
	}
	if shares == nil || !ops.IsUint(shares, 256) {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w: shares %v are not a uint256", core.ErrInvalidRequest, shares)
	}
	v, ok := ops.MulDivUint256(shares, s.DrawnIndex, ray, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("aavev4: previewDrawByShares: %w: %s times index %s overflows", ErrMathReverts, shares, s.DrawnIndex)
	}
	return v, nil
}

// PreviewRestoreByAssets returns previewRestoreByAssets: the drawn shares repaying assets burns, assets*RAY/index rounded down.
func (s *HubAssetState) PreviewRestoreByAssets(assets *big.Int) (*big.Int, error) {
	if s == nil || !ops.IsUint(s.DrawnIndex, 256) {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w: state is nil or its drawn index is not a uint256", core.ErrInvalidRequest)
	}
	if assets == nil || !ops.IsUint(assets, 256) {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w: assets %v are not a uint256", core.ErrInvalidRequest, assets)
	}
	v, ok := ops.MulDivUint256(assets, ray, s.DrawnIndex, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("aavev4: previewRestoreByAssets: %w: %s over index %s overflows or divides by zero", ErrMathReverts, assets, s.DrawnIndex)
	}
	return v, nil
}

// PreviewRestoreByShares returns previewRestoreByShares: the assets drawn shares cost to repay, shares*index/RAY rounded up.
func (s *HubAssetState) PreviewRestoreByShares(shares *big.Int) (*big.Int, error) {
	if s == nil || !ops.IsUint(s.DrawnIndex, 256) {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w: state is nil or its drawn index is not a uint256", core.ErrInvalidRequest)
	}
	if shares == nil || !ops.IsUint(shares, 256) {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w: shares %v are not a uint256", core.ErrInvalidRequest, shares)
	}
	v, ok := ops.MulDivUint256(shares, s.DrawnIndex, ray, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: previewRestoreByShares: %w: %s times index %s overflows", ErrMathReverts, shares, s.DrawnIndex)
	}
	return v, nil
}

// AccountReserve is one reserve of a user as getUserAccountData reads it: status, reserve, position, the config at the position's key, the oracle price and the accrued Hub asset.
// ReserveID is the Spoke reserve id the row was read for, so a list can hold each reserve once.
type AccountReserve struct {
	ReserveID *big.Int
	Status    *UserReserveStatus
	Reserve   *Reserve
	Position  *UserPosition
	Config    *DynamicReserveConfig
	Price     *big.Int
	Asset     *HubAssetState
}

// Validate checks that the reserve id and every part are set and the position, price and asset fit their slots.
func (r *AccountReserve) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: account reserve is nil", core.ErrInvalidRequest)
	}
	if r.ReserveID == nil || !ops.IsUint(r.ReserveID, 256) {
		return fmt.Errorf("%w: reserve id %v is not a uint256", core.ErrInvalidRequest, r.ReserveID)
	}
	if r.Status == nil {
		return fmt.Errorf("%w: status is nil", core.ErrInvalidRequest)
	}
	if r.Reserve == nil {
		return fmt.Errorf("%w: reserve is nil", core.ErrInvalidRequest)
	}
	if r.Config == nil {
		return fmt.Errorf("%w: config is nil", core.ErrInvalidRequest)
	}
	if r.Asset == nil {
		return fmt.Errorf("%w: asset is nil", core.ErrInvalidRequest)
	}
	if err := r.Position.Validate(); err != nil {
		return err
	}
	if !ops.IsUint(r.Price, 256) {
		return fmt.Errorf("%w: price %v is not a uint256", core.ErrInvalidRequest, r.Price)
	}

	if !ops.IsUint(r.Asset.DrawnIndex, 256) {
		return fmt.Errorf("%w: drawn index %v is not a uint256", core.ErrInvalidRequest, r.Asset.DrawnIndex)
	}

	if !ops.IsUint(r.Asset.AddedAssets, 256) {
		return fmt.Errorf("%w: added assets %v is not a uint256", core.ErrInvalidRequest, r.Asset.AddedAssets)
	}

	if !ops.IsUint(r.Asset.AddedShares, 256) {
		return fmt.Errorf("%w: added shares %v are not a uint256", core.ErrInvalidRequest, r.Asset.AddedShares)
	}
	return nil
}

// LiquidationAmountsParams is LiquidationLogic._calculateLiquidationAmounts' input from the Spoke, oracle and accrued collateral Hub asset; Config and Dynamic are the liquidation config and the collateral config at the user's key.
type LiquidationAmountsParams struct {
	Collateral         *HubAssetState
	SuppliedShares     *big.Int
	CollateralDecimals uint8
	CollateralPrice    *big.Int
	DrawnShares        *big.Int
	PremiumDebtRay     *big.Int
	DrawnIndex         *big.Int
	TotalDebtValueRay  *big.Int
	DebtDecimals       uint8
	DebtPrice          *big.Int
	DebtToCover        *big.Int
	HealthFactor       *big.Int
	Config             *LiquidationConfig
	Dynamic            *DynamicReserveConfig
}

// Validate checks that the collateral state and configs are set and every amount is a uint256.
func (p *LiquidationAmountsParams) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", core.ErrInvalidRequest)
	}
	if p.Collateral == nil {
		return fmt.Errorf("%w: collateral is nil", core.ErrInvalidRequest)
	}
	if p.Config == nil {
		return fmt.Errorf("%w: config is nil", core.ErrInvalidRequest)
	}
	if p.Dynamic == nil {
		return fmt.Errorf("%w: dynamic config is nil", core.ErrInvalidRequest)
	}
	if !ops.IsUint(p.Collateral.AddedAssets, 256) {
		return fmt.Errorf("%w: collateral added assets %v is not a uint256", core.ErrInvalidRequest, p.Collateral.AddedAssets)
	}

	if !ops.IsUint(p.Collateral.AddedShares, 256) {
		return fmt.Errorf("%w: collateral added shares %v are not a uint256", core.ErrInvalidRequest, p.Collateral.AddedShares)
	}

	if !ops.IsUint(p.SuppliedShares, 256) {
		return fmt.Errorf("%w: supplied shares %v are not a uint256", core.ErrInvalidRequest, p.SuppliedShares)
	}

	if !ops.IsUint(p.CollateralPrice, 256) {
		return fmt.Errorf("%w: collateral price %v is not a uint256", core.ErrInvalidRequest, p.CollateralPrice)
	}

	if !ops.IsUint(p.DrawnShares, 256) {
		return fmt.Errorf("%w: drawn shares %v are not a uint256", core.ErrInvalidRequest, p.DrawnShares)
	}

	if !ops.IsUint(p.PremiumDebtRay, 256) {
		return fmt.Errorf("%w: premium debt %v is not a uint256", core.ErrInvalidRequest, p.PremiumDebtRay)
	}

	if !ops.IsUint(p.DrawnIndex, 256) {
		return fmt.Errorf("%w: drawn index %v is not a uint256", core.ErrInvalidRequest, p.DrawnIndex)
	}

	if !ops.IsUint(p.TotalDebtValueRay, 256) {
		return fmt.Errorf("%w: total debt value %v is not a uint256", core.ErrInvalidRequest, p.TotalDebtValueRay)
	}

	if !ops.IsUint(p.DebtPrice, 256) {
		return fmt.Errorf("%w: debt price %v is not a uint256", core.ErrInvalidRequest, p.DebtPrice)
	}

	if !ops.IsUint(p.DebtToCover, 256) {
		return fmt.Errorf("%w: debt to cover %v is not a uint256", core.ErrInvalidRequest, p.DebtToCover)
	}

	if !ops.IsUint(p.HealthFactor, 256) {
		return fmt.Errorf("%w: health factor %v is not a uint256", core.ErrInvalidRequest, p.HealthFactor)
	}

	if !ops.IsUint(p.Config.TargetHealthFactor, 256) {
		return fmt.Errorf("%w: target health factor %v is not a uint256", core.ErrInvalidRequest, p.Config.TargetHealthFactor)
	}
	return nil
}

// LiquidationAmounts is what a liquidationCall takes: collateral shares removed and sent to the liquidator, and drawn shares and premium ray repaid.
type LiquidationAmounts struct {
	CollateralSharesToLiquidate  *big.Int
	CollateralSharesToLiquidator *big.Int
	DrawnSharesToLiquidate       *big.Int
	PremiumDebtRayToLiquidate    *big.Int
}
