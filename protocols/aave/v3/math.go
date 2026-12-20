package v3

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
)

// SecondsPerYear is MathUtils.SECONDS_PER_YEAR, 365 days without leap years.
const SecondsPerYear = 365 * 24 * 60 * 60

// Pool revisions where the math changed: v3.2 dropped stable debt, v3.4 swapped the compounding formula, v3.5 rounds by direction, v3.6 counts zero-threshold collateral and v3.7 isolates eMode.
// Revisions above 12 get the latest formulas unchecked.
const (
	revisionWithoutStableDebt    = 5
	revisionTaylorCompounding    = 8
	revisionDirectionalRounding  = 9
	revisionZeroThresholdCounted = 10
	revisionIsolatedEMode        = 11
)

// ErrMathReverts reports inputs the Pool's math reverts on: an overflow, a division by zero or a timestamp before the last update.
var ErrMathReverts = errors.New("math reverts")

var (
	ray        = new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	halfRay    = new(big.Int).Rsh(ray, 1)
	wad        = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	percent    = big.NewInt(10000)
	halfPct    = big.NewInt(5000)
	year       = big.NewInt(SecondsPerYear)
	maxUint256 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	maxUint128 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(1))
	maxUint40  = uint64(1)<<40 - 1
)

// mulDiv returns (a*b+half)/d rounded down, or up when ceil, and ErrMathReverts when a*b+half exceeds uint256 or d is zero, as WadRayMath's checks do.
func mulDiv(a, b, half, d *big.Int, ceil bool) (*big.Int, error) {
	if d.Sign() == 0 {
		return nil, fmt.Errorf("%w: division by zero", ErrMathReverts)
	}
	n := new(big.Int).Mul(a, b)
	n.Add(n, half)
	if n.Cmp(maxUint256) > 0 {
		return nil, fmt.Errorf("%w: %s * %s overflows uint256", ErrMathReverts, a, b)
	}
	q, r := new(big.Int).QuoRem(n, d, new(big.Int))
	if ceil && r.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	return q, nil
}

// inRange reports whether v is set and within [0, limit].
func inRange(v, limit *big.Int) bool {
	return v != nil && v.Sign() >= 0 && v.Cmp(limit) <= 0
}

// LinearInterest returns MathUtils.calculateLinearInterest in ray: RAY + rate*elapsed/SECONDS_PER_YEAR.
func LinearInterest(rate *big.Int, elapsed uint64) (*big.Int, error) {
	if !inRange(rate, maxUint128) {
		return nil, fmt.Errorf("aavev3: linearInterest: %w: rate %v is not a uint128", bind.ErrInvalidRequest, rate)
	}
	if elapsed > maxUint40 {
		return nil, fmt.Errorf("aavev3: linearInterest: %w: elapsed %d exceeds uint40", bind.ErrInvalidRequest, elapsed)
	}
	x := new(big.Int).Mul(rate, new(big.Int).SetUint64(elapsed))
	x.Quo(x, year)
	return x.Add(x, ray), nil
}

