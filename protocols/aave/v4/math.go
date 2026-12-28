package v4

import (
	"errors"
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

// ErrMathReverts reports inputs the Hub or Spoke math reverts on: an overflow, an underflow, a division by zero or a timestamp before the last update.
var ErrMathReverts = errors.New("math reverts")

var (
	one         = big.NewInt(1)
	ray         = ops.Pow10(27)
	wad         = ops.Pow10(18)
	percent     = big.NewInt(10000)
	bpsToWad    = ops.Pow10(14)
	year        = big.NewInt(365 * 24 * 60 * 60)
	virtual     = big.NewInt(1000000)
	hfThreshold = ops.Pow10(18)
	dustValue   = new(big.Int).Mul(big.NewInt(1000), ops.Pow10(26))
	dustRay     = new(big.Int).Mul(dustValue, ray)
	maxKey      = ops.MaxUint(32)
	maxValue    = ops.MaxUint(224)
	maxInt256   = ops.MaxUint(255)
)

// LinearInterest returns MathUtils.calculateLinearInterest in ray: RAY + rate*elapsed/SECONDS_PER_YEAR.
func LinearInterest(rate *big.Int, elapsed uint64) (*big.Int, error) {
	if rate == nil || !ops.IsUint(rate, 96) {
		return nil, fmt.Errorf("aavev4: linearInterest: %w: rate %v is not a uint96", core.ErrInvalidRequest, rate)
	}
	if elapsed >= 1<<40 {
		return nil, fmt.Errorf("aavev4: linearInterest: %w: elapsed %d exceeds uint40", core.ErrInvalidRequest, elapsed)
	}
	x := new(big.Int).Mul(rate, ops.BigFromUint(elapsed))
	x.Quo(x, year)
	return x.Add(x, ray), nil
}

// PremiumRay returns Premium.calculatePremiumRay: premiumShares*drawnIndex minus the signed offset, reverting when it leaves int256 or goes negative.
func PremiumRay(premiumShares, premiumOffsetRay, drawnIndex *big.Int) (*big.Int, error) {
	if premiumShares == nil || premiumOffsetRay == nil || drawnIndex == nil || !ops.IsUint(premiumShares, 256) || !ops.IsUint(drawnIndex, 256) || !ops.IsInt(premiumOffsetRay, 256) {
		return nil, fmt.Errorf("aavev4: premiumRay: %w: shares %v, offset %v or index %v is out of range", core.ErrInvalidRequest, premiumShares, premiumOffsetRay, drawnIndex)
	}
	p := new(big.Int).Mul(premiumShares, drawnIndex)
	if p.Cmp(maxInt256) > 0 {
		return nil, fmt.Errorf("aavev4: premiumRay: %w: %s does not fit int256", ErrMathReverts, p)
	}
	p.Sub(p, premiumOffsetRay)
	if p.Sign() < 0 || p.Cmp(maxInt256) > 0 {
		return nil, fmt.Errorf("aavev4: premiumRay: %w: premium %s is negative or overflows int256", ErrMathReverts, p)
	}
	return p, nil
}

// DrawnIndex returns AssetLogic.getDrawnIndex at timestamp: the stored index grown linearly since the last update while the asset has drawn or premium shares.
func DrawnIndex(asset *HubAsset, timestamp uint64) (*big.Int, error) {
	if asset == nil {
		return nil, fmt.Errorf("aavev4: drawnIndex: %w: asset is nil", core.ErrInvalidRequest)
	}
	if err := asset.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: drawnIndex: %w", err)
	}
	last := asset.LastUpdateTimestamp.Uint64()
	if last == timestamp || (asset.DrawnShares.Sign() == 0 && asset.PremiumShares.Sign() == 0) {
		return ops.BigCopy(asset.DrawnIndex), nil
	}
	if last > timestamp {
		return nil, fmt.Errorf("aavev4: drawnIndex: %w: timestamp %d is before the last update %d", ErrMathReverts, timestamp, last)
	}
	f := new(big.Int).Mul(asset.DrawnRate, ops.BigFromUint(timestamp-last))
	f.Quo(f, year).Add(f, ray)
	idx, ok := ops.MulDivUint256(asset.DrawnIndex, f, ray, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: drawnIndex: %w: index %s times %s overflows", ErrMathReverts, asset.DrawnIndex, f)
	}
	return idx, nil
}

