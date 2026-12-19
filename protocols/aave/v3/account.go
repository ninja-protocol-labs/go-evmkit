package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
)

// AccountEMode is the user's eMode category as one position sees it: Collateral when the reserve is in its collateral bitmap (v3.2+) or asset category (v3.0-v3.1).
type AccountEMode struct {
	LTV                  uint16
	LiquidationThreshold uint16
	Collateral           bool
	LTVZero              bool
	Isolated             bool
}

// AccountPosition is one reserve the user supplies as collateral or borrows, with what GenericLogic.calculateUserAccountData reads for it.
type AccountPosition struct {
	Configuration          *ReserveConfiguration
	Price                  *big.Int
	Collateral             bool
	Borrowing              bool
	ScaledBalance          *big.Int
	NormalizedIncome       *big.Int
	ScaledVariableDebt     *big.Int
	NormalizedVariableDebt *big.Int
	StableDebt             *big.Int
	EMode                  *AccountEMode
}

// CalculateUserAccountData returns getUserAccountData for positions at revision, where active rows need a configuration and a nonzero index behind a nonzero balance.
// EMode is nil outside eMode, and Price is the category price where v3.0-v3.1 overrides it.
func CalculateUserAccountData(revision uint64, positions []AccountPosition) (*UserAccountData, error) {
	if revision == 0 {
		return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w: revision 0 is not a Pool revision", bind.ErrInvalidRequest)
	}
	collateral, debt, ltvSum, ltSum := new(big.Int), new(big.Int), new(big.Int), new(big.Int)
	empty := true
	for i := range positions {
		if !positions[i].Collateral && !positions[i].Borrowing {
			continue
		}
		empty = false
		if !inRange(positions[i].Price, maxUint256) {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: price %v is not a uint256", i, bind.ErrInvalidRequest, positions[i].Price)
		}
		cfg := positions[i].Configuration
		if cfg == nil || cfg.Data == nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: configuration is nil", i, bind.ErrInvalidRequest)
		}
		if err := cfg.Validate(); err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: %w", i, bind.ErrInvalidRequest, err)
		}
		unit := new(big.Int).Exp(big.NewInt(10), cfg.Decimals(), nil)
		ltv, lt := cfg.LTV(), cfg.LiquidationThreshold()
		if positions[i].Collateral && (revision >= revisionZeroThresholdCounted || lt.Sign() != 0) {
			if positions[i].ScaledBalance != nil && positions[i].ScaledBalance.Sign() > 0 && positions[i].NormalizedIncome != nil && positions[i].NormalizedIncome.Sign() == 0 {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: normalized income is zero for scaled balance %s", i, bind.ErrInvalidRequest, positions[i].ScaledBalance)
			}
			bal, err := ATokenBalance(revision, positions[i].ScaledBalance, positions[i].NormalizedIncome)
			if err != nil {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
			}
			base, err := mulDiv(bal, positions[i].Price, new(big.Int), unit, false)
			if err != nil {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
			}
			collateral.Add(collateral, base)
			e := positions[i].EMode
			switch {
			case e != nil && e.Collateral:
				lt = big.NewInt(int64(e.LiquidationThreshold))
				if revision >= revisionZeroThresholdCounted && e.LTVZero {
					ltv = new(big.Int)
				} else if revision >= revisionZeroThresholdCounted || ltv.Sign() != 0 {
					ltv = big.NewInt(int64(e.LTV))
				}
			case e != nil && e.Isolated && revision >= revisionIsolatedEMode:
				ltv = new(big.Int)
			}
			ltvSum.Add(ltvSum, new(big.Int).Mul(base, ltv))
			ltSum.Add(ltSum, new(big.Int).Mul(base, lt))
		}
		if !positions[i].Borrowing {
			continue
		}
		if positions[i].ScaledVariableDebt != nil && positions[i].ScaledVariableDebt.Sign() > 0 && positions[i].NormalizedVariableDebt != nil && positions[i].NormalizedVariableDebt.Sign() == 0 {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: normalized variable debt is zero for scaled debt %s", i, bind.ErrInvalidRequest, positions[i].ScaledVariableDebt)
		}
		owed, err := VariableDebtBalance(revision, positions[i].ScaledVariableDebt, positions[i].NormalizedVariableDebt)
		if err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
		}
		if revision < revisionWithoutStableDebt && positions[i].StableDebt != nil {
			if !inRange(positions[i].StableDebt, maxUint256) {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: stable debt %v is not a uint256", i, bind.ErrInvalidRequest, positions[i].StableDebt)
			}
			owed.Add(owed, positions[i].StableDebt)
		}
		base, err := mulDiv(owed, positions[i].Price, new(big.Int), unit, revision >= revisionDirectionalRounding)
		if err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
		}
		debt.Add(debt, base)
	}
	if empty {
		return NewUserAccountData(new(big.Int), new(big.Int), new(big.Int), new(big.Int), new(big.Int), new(big.Int).Set(maxUint256)), nil
	}
	for _, v := range []*big.Int{collateral, debt, ltvSum, ltSum} {
		if v.Cmp(maxUint256) > 0 {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w: a total overflows uint256", ErrMathReverts)
		}
	}
	avgLTV, avgLT := new(big.Int), new(big.Int)
	if collateral.Sign() != 0 {
		avgLTV.Quo(ltvSum, collateral)
		avgLT.Quo(ltSum, collateral)
	}
	hf := new(big.Int).Set(maxUint256)
	if debt.Sign() != 0 {
		num := ltSum
		if revision < revisionDirectionalRounding {
			v, err := mulDiv(collateral, avgLT, halfPct, percent, false)
			if err != nil {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w", err)
			}
			num = v
		}
		v, err := mulDiv(num, wad, new(big.Int).Rsh(debt, 1), debt, false)
		if err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w", err)
		}
		hf = v
		if revision >= revisionDirectionalRounding {
			hf.Quo(hf, percent)
		}
	}
	half := new(big.Int)
	if revision < revisionDirectionalRounding {
		half = halfPct
	}
	avail, err := mulDiv(collateral, avgLTV, half, percent, false)
	if err != nil {
		return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w", err)
	}
	if avail.Cmp(debt) <= 0 {
		avail.SetInt64(0)
	} else {
		avail.Sub(avail, debt)
	}
	return NewUserAccountData(collateral, debt, avail, avgLT, avgLTV, hf), nil
}