// CompoundedInterest returns MathUtils.calculateCompoundedInterest in ray: a binomial expansion before revision 8 (v3.4), a Taylor series of rate*elapsed from it.
func CompoundedInterest(revision uint64, rate *big.Int, elapsed uint64) (*big.Int, error) {
	if revision == 0 {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w: revision 0 is not a Pool revision", bind.ErrInvalidRequest)
	}
	if !inRange(rate, maxUint128) {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w: rate %v is not a uint128", bind.ErrInvalidRequest, rate)
	}
	if elapsed > maxUint40 {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w: elapsed %d exceeds uint40", bind.ErrInvalidRequest, elapsed)
	}
	if elapsed == 0 {
		return new(big.Int).Set(ray), nil
	}
	e := new(big.Int).SetUint64(elapsed)
	if revision >= revisionTaylorCompounding {
		x := new(big.Int).Mul(rate, e)
		x.Quo(x, year)
		third, err := mulDiv(x, new(big.Int).Quo(x, big.NewInt(6)), halfRay, ray, false)
		if err != nil {
			return nil, fmt.Errorf("aavev3: compoundedInterest: %w", err)
		}
		tail, err := mulDiv(x, third.Add(third, new(big.Int).Quo(x, big.NewInt(2))), halfRay, ray, false)
		if err != nil {
			return nil, fmt.Errorf("aavev3: compoundedInterest: %w", err)
		}
		return tail.Add(tail, x).Add(tail, ray), nil
	}
	p2, err := mulDiv(rate, rate, halfRay, ray, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w", err)
	}
	p2.Quo(p2, new(big.Int).Mul(year, year))
	p3, err := mulDiv(p2, rate, halfRay, ray, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w", err)
	}
	p3.Quo(p3, year)
	e1 := new(big.Int).Sub(e, big.NewInt(1))
	e2 := new(big.Int)
	if elapsed > 2 {
		e2.Sub(e, big.NewInt(2))
	}
	second := new(big.Int).Mul(e, e1)
	second.Mul(second, p2)
	third := new(big.Int).Mul(e, e1)
	third.Mul(third, e2).Mul(third, p3)
	if second.Cmp(maxUint256) > 0 || third.Cmp(maxUint256) > 0 {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w: higher-order term overflows uint256", ErrMathReverts)
	}
	out := new(big.Int).Mul(rate, e)
	out.Quo(out, year).Add(out, ray)
	out.Add(out, second.Quo(second, big.NewInt(2))).Add(out, third.Quo(third, big.NewInt(6)))
	if out.Cmp(maxUint256) > 0 {
		return nil, fmt.Errorf("aavev3: compoundedInterest: %w: result overflows uint256", ErrMathReverts)
	}
	return out, nil
}

// NormalizedIncome returns getReserveNormalizedIncome at timestamp: the liquidity index grown linearly since the last update.
func NormalizedIncome(reserve *ReserveDataLegacy, timestamp uint64) (*big.Int, error) {
	if reserve == nil {
		return nil, fmt.Errorf("aavev3: normalizedIncome: %w: reserve is nil", bind.ErrInvalidRequest)
	}
	if !inRange(reserve.LiquidityIndex, maxUint128) {
		return nil, fmt.Errorf("aavev3: normalizedIncome: %w: liquidity index %v is not a uint128", bind.ErrInvalidRequest, reserve.LiquidityIndex)
	}
	if timestamp < reserve.LastUpdateTimestamp {
		return nil, fmt.Errorf("aavev3: normalizedIncome: %w: timestamp %d is before the last update %d", ErrMathReverts, timestamp, reserve.LastUpdateTimestamp)
	}
	if timestamp == reserve.LastUpdateTimestamp {
		return new(big.Int).Set(reserve.LiquidityIndex), nil
	}
	f, err := LinearInterest(reserve.CurrentLiquidityRate, timestamp-reserve.LastUpdateTimestamp)
	if err != nil {
		return nil, fmt.Errorf("aavev3: normalizedIncome: %w", err)
	}
	out, err := mulDiv(f, reserve.LiquidityIndex, halfRay, ray, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: normalizedIncome: %w", err)
	}
	return out, nil
}

// NormalizedVariableDebt returns getReserveNormalizedVariableDebt at timestamp: the borrow index compounded since the last update, which the next update keeps only if the reserve has variable debt.
func NormalizedVariableDebt(revision uint64, reserve *ReserveDataLegacy, timestamp uint64) (*big.Int, error) {
	if revision == 0 {
		return nil, fmt.Errorf("aavev3: normalizedVariableDebt: %w: revision 0 is not a Pool revision", bind.ErrInvalidRequest)
	}
	if reserve == nil {
		return nil, fmt.Errorf("aavev3: normalizedVariableDebt: %w: reserve is nil", bind.ErrInvalidRequest)
	}
	if !inRange(reserve.VariableBorrowIndex, maxUint128) {
		return nil, fmt.Errorf("aavev3: normalizedVariableDebt: %w: variable borrow index %v is not a uint128", bind.ErrInvalidRequest, reserve.VariableBorrowIndex)
	}
	if timestamp < reserve.LastUpdateTimestamp {
		return nil, fmt.Errorf("aavev3: normalizedVariableDebt: %w: timestamp %d is before the last update %d", ErrMathReverts, timestamp, reserve.LastUpdateTimestamp)
	}
	if timestamp == reserve.LastUpdateTimestamp {
		return new(big.Int).Set(reserve.VariableBorrowIndex), nil
	}
	f, err := CompoundedInterest(revision, reserve.CurrentVariableBorrowRate, timestamp-reserve.LastUpdateTimestamp)
	if err != nil {
		return nil, fmt.Errorf("aavev3: normalizedVariableDebt: %w", err)
	}
	out, err := mulDiv(f, reserve.VariableBorrowIndex, halfRay, ray, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: normalizedVariableDebt: %w", err)
	}
	return out, nil
}