// UnrealizedFees returns AssetLogic.getUnrealizedFees: the liquidity fee share of the owed growth from the stored index to drawnIndex, owed being drawnShares*index + premiumRay + deficitRay rounded up from ray at both.
func UnrealizedFees(asset *HubAsset, drawnIndex *big.Int) (*big.Int, error) {
	if asset == nil {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w: asset is nil", core.ErrInvalidRequest)
	}
	if err := asset.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w", err)
	}
	if drawnIndex == nil || !ops.IsUint(drawnIndex, 256) {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w: drawn index %v is not a uint256", core.ErrInvalidRequest, drawnIndex)
	}
	if asset.DrawnIndex.Cmp(drawnIndex) == 0 || asset.LiquidityFee == 0 {
		return new(big.Int), nil
	}
	pa, err := PremiumRay(asset.PremiumShares, asset.PremiumOffsetRay, drawnIndex)
	if err != nil {
		return nil, err
	}
	after := new(big.Int).Mul(asset.DrawnShares, drawnIndex)
	if !ops.IsUint(after, 256) || !ops.IsUint(after.Add(after, pa).Add(after, asset.DeficitRay), 256) {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w: owed ray overflows", ErrMathReverts)
	}
	pb, err := PremiumRay(asset.PremiumShares, asset.PremiumOffsetRay, asset.DrawnIndex)
	if err != nil {
		return nil, err
	}
	before := new(big.Int).Mul(asset.DrawnShares, asset.DrawnIndex)
	if !ops.IsUint(before, 256) || !ops.IsUint(before.Add(before, pb).Add(before, asset.DeficitRay), 256) {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w: owed ray overflows", ErrMathReverts)
	}
	g, _ := ops.MulDivUint256(after, one, ray, ops.RoundUp)
	b, _ := ops.MulDivUint256(before, one, ray, ops.RoundUp)
	if g.Sub(g, b).Sign() < 0 {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w: owed shrank by %s", ErrMathReverts, g)
	}
	fees, ok := ops.MulDivUint256(g, ops.BigFromUint(asset.LiquidityFee), percent, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("aavev4: unrealizedFees: %w: fee on %s overflows", ErrMathReverts, g)
	}
	return fees, nil
}

// AssetOwed returns getAssetOwed at timestamp: drawn debt rounded up and premium debt rounded up from ray.
func AssetOwed(asset *HubAsset, timestamp uint64) (*Debt, error) {
	if asset == nil {
		return nil, fmt.Errorf("aavev4: assetOwed: %w: asset is nil", core.ErrInvalidRequest)
	}
	idx, err := DrawnIndex(asset, timestamp)
	if err != nil {
		return nil, err
	}
	return UserDebt(NewUserPosition(asset.DrawnShares, asset.PremiumShares, asset.PremiumOffsetRay, new(big.Int), 0), idx)
}

// ToSharesDown returns SharesMath.toSharesDown: assets*(totalShares+1e6)/(totalAssets+1e6) rounded down.
func ToSharesDown(assets, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if assets == nil || totalAssets == nil || totalShares == nil || !ops.IsUint(assets, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("aavev4: toSharesDown: %w: %v, %v or %v is not a uint256", core.ErrInvalidRequest, assets, totalAssets, totalShares)
	}
	v, ok := ops.MulDivFull(assets, new(big.Int).Add(totalShares, virtual), new(big.Int).Add(totalAssets, virtual), ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("aavev4: toSharesDown: %w: %s over totals %s and %s overflows", ErrMathReverts, assets, totalAssets, totalShares)
	}
	return v, nil
}

