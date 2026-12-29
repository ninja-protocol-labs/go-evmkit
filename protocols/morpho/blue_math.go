package morpho

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

// ErrMathReverts reports inputs Morpho Blue's math reverts on: an overflow, a uint128 cast that does not fit or a timestamp before the last update.
var ErrMathReverts = errors.New("math reverts")

var (
	wad              = ops.Pow10(18)
	oraclePriceScale = ops.Pow10(36)
	virtualShares    = ops.Pow10(6)
	virtualAssets    = big.NewInt(1)
	maxUint128       = ops.MaxUint(128)
	wadTimesTwo      = new(big.Int).Mul(wad, big.NewInt(2))
	wadTimesThree    = new(big.Int).Mul(wad, big.NewInt(3))
)

// mulDiv returns x*y/d rounded by r with Solidity's checked overflow, or ErrMathReverts.
func mulDiv(x, y, d *big.Int, r ops.Rounding) (*big.Int, error) {
	v, ok := ops.MulDivUint256(x, y, d, r)
	if !ok {
		return nil, fmt.Errorf("%w: %v * %v / %v", ErrMathReverts, x, y, d)
	}
	return v, nil
}

// ToSharesDown returns SharesMathLib.toSharesDown: assets*(totalShares+1e6)/(totalAssets+1) rounded down.
func ToSharesDown(assets, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(assets, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toSharesDown: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, assets, totalAssets, totalShares)
	}
	v, err := mulDiv(assets, new(big.Int).Add(totalShares, virtualShares), new(big.Int).Add(totalAssets, virtualAssets), ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: toSharesDown: %w", err)
	}
	return v, nil
}

// ToSharesUp returns SharesMathLib.toSharesUp: assets*(totalShares+1e6)/(totalAssets+1) rounded up.
func ToSharesUp(assets, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(assets, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toSharesUp: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, assets, totalAssets, totalShares)
	}
	v, err := mulDiv(assets, new(big.Int).Add(totalShares, virtualShares), new(big.Int).Add(totalAssets, virtualAssets), ops.RoundUp)
	if err != nil {
		return nil, fmt.Errorf("morpho: toSharesUp: %w", err)
	}
	return v, nil
}

// ToAssetsDown returns SharesMathLib.toAssetsDown: shares*(totalAssets+1)/(totalShares+1e6) rounded down.
func ToAssetsDown(shares, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(shares, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toAssetsDown: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, shares, totalAssets, totalShares)
	}
	v, err := mulDiv(shares, new(big.Int).Add(totalAssets, virtualAssets), new(big.Int).Add(totalShares, virtualShares), ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: toAssetsDown: %w", err)
	}
	return v, nil
}

// ToAssetsUp returns SharesMathLib.toAssetsUp: shares*(totalAssets+1)/(totalShares+1e6) rounded up.
func ToAssetsUp(shares, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(shares, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toAssetsUp: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, shares, totalAssets, totalShares)
	}
	v, err := mulDiv(shares, new(big.Int).Add(totalAssets, virtualAssets), new(big.Int).Add(totalShares, virtualShares), ops.RoundUp)
	if err != nil {
		return nil, fmt.Errorf("morpho: toAssetsUp: %w", err)
	}
	return v, nil
}

// WTaylorCompounded returns MathLib.wTaylorCompounded: the first three Taylor terms of e^(x*n)-1 in WAD, for a per-second rate x over n seconds.
func WTaylorCompounded(x *big.Int, n uint64) (*big.Int, error) {
	if !ops.IsUint(x, 256) {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w: rate %v is nil or not a uint256", bind.ErrInvalidRequest, x)
	}
	first := new(big.Int).Mul(x, ops.BigFromUint(n))
	if first.BitLen() > 256 {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w: %s * %d", ErrMathReverts, x, n)
	}
	second, err := mulDiv(first, first, wadTimesTwo, ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w", err)
	}
	third, err := mulDiv(second, first, wadTimesThree, ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w", err)
	}
	sum := new(big.Int).Add(first, second)
	sum.Add(sum, third)
	if sum.BitLen() > 256 {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w: sum overflows", ErrMathReverts)
	}
	return sum, nil
}