// scaledMath runs one TokenMath conversion: half up before revision 9 (v3.5), else down or up as ceil says.
func scaledMath(revision uint64, amount, index *big.Int, mul, ceil bool) (*big.Int, error) {
	if revision == 0 {
		return nil, fmt.Errorf("%w: revision 0 is not a Pool revision", bind.ErrInvalidRequest)
	}
	if !inRange(amount, maxUint256) {
		return nil, fmt.Errorf("%w: amount %v is not a uint256", bind.ErrInvalidRequest, amount)
	}
	if !inRange(index, maxUint256) {
		return nil, fmt.Errorf("%w: index %v is not a uint256", bind.ErrInvalidRequest, index)
	}
	b, d, half := index, ray, new(big.Int)
	if !mul {
		b, d = ray, index
	}
	if revision < revisionDirectionalRounding {
		half, ceil = new(big.Int).Rsh(d, 1), false
	}
	return mulDiv(amount, b, half, d, ceil)
}

// ATokenBalance returns aToken balanceOf from a scaled balance and liquidity index: rounded half up before revision 9 (v3.5), down from it.
func ATokenBalance(revision uint64, scaled, index *big.Int) (*big.Int, error) {
	out, err := scaledMath(revision, scaled, index, true, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: aTokenBalance: %w", err)
	}
	return out, nil
}

// VariableDebtBalance returns variable debt balanceOf from a scaled balance and borrow index: rounded half up before revision 9 (v3.5), up from it.
func VariableDebtBalance(revision uint64, scaled, index *big.Int) (*big.Int, error) {
	out, err := scaledMath(revision, scaled, index, true, true)
	if err != nil {
		return nil, fmt.Errorf("aavev3: variableDebtBalance: %w", err)
	}
	return out, nil
}

// ScaledSupply returns the scaled aTokens a supply of amount mints: rounded half up before revision 9 (v3.5), down from it.
func ScaledSupply(revision uint64, amount, liquidityIndex *big.Int) (*big.Int, error) {
	out, err := scaledMath(revision, amount, liquidityIndex, false, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledSupply: %w", err)
	}
	return out, nil
}

// ScaledWithdraw returns the scaled aTokens a withdrawal of amount burns: rounded half up before revision 9 (v3.5), up from it.
func ScaledWithdraw(revision uint64, amount, liquidityIndex *big.Int) (*big.Int, error) {
	out, err := scaledMath(revision, amount, liquidityIndex, false, true)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledWithdraw: %w", err)
	}
	return out, nil
}

// ScaledBorrow returns the scaled debt a borrow of amount mints, rounded half up before revision 9 (v3.5) and up from it.
// While the reserve has no variable debt the Pool mints at the stored VariableBorrowIndex, not NormalizedVariableDebt.
func ScaledBorrow(revision uint64, amount, borrowIndex *big.Int) (*big.Int, error) {
	out, err := scaledMath(revision, amount, borrowIndex, false, true)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledBorrow: %w", err)
	}
	return out, nil
}

// ScaledRepay returns the scaled debt a repayment of amount burns: rounded half up before revision 9 (v3.5), down from it.
func ScaledRepay(revision uint64, amount, borrowIndex *big.Int) (*big.Int, error) {
	out, err := scaledMath(revision, amount, borrowIndex, false, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: scaledRepay: %w", err)
	}
	return out, nil
}

// APY returns the yearly growth CompoundedInterest gives rate at revision, minus RAY, in ray.
func APY(revision uint64, rate *big.Int) (*big.Int, error) {
	f, err := CompoundedInterest(revision, rate, SecondsPerYear)
	if err != nil {
		return nil, fmt.Errorf("aavev3: apy: %w", err)
	}
	return f.Sub(f, ray), nil
}