// ToSharesUp returns SharesMath.toSharesUp: assets*(totalShares+1e6)/(totalAssets+1e6) rounded up.
func ToSharesUp(assets, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if assets == nil || totalAssets == nil || totalShares == nil || !ops.IsUint(assets, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("aavev4: toSharesUp: %w: %v, %v or %v is not a uint256", core.ErrInvalidRequest, assets, totalAssets, totalShares)
	}
	v, ok := ops.MulDivFull(assets, new(big.Int).Add(totalShares, virtual), new(big.Int).Add(totalAssets, virtual), ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: toSharesUp: %w: %s over totals %s and %s overflows", ErrMathReverts, assets, totalAssets, totalShares)
	}
	return v, nil
}

// ToAssetsDown returns SharesMath.toAssetsDown: shares*(totalAssets+1e6)/(totalShares+1e6) rounded down.
func ToAssetsDown(shares, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if shares == nil || totalAssets == nil || totalShares == nil || !ops.IsUint(shares, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("aavev4: toAssetsDown: %w: %v, %v or %v is not a uint256", core.ErrInvalidRequest, shares, totalAssets, totalShares)
	}
	v, ok := ops.MulDivFull(shares, new(big.Int).Add(totalAssets, virtual), new(big.Int).Add(totalShares, virtual), ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("aavev4: toAssetsDown: %w: %s over totals %s and %s overflows", ErrMathReverts, shares, totalAssets, totalShares)
	}
	return v, nil
}

// ToAssetsUp returns SharesMath.toAssetsUp: shares*(totalAssets+1e6)/(totalShares+1e6) rounded up.
func ToAssetsUp(shares, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if shares == nil || totalAssets == nil || totalShares == nil || !ops.IsUint(shares, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("aavev4: toAssetsUp: %w: %v, %v or %v is not a uint256", core.ErrInvalidRequest, shares, totalAssets, totalShares)
	}
	v, ok := ops.MulDivFull(shares, new(big.Int).Add(totalAssets, virtual), new(big.Int).Add(totalShares, virtual), ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: toAssetsUp: %w: %s over totals %s and %s overflows", ErrMathReverts, shares, totalAssets, totalShares)
	}
	return v, nil
}

// NewHubAssetState accrues asset to timestamp like getAssetDrawnIndex and getAddedAssets, where added assets are liquidity + swept (uint120) + owed rounded up from ray - realized fees - unrealized fees.
func NewHubAssetState(asset *HubAsset, timestamp uint64) (*HubAssetState, error) {
	if asset == nil {
		return nil, fmt.Errorf("aavev4: newHubAssetState: %w: asset is nil", core.ErrInvalidRequest)
	}
	idx, err := DrawnIndex(asset, timestamp)
	if err != nil {
		return nil, err
	}
	p, err := PremiumRay(asset.PremiumShares, asset.PremiumOffsetRay, idx)
	if err != nil {
		return nil, err
	}
	owed := new(big.Int).Mul(asset.DrawnShares, idx)
	if !ops.IsUint(owed, 256) || !ops.IsUint(owed.Add(owed, p).Add(owed, asset.DeficitRay), 256) {
		return nil, fmt.Errorf("aavev4: hubAssetState: %w: owed ray overflows", ErrMathReverts)
	}
	fees, err := UnrealizedFees(asset, idx)
	if err != nil {
		return nil, err
	}
	added := new(big.Int).Add(asset.Liquidity, asset.Swept)
	if !ops.IsUint(added, 120) {
		return nil, fmt.Errorf("aavev4: hubAssetState: %w: liquidity plus swept %s overflows uint120", ErrMathReverts, added)
	}
	o, _ := ops.MulDivUint256(owed, one, ray, ops.RoundUp)
	if !ops.IsUint(added.Add(added, o), 256) {
		return nil, fmt.Errorf("aavev4: hubAssetState: %w: added assets %s overflow", ErrMathReverts, added)
	}
	if added.Sub(added, asset.RealizedFees).Sub(added, fees).Sign() < 0 {
		return nil, fmt.Errorf("aavev4: hubAssetState: %w: added assets %s underflow", ErrMathReverts, added)
	}
	return &HubAssetState{
		DrawnIndex:  idx,
		AddedAssets: added,
		AddedShares: ops.BigCopy(asset.AddedShares),
	}, nil
}