// Accrue returns m with interest accrued to timestamp at borrowRate per second (the IRM's borrowRateView on m), as MorphoBalancesLib.expectedMarketBalances does; m is unchanged.
func (m *Market) Accrue(borrowRate *big.Int, timestamp uint64) (*Market, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: accrue: %w", err)
	}
	if !ops.IsUint(borrowRate, 256) {
		return nil, fmt.Errorf("morpho: accrue: %w: borrow rate %v is nil or not a uint256", bind.ErrInvalidRequest, borrowRate)
	}
	now := ops.BigFromUint(timestamp)
	if now.Cmp(m.LastUpdate) < 0 {
		return nil, fmt.Errorf("morpho: accrue: %w: timestamp %d is before the last update %s", ErrMathReverts, timestamp, m.LastUpdate)
	}

	out := NewMarket(new(big.Int).Set(m.TotalSupplyAssets), new(big.Int).Set(m.TotalSupplyShares), new(big.Int).Set(m.TotalBorrowAssets), new(big.Int).Set(m.TotalBorrowShares), now, new(big.Int).Set(m.Fee))
	elapsed := new(big.Int).Sub(now, m.LastUpdate)
	if elapsed.Sign() == 0 || m.TotalBorrowAssets.Sign() == 0 || borrowRate.Sign() == 0 {
		return out, nil
	}

	growth, err := WTaylorCompounded(borrowRate, elapsed.Uint64())
	if err != nil {
		return nil, fmt.Errorf("morpho: accrue: %w", err)
	}
	interest, err := mulDiv(m.TotalBorrowAssets, growth, wad, ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: accrue: %w", err)
	}
	if interest.Cmp(maxUint128) > 0 {
		return nil, fmt.Errorf("morpho: accrue: %w: interest %s exceeds uint128", ErrMathReverts, interest)
	}
	out.TotalBorrowAssets.Add(out.TotalBorrowAssets, interest)
	out.TotalSupplyAssets.Add(out.TotalSupplyAssets, interest)

	if m.Fee.Sign() != 0 {
		feeAmount, err := mulDiv(interest, m.Fee, wad, ops.RoundDown)
		if err != nil {
			return nil, fmt.Errorf("morpho: accrue: %w", err)
		}
		feeShares, err := ToSharesDown(feeAmount, new(big.Int).Sub(out.TotalSupplyAssets, feeAmount), out.TotalSupplyShares)
		if err != nil {
			return nil, fmt.Errorf("morpho: accrue: %w", err)
		}
		if feeShares.Cmp(maxUint128) > 0 {
			return nil, fmt.Errorf("morpho: accrue: %w: fee shares %s exceed uint128", ErrMathReverts, feeShares)
		}
		out.TotalSupplyShares.Add(out.TotalSupplyShares, feeShares)
	}

	if out.TotalBorrowAssets.Cmp(maxUint128) > 0 || out.TotalSupplyAssets.Cmp(maxUint128) > 0 || out.TotalSupplyShares.Cmp(maxUint128) > 0 {
		return nil, fmt.Errorf("morpho: accrue: %w: a market total exceeds uint128", ErrMathReverts)
	}

	return out, nil
}

// SupplyAssets returns the assets p's supply shares are worth in m, rounded down as MorphoBalancesLib.expectedSupplyAssets does.
func (m *Market) SupplyAssets(p *Position) (*big.Int, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: supplyAssets: %w", err)
	}
	if p == nil {
		return nil, fmt.Errorf("morpho: supplyAssets: %w: position is nil", bind.ErrInvalidRequest)
	}
	return ToAssetsDown(p.SupplyShares, m.TotalSupplyAssets, m.TotalSupplyShares)
}

// BorrowAssets returns the assets p owes in m, rounded up as Morpho Blue does for repayment and health.
func (m *Market) BorrowAssets(p *Position) (*big.Int, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("morpho: borrowAssets: %w", err)
	}
	if p == nil {
		return nil, fmt.Errorf("morpho: borrowAssets: %w: position is nil", bind.ErrInvalidRequest)
	}
	return ToAssetsUp(p.BorrowShares, m.TotalBorrowAssets, m.TotalBorrowShares)
}

// MaxBorrow returns collateral*price/1e36*lltv/1e18 in loan units, the most a position may owe and stay healthy, as Morpho._isHealthy computes it.
func MaxBorrow(collateral, price, lltv *big.Int) (*big.Int, error) {
	if !ops.IsUint(collateral, 256) || !ops.IsUint(price, 256) || !ops.IsUint(lltv, 256) {
		return nil, fmt.Errorf("morpho: maxBorrow: %w: collateral %v, price %v or lltv %v is nil or not a uint256", bind.ErrInvalidRequest, collateral, price, lltv)
	}
	value, err := mulDiv(collateral, price, oraclePriceScale, ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: maxBorrow: %w", err)
	}
	v, err := mulDiv(value, lltv, wad, ops.RoundDown)
	if err != nil {
		return nil, fmt.Errorf("morpho: maxBorrow: %w", err)
	}
	return v, nil
}

// LiquidationPrice returns the lowest oracle price (1e36 scale) at which a position with collateral and borrowed is healthy under Morpho._isHealthy's rounding, so any lower price makes it liquidatable; it is zero without debt.
func LiquidationPrice(collateral, borrowed, lltv *big.Int) (*big.Int, error) {
	if !ops.IsUint(collateral, 256) || !ops.IsUint(borrowed, 256) || !ops.IsUint(lltv, 256) {
		return nil, fmt.Errorf("morpho: liquidationPrice: %w: collateral %v, borrowed %v or lltv %v is nil or not a uint256", bind.ErrInvalidRequest, collateral, borrowed, lltv)
	}
	if borrowed.Sign() == 0 {
		return new(big.Int), nil
	}
	if collateral.Sign() == 0 || lltv.Sign() == 0 {
		return nil, fmt.Errorf("morpho: liquidationPrice: %w: debt %s without collateral or lltv", bind.ErrInvalidRequest, borrowed)
	}
	value := new(big.Int).Mul(borrowed, wad)
	value.Add(value, new(big.Int).Sub(lltv, big.NewInt(1)))
	value.Quo(value, lltv)
	price := value.Mul(value, oraclePriceScale)
	price.Add(price, new(big.Int).Sub(collateral, big.NewInt(1)))
	return price.Quo(price, collateral), nil
}
