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
	wadTimesTwo      = ops.BigMul(wad, big.NewInt(2))
	wadTimesThree    = ops.BigMul(wad, big.NewInt(3))
)

// ToSharesDown returns SharesMathLib.toSharesDown: assets*(totalShares+1e6)/(totalAssets+1) rounded down.
func ToSharesDown(assets, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(assets, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toSharesDown: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, assets, totalAssets, totalShares)
	}
	v, ok := ops.MulDivUint256(assets, ops.BigAdd(totalShares, virtualShares), ops.BigAdd(totalAssets, virtualAssets), ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: toSharesDown: %w", ErrMathReverts)
	}
	return v, nil
}

// ToSharesUp returns SharesMathLib.toSharesUp: assets*(totalShares+1e6)/(totalAssets+1) rounded up.
func ToSharesUp(assets, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(assets, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toSharesUp: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, assets, totalAssets, totalShares)
	}
	shares := ops.BigAdd(totalShares, virtualShares)
	d := ops.BigAdd(totalAssets, virtualAssets)
	v, ok := ops.MulDivUint256(assets, shares, d, ops.RoundUp)
	if !ok || ops.BigAdd(ops.BigMul(assets, shares), totalAssets).BitLen() > 256 {
		return nil, fmt.Errorf("morpho: toSharesUp: %w", ErrMathReverts)
	}
	return v, nil
}

// ToAssetsDown returns SharesMathLib.toAssetsDown: shares*(totalAssets+1)/(totalShares+1e6) rounded down.
func ToAssetsDown(shares, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(shares, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toAssetsDown: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, shares, totalAssets, totalShares)
	}
	v, ok := ops.MulDivUint256(shares, ops.BigAdd(totalAssets, virtualAssets), ops.BigAdd(totalShares, virtualShares), ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: toAssetsDown: %w", ErrMathReverts)
	}
	return v, nil
}

// ToAssetsUp returns SharesMathLib.toAssetsUp: shares*(totalAssets+1)/(totalShares+1e6) rounded up.
func ToAssetsUp(shares, totalAssets, totalShares *big.Int) (*big.Int, error) {
	if !ops.IsUint(shares, 256) || !ops.IsUint(totalAssets, 256) || !ops.IsUint(totalShares, 256) {
		return nil, fmt.Errorf("morpho: toAssetsUp: %w: %v, %v or %v is nil or not a uint256", bind.ErrInvalidRequest, shares, totalAssets, totalShares)
	}
	assets := ops.BigAdd(totalAssets, virtualAssets)
	d := ops.BigAdd(totalShares, virtualShares)
	v, ok := ops.MulDivUint256(shares, assets, d, ops.RoundUp)
	if !ok || ops.BigSub(ops.BigAdd(ops.BigMul(shares, assets), d), big.NewInt(1)).BitLen() > 256 {
		return nil, fmt.Errorf("morpho: toAssetsUp: %w", ErrMathReverts)
	}
	return v, nil
}

// WTaylorCompounded returns MathLib.wTaylorCompounded: the first three Taylor terms of e^(x*n)-1 in WAD, for a per-second rate x over n seconds.
func WTaylorCompounded(x *big.Int, n uint64) (*big.Int, error) {
	if !ops.IsUint(x, 256) {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w: rate %v is nil or not a uint256", bind.ErrInvalidRequest, x)
	}
	first := ops.BigMul(x, ops.BigFromUint(n))
	if first.BitLen() > 256 {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w: %s * %d", ErrMathReverts, x, n)
	}
	second, ok := ops.MulDivUint256(first, first, wadTimesTwo, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w", ErrMathReverts)
	}
	third, ok := ops.MulDivUint256(second, first, wadTimesThree, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w", ErrMathReverts)
	}
	sum := ops.BigAdd(first, second)
	sum.Add(sum, third)
	if sum.BitLen() > 256 {
		return nil, fmt.Errorf("morpho: wTaylorCompounded: %w: sum overflows", ErrMathReverts)
	}
	return sum, nil
}

// MaxBorrow returns collateral*price/1e36*lltv/1e18 in loan units, the most a position may owe and stay healthy, as Morpho._isHealthy computes it.
func MaxBorrow(collateral, price, lltv *big.Int) (*big.Int, error) {
	if !ops.IsUint(collateral, 256) || !ops.IsUint(price, 256) || !ops.IsUint(lltv, 256) {
		return nil, fmt.Errorf("morpho: maxBorrow: %w: collateral %v, price %v or lltv %v is nil or not a uint256", bind.ErrInvalidRequest, collateral, price, lltv)
	}
	value, ok := ops.MulDivUint256(collateral, price, oraclePriceScale, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: maxBorrow: %w", ErrMathReverts)
	}
	v, ok := ops.MulDivUint256(value, lltv, wad, ops.RoundDown)
	if !ok {
		return nil, fmt.Errorf("morpho: maxBorrow: %w", ErrMathReverts)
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
	value := ops.BigMul(borrowed, wad)
	value.Add(value, ops.BigSub(lltv, big.NewInt(1)))
	value.Quo(value, lltv)
	price := value.Mul(value, oraclePriceScale)
	price.Add(price, ops.BigSub(collateral, big.NewInt(1)))
	price.Quo(price, collateral)
	if !ops.IsUint(price, 256) {
		return nil, fmt.Errorf("morpho: liquidationPrice: %w: price %s is not a uint256", ErrMathReverts, price)
	}
	return price, nil
}

// ReferralFeePctFromBps returns the referralFeePct for bps basis points, bps×1e14.
func ReferralFeePctFromBps(bps uint64) *big.Int {
	return ops.BigMul(new(big.Int).SetUint64(bps), ops.Pow10(14))
}