// ToValue returns SpokeUtils.toValue: amount*price*10^(18-decimals), where 1e26 is one USD for 8-decimal oracle prices.
func ToValue(amount *big.Int, decimals uint8, price *big.Int) (*big.Int, error) {
	if amount == nil || price == nil || !ops.IsUint(amount, 256) || !ops.IsUint(price, 256) {
		return nil, fmt.Errorf("aavev4: toValue: %w: amount %v or price %v is not a uint256", core.ErrInvalidRequest, amount, price)
	}
	if decimals > 18 {
		return nil, fmt.Errorf("aavev4: toValue: %w: decimals %d exceed 18", ErrMathReverts, decimals)
	}
	v := new(big.Int).Mul(amount, price)
	if !ops.IsUint(v, 256) || !ops.IsUint(v.Mul(v, ops.Pow10(uint(18-decimals))), 256) {
		return nil, fmt.Errorf("aavev4: toValue: %w: value of %s at price %s overflows", ErrMathReverts, amount, price)
	}
	return v, nil
}

// UserPremiumDebtRay returns getUserPremiumDebtRay: the position's premium debt in ray at drawnIndex.
func UserPremiumDebtRay(position *UserPosition, drawnIndex *big.Int) (*big.Int, error) {
	if position == nil {
		return nil, fmt.Errorf("aavev4: userPremiumDebtRay: %w: position is nil", core.ErrInvalidRequest)
	}
	if err := position.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: userPremiumDebtRay: %w", err)
	}
	return PremiumRay(position.PremiumShares, position.PremiumOffsetRay, drawnIndex)
}

// UserDebt returns getUserDebt: drawn debt rounded up and premium debt rounded up from ray, both at drawnIndex.
func UserDebt(position *UserPosition, drawnIndex *big.Int) (*Debt, error) {
	if position == nil || drawnIndex == nil {
		return nil, fmt.Errorf("aavev4: userDebt: %w: position or drawn index is nil", core.ErrInvalidRequest)
	}
	pr, err := UserPremiumDebtRay(position, drawnIndex)
	if err != nil {
		return nil, err
	}
	d, ok := ops.MulDivUint256(position.DrawnShares, drawnIndex, ray, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: userDebt: %w: drawn %s times %s overflows", ErrMathReverts, position.DrawnShares, drawnIndex)
	}
	premium, _ := ops.MulDivUint256(pr, one, ray, ops.RoundUp)
	return NewDebt(d, premium), nil
}

// UserTotalDebt returns getUserTotalDebt: drawn plus premium debt as UserDebt rounds them.
func UserTotalDebt(position *UserPosition, drawnIndex *big.Int) (*big.Int, error) {
	d, err := UserDebt(position, drawnIndex)
	if err != nil {
		return nil, err
	}
	t := d.Drawn.Add(d.Drawn, d.Premium)
	if !ops.IsUint(t, 256) {
		return nil, fmt.Errorf("aavev4: userTotalDebt: %w: total debt %s overflows", ErrMathReverts, t)
	}
	return t, nil
}

// CalculateUserAccountData returns getUserAccountData from the user's reserves like the Spoke: collateral rounded down, debt at full precision, health factor max without debt and risk premium weighted lowest risk first; a collateral or borrowed reserve priced at zero fails with ErrInvalidPrice as the oracle reverts.
// Each reserve id may appear once, and every row must be read at one block with the config at its position's key; a reserve left out (say a failed read dropped) cannot be detected, so treat any failed read as no result.
func CalculateUserAccountData(reserves []AccountReserve) (*UserAccountData, error) {
	seen := make(map[string]struct{}, len(reserves))
	for i := range reserves {
		if err := (&reserves[i]).Validate(); err != nil {
			return nil, fmt.Errorf("aavev4: userAccountData: reserve %d: %w", i, err)
		}
		id := reserves[i].ReserveID.String()
		if _, ok := seen[id]; ok {
			return nil, fmt.Errorf("aavev4: userAccountData: %w: reserve %d repeats reserve id %s", core.ErrInvalidRequest, i, id)
		}
		seen[id] = struct{}{}
	}
	acc := NewUserAccountData(new(big.Int), new(big.Int), nil, new(big.Int), new(big.Int), new(big.Int), new(big.Int))
	var list []*big.Int
	for i, r := range reserves {
		if (r.Status.UsingAsCollateral || r.Status.Borrowing) && !ops.BigIsPositive(r.Price) {
			return nil, fmt.Errorf("aavev4: userAccountData: %w: reserve %d has price %v", ErrInvalidPrice, i, r.Price)
		}
		if r.Status.UsingAsCollateral && r.Config.CollateralFactor > 0 && r.Position.SuppliedShares.Sign() > 0 {
			a, err := ToAssetsDown(r.Position.SuppliedShares, r.Asset.AddedAssets, r.Asset.AddedShares)
			if err != nil {
				return nil, err
			}
			v, err := ToValue(a, r.Reserve.Decimals, r.Price)
			if err != nil {
				return nil, err
			}
			if !ops.IsUint(r.Reserve.CollateralRisk, 24) {
				return nil, fmt.Errorf("aavev4: userAccountData: %w: collateral risk %v of reserve %d is not a uint24", core.ErrInvalidRequest, r.Reserve.CollateralRisk, i)
			}
			risk := r.Reserve.CollateralRisk
			w := new(big.Int).Mul(ops.BigFromUint(r.Config.CollateralFactor), v)
			if !ops.IsUint(acc.TotalCollateralValue.Add(acc.TotalCollateralValue, v), 256) || v.Cmp(maxValue) >= 0 || !ops.IsUint(w, 256) || !ops.IsUint(acc.AvgCollateralFactor.Add(acc.AvgCollateralFactor, w), 256) {
				return nil, fmt.Errorf("aavev4: userAccountData: %w: collateral reserve %d with risk %s and value %s overflows", ErrMathReverts, i, risk, v)
			}
			list = append(list, new(big.Int).Or(new(big.Int).Lsh(new(big.Int).Sub(maxKey, risk), 224), v))
			acc.ActiveCollateralCount.Add(acc.ActiveCollateralCount, one)
		}
		if r.Status.Borrowing {
			p, err := PremiumRay(r.Position.PremiumShares, r.Position.PremiumOffsetRay, r.Asset.DrawnIndex)
			if err != nil {
				return nil, err
			}
			d := new(big.Int).Mul(r.Position.DrawnShares, r.Asset.DrawnIndex)
			if !ops.IsUint(d, 256) || !ops.IsUint(d.Add(d, p), 256) {
				return nil, fmt.Errorf("aavev4: userAccountData: %w: debt of reserve %d overflows", ErrMathReverts, i)
			}
			v, err := ToValue(d, r.Reserve.Decimals, r.Price)
			if err != nil {
				return nil, err
			}
			if !ops.IsUint(acc.TotalDebtValueRay.Add(acc.TotalDebtValueRay, v), 256) {
				return nil, fmt.Errorf("aavev4: userAccountData: %w: total debt value overflows", ErrMathReverts)
			}
			acc.BorrowCount.Add(acc.BorrowCount, one)
		}
	}

	weighted := new(big.Int).Mul(acc.AvgCollateralFactor, bpsToWad)
	if !ops.IsUint(weighted, 256) {
		return nil, fmt.Errorf("aavev4: userAccountData: %w: weighted collateral %s overflows", ErrMathReverts, weighted)
	}
	acc.HealthFactor = ops.MaxUint(256)
	if acc.TotalDebtValueRay.Sign() > 0 {
		hf, ok := ops.MulDivFull(weighted, ray, acc.TotalDebtValueRay, ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("aavev4: userAccountData: %w: health factor overflows", ErrMathReverts)
		}
		acc.HealthFactor = hf
	}
	if acc.TotalCollateralValue.Sign() > 0 {
		acc.AvgCollateralFactor = new(big.Int).Quo(weighted, acc.TotalCollateralValue)
	}

	slices.SortFunc(list, func(a, b *big.Int) int { return b.Cmp(a) })
	total, _ := ops.MulDivUint256(acc.TotalDebtValueRay, one, ray, ops.RoundUp)
	left := new(big.Int).Set(total)
	for _, w := range list {
		if left.Sign() == 0 {
			break
		}
		v := ops.BigMin(new(big.Int).And(w, maxValue), left)
		left.Sub(left, v)
		if !ops.IsUint(acc.RiskPremium.Add(acc.RiskPremium, v.Mul(v, new(big.Int).Sub(maxKey, new(big.Int).Rsh(w, 224)))), 256) {
			return nil, fmt.Errorf("aavev4: userAccountData: %w: risk premium overflows", ErrMathReverts)
		}
	}
	if left.Cmp(total) < 0 {
		acc.RiskPremium, _ = ops.MulDivUint256(acc.RiskPremium, one, new(big.Int).Sub(total, left), ops.RoundUp)
	}
	return acc, nil
}

// LiquidationBonus returns LiquidationLogic.calculateLiquidationBonus in BPS: the max bonus at or below HealthFactorForMaxBonus, else interpolated down toward the minimum bonus at a health factor of 1.
func LiquidationBonus(cfg *LiquidationConfig, maxLiquidationBonus uint32, healthFactor *big.Int) (*big.Int, error) {
	if cfg == nil || healthFactor == nil || !ops.IsUint(healthFactor, 256) {
		return nil, fmt.Errorf("aavev4: liquidationBonus: %w: config is nil or health factor %v is not a uint256", core.ErrInvalidRequest, healthFactor)
	}
	hfMax := ops.BigFromUint(cfg.HealthFactorForMaxBonus)
	mx := ops.BigFromUint(maxLiquidationBonus)
	if healthFactor.Cmp(hfMax) <= 0 {
		return mx, nil
	}
	if mx.Cmp(percent) < 0 {
		return nil, fmt.Errorf("aavev4: liquidationBonus: %w: max bonus %s is below 100%%", ErrMathReverts, mx)
	}
	mn := new(big.Int).Sub(mx, percent)
	mn.Mul(mn, ops.BigFromUint(cfg.LiquidationBonusFactor)).Quo(mn, percent).Add(mn, percent)
	spread := new(big.Int).Sub(mx, mn)
	if spread.Sign() < 0 || healthFactor.Cmp(hfThreshold) > 0 || hfMax.Cmp(hfThreshold) >= 0 {
		return nil, fmt.Errorf("aavev4: liquidationBonus: %w: bonus spread %s or health factor %s underflows", ErrMathReverts, spread, healthFactor)
	}
	t, _ := ops.MulDivUint256(spread, new(big.Int).Sub(hfThreshold, healthFactor), new(big.Int).Sub(hfThreshold, hfMax), ops.RoundDown)
	return t.Add(t, mn), nil
}

// CalculateLiquidationAmounts returns LiquidationLogic._calculateLiquidationAmounts, failing with ErrMustNotLeaveDust when DebtToCover cannot pay the debt the dust rules force and ErrMathReverts where the Spoke's math reverts.
// It does not check health factor eligibility, paused or frozen reserves, collateral status or liquidator rules, so only a liquidationCall simulation shows the call can execute.
func CalculateLiquidationAmounts(p *LiquidationAmountsParams) (*LiquidationAmounts, error) {
	if p == nil {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: params are nil", core.ErrInvalidRequest)
	}
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w", err)
	}
	max256 := ops.MaxUint(256)
	cUnit := new(big.Int).And(ops.Pow10(uint(p.CollateralDecimals)), max256)
	dUnit := new(big.Int).And(ops.Pow10(uint(p.DebtDecimals)), max256)
	bonus, err := LiquidationBonus(p.Config, p.Dynamic.MaxLiquidationBonus, p.HealthFactor)
	if err != nil {
		return nil, err
	}

	bw := new(big.Int).Mul(bonus, bpsToWad)
	if !ops.IsUint(bw, 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: bonus wad overflows", ErrMathReverts)
	}
	penalty, ok := ops.MulDivUint256(bw, ops.BigFromUint(p.Dynamic.CollateralFactor), percent, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: liquidation penalty overflows", ErrMathReverts)
	}
	gap := new(big.Int).Sub(p.Config.TargetHealthFactor, p.HealthFactor)
	room := new(big.Int).Sub(p.Config.TargetHealthFactor, penalty)
	price := new(big.Int).Mul(p.DebtPrice, wad)
	if gap.Sign() < 0 || !ops.IsUint(gap.Mul(dUnit, gap), 256) || room.Sign() < 0 || !ops.IsUint(price, 256) || !ops.IsUint(room.Mul(room, price), 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: target health factor terms leave uint256", ErrMathReverts)
	}
	target, ok := ops.MulDivFull(p.TotalDebtValueRay, gap, room, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt to target overflows or divides by zero", ErrMathReverts)
	}

	up, _ := ops.MulDivUint256(target, one, ray, ops.RoundUp)
	if !ops.IsUint(up.Mul(up, ray), 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: rounded target ray overflows", ErrMathReverts)
	}
	premium := ops.BigMin(up, p.PremiumDebtRay)
	if pr, _ := ops.MulDivUint256(premium, one, ray, ops.RoundUp); p.DebtToCover.Cmp(pr) < 0 {
		premium = new(big.Int).Mul(p.DebtToCover, ray)
		if !ops.IsUint(premium, 256) {
			return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt to cover ray overflows", ErrMathReverts)
		}
	}

	drawn := new(big.Int)
	if premium.Cmp(p.PremiumDebtRay) == 0 && premium.Cmp(target) < 0 {
		toTarget, ok := ops.MulDivUint256(new(big.Int).Sub(target, premium), one, p.DrawnIndex, ops.RoundUp)
		if !ok {
			return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: drawn index is zero", ErrMathReverts)
		}
		pr, _ := ops.MulDivUint256(premium, one, ray, ops.RoundUp)
		toCover, ok := ops.MulDivFull(new(big.Int).Sub(p.DebtToCover, pr), ray, p.DrawnIndex, ops.RoundDown)
		if !ok {
			return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: drawn shares to cover overflow", ErrMathReverts)
		}
		drawn = ops.BigMin(ops.BigMin(toTarget, toCover), p.DrawnShares)
	}

	rest := new(big.Int).Sub(p.DrawnShares, drawn)
	if !ops.IsUint(rest.Mul(rest, p.DrawnIndex), 256) || !ops.IsUint(rest.Add(rest, p.PremiumDebtRay), 256) || !ops.IsUint(rest.Sub(rest, premium), 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: remaining debt leaves uint256", ErrMathReverts)
	}
	if drawn.Cmp(p.DrawnShares) < 0 {
		v, err := ToValue(rest, p.DebtDecimals, p.DebtPrice)
		if err != nil {
			return nil, err
		}
		if v.Cmp(dustRay) < 0 {
			drawn = ops.BigCopy(p.DrawnShares)
			premium = ops.BigCopy(p.PremiumDebtRay)
		}
	}

	num := new(big.Int).Mul(p.DebtPrice, cUnit)
	den := new(big.Int).Mul(dUnit, p.CollateralPrice)
	if !ops.IsUint(num, 256) || !ops.IsUint(num.Mul(num, bonus), 256) || !ops.IsUint(den, 256) || !ops.IsUint(den.Mul(den, percent).Mul(den, ray), 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt to collateral rate overflows", ErrMathReverts)
	}
	debtRay := new(big.Int).Mul(drawn, p.DrawnIndex)
	if !ops.IsUint(debtRay, 256) || !ops.IsUint(debtRay.Add(debtRay, premium), 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt ray to liquidate overflows", ErrMathReverts)
	}
	a, ok := ops.MulDivFull(debtRay, num, den, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: collateral for %s overflows or divides by zero", ErrMathReverts, debtRay)
	}
	shares, err := ToSharesDown(a, p.Collateral.AddedAssets, p.Collateral.AddedShares)
	if err != nil {
		return nil, err
	}

	dust := false
	if shares.Cmp(p.SuppliedShares) < 0 {
		left, err := ToAssetsDown(new(big.Int).Sub(p.SuppliedShares, shares), p.Collateral.AddedAssets, p.Collateral.AddedShares)
		if err != nil {
			return nil, err
		}
		v, err := ToValue(left, p.CollateralDecimals, p.CollateralPrice)
		if err != nil {
			return nil, err
		}
		dust = v.Cmp(dustValue) < 0
	}
	if shares.Cmp(p.SuppliedShares) > 0 || (dust && drawn.Cmp(p.DrawnShares) < 0) {
		shares = ops.BigCopy(p.SuppliedShares)
		all, err := ToAssetsUp(shares, p.Collateral.AddedAssets, p.Collateral.AddedShares)
		if err != nil {
			return nil, err
		}
		rn := new(big.Int).Mul(p.CollateralPrice, dUnit)
		rd := new(big.Int).Mul(p.DebtPrice, cUnit)
		if !ops.IsUint(rn, 256) || !ops.IsUint(rn.Mul(rn, percent).Mul(rn, ray), 256) || !ops.IsUint(rd, 256) || !ops.IsUint(rd.Mul(rd, bonus), 256) {
			return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: collateral to debt rate overflows", ErrMathReverts)
		}
		allRay, ok := ops.MulDivFull(all, rn, rd, ops.RoundUp)
		if !ok {
			return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt for the whole collateral overflows", ErrMathReverts)
		}
		if allRay.Cmp(p.PremiumDebtRay) <= 0 {
			up, _ := ops.MulDivUint256(allRay, one, ray, ops.RoundUp)
			if !ops.IsUint(up.Mul(up, ray), 256) {
				return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: rounded debt ray overflows", ErrMathReverts)
			}
			premium = ops.BigMin(up, p.PremiumDebtRay)
			drawn = new(big.Int)
		} else {
			premium = ops.BigCopy(p.PremiumDebtRay)
			if drawn, ok = ops.MulDivUint256(new(big.Int).Sub(allRay, premium), one, p.DrawnIndex, ops.RoundUp); !ok {
				return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: drawn index is zero", ErrMathReverts)
			}
			if drawn.Cmp(p.DrawnShares) > 0 {
				drawn = ops.BigCopy(p.DrawnShares)
				debtRay = new(big.Int).Mul(drawn, p.DrawnIndex)
				if !ops.IsUint(debtRay, 256) || !ops.IsUint(debtRay.Add(debtRay, premium), 256) {
					return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt ray to liquidate overflows", ErrMathReverts)
				}
				a, ok = ops.MulDivFull(debtRay, num, den, ops.RoundDown)
				if !ok {
					return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: collateral for %s overflows or divides by zero", ErrMathReverts, debtRay)
				}
				s, err := ToSharesDown(a, p.Collateral.AddedAssets, p.Collateral.AddedShares)
				if err != nil {
					return nil, err
				}
				shares = ops.BigMin(s, p.SuppliedShares)
			}
		}
	}

	repay, ok := ops.MulDivUint256(drawn, p.DrawnIndex, ray, ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: drawn debt overflows", ErrMathReverts)
	}
	pr, _ := ops.MulDivUint256(premium, one, ray, ops.RoundUp)
	if !ops.IsUint(repay.Add(repay, pr), 256) {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt to repay overflows", ErrMathReverts)
	}
	if p.DebtToCover.Cmp(repay) < 0 {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: debt to cover %s is below the %s the dust rules require", ErrMustNotLeaveDust, p.DebtToCover, repay)
	}

	if bonus.Cmp(percent) < 0 {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: bonus %s is below 100%%", ErrMathReverts, bonus)
	}
	feeNum := new(big.Int).Mul(ops.BigFromUint(p.Dynamic.LiquidationFee), new(big.Int).Sub(bonus, percent))
	fee, ok := ops.MulDivUint256(shares, feeNum, new(big.Int).Mul(bonus, percent), ops.RoundUp)
	if !ok {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: liquidation fee overflows", ErrMathReverts)
	}
	toLiquidator := new(big.Int).Sub(shares, fee)
	if toLiquidator.Sign() < 0 {
		return nil, fmt.Errorf("aavev4: liquidationAmounts: %w: fee %s exceeds the liquidated shares %s", ErrMathReverts, fee, shares)
	}
	return &LiquidationAmounts{
		CollateralSharesToLiquidate:  shares,
		CollateralSharesToLiquidator: toLiquidator,
		DrawnSharesToLiquidate:       drawn,
		PremiumDebtRayToLiquidate:    premium,
	}, nil
}
