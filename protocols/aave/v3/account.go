package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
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
// Asset is the reserve's underlying asset, so a list can hold each reserve once.
type AccountPosition struct {
	Asset                  *types.Address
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
// EMode is nil outside eMode, and Price is the category price where v3.0-v3.1 overrides it; collateral or debt priced at zero is rejected instead of reading as no value.
// An active row needs a nonzero Asset, each asset may appear once, and every row must be read at one block; a row left out (say a failed read dropped) cannot be detected, so treat any failed read as no result.
func CalculateUserAccountData(revision uint64, positions []AccountPosition) (*UserAccountData, error) {
	if revision == 0 {
		return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w: revision 0 is not a Pool revision", core.ErrInvalidRequest)
	}
	collateral, debt, ltvSum, ltSum := new(big.Int), new(big.Int), new(big.Int), new(big.Int)
	empty := true
	seen := make(map[types.Address]struct{}, len(positions))
	for i := range positions {
		if !positions[i].Collateral && !positions[i].Borrowing {
			continue
		}
		empty = false
		if positions[i].Asset == nil || positions[i].Asset.IsZero() {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: asset is nil or the zero address", i, core.ErrInvalidRequest)
		}
		if _, ok := seen[*positions[i].Asset]; ok {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: asset %s repeats", i, core.ErrInvalidRequest, positions[i].Asset)
		}
		seen[*positions[i].Asset] = struct{}{}
		if !ops.IsUint(positions[i].Price, 256) {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: price %v is not a uint256", i, core.ErrInvalidRequest, positions[i].Price)
		}
		cfg := positions[i].Configuration
		if cfg == nil || cfg.Data == nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: configuration is nil", i, core.ErrInvalidRequest)
		}
		if err := cfg.Validate(); err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: %w", i, core.ErrInvalidRequest, err)
		}
		unit := ops.Pow10(uint(cfg.Decimals().Uint64()))
		ltv, lt := cfg.LTV(), cfg.LiquidationThreshold()
		if positions[i].Collateral && (revision >= revisionZeroThresholdCounted || !ops.BigIsZero(lt)) {
			if ops.BigIsPositive(positions[i].ScaledBalance) && positions[i].NormalizedIncome != nil && ops.BigIsZero(positions[i].NormalizedIncome) {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: normalized income is zero for scaled balance %s", i, core.ErrInvalidRequest, positions[i].ScaledBalance)
			}
			bal, err := ATokenBalance(revision, positions[i].ScaledBalance, positions[i].NormalizedIncome)
			if err != nil {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
			}
			if bal.Sign() > 0 && ops.BigIsZero(positions[i].Price) {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: collateral %s is priced at zero", i, core.ErrInvalidRequest, bal)
			}
			base, err := mulDiv(bal, positions[i].Price, unit, ops.RoundDown)
			if err != nil {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
			}
			collateral.Add(collateral, base)
			e := positions[i].EMode
			switch {
			case e != nil && e.Collateral:
				lt = ops.BigFromUint(e.LiquidationThreshold)
				if revision >= revisionZeroThresholdCounted && e.LTVZero {
					ltv = new(big.Int)
				} else if revision >= revisionZeroThresholdCounted || !ops.BigIsZero(ltv) {
					ltv = ops.BigFromUint(e.LTV)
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
		if ops.BigIsPositive(positions[i].ScaledVariableDebt) && positions[i].NormalizedVariableDebt != nil && ops.BigIsZero(positions[i].NormalizedVariableDebt) {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: normalized variable debt is zero for scaled debt %s", i, core.ErrInvalidRequest, positions[i].ScaledVariableDebt)
		}
		owed, err := VariableDebtBalance(revision, positions[i].ScaledVariableDebt, positions[i].NormalizedVariableDebt)
		if err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
		}
		if revision < revisionWithoutStableDebt && positions[i].StableDebt != nil {
			if !ops.IsUint(positions[i].StableDebt, 256) {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: stable debt %v is not a uint256", i, core.ErrInvalidRequest, positions[i].StableDebt)
			}
			owed.Add(owed, positions[i].StableDebt)
		}
		if owed.Sign() > 0 && ops.BigIsZero(positions[i].Price) {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w: debt %s is priced at zero", i, core.ErrInvalidRequest, owed)
		}
		r := ops.RoundDown
		if revision >= revisionDirectionalRounding {
			r = ops.RoundUp
		}
		base, err := mulDiv(owed, positions[i].Price, unit, r)
		if err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: position %d: %w", i, err)
		}
		debt.Add(debt, base)
	}
	if empty {
		return NewUserAccountData(new(big.Int), new(big.Int), new(big.Int), new(big.Int), new(big.Int), ops.BigCopy(maxUint256)), nil
	}
	for _, v := range []*big.Int{collateral, debt, ltvSum, ltSum} {
		if !ops.IsUint(v, 256) {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w: a total overflows uint256", ErrMathReverts)
		}
	}
	avgLTV, avgLT := new(big.Int), new(big.Int)
	if !ops.BigIsZero(collateral) {
		avgLTV.Quo(ltvSum, collateral)
		avgLT.Quo(ltSum, collateral)
	}
	hf := ops.BigCopy(maxUint256)
	if !ops.BigIsZero(debt) {
		num := ltSum
		if revision < revisionDirectionalRounding {
			v, err := mulDiv(collateral, avgLT, percent, ops.RoundHalfUp)
			if err != nil {
				return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w", err)
			}
			num = v
		}
		v, err := mulDiv(num, wad, debt, ops.RoundHalfUp)
		if err != nil {
			return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w", err)
		}
		hf = v
		if revision >= revisionDirectionalRounding {
			hf.Quo(hf, percent)
		}
	}
	r := ops.RoundDown
	if revision < revisionDirectionalRounding {
		r = ops.RoundHalfUp
	}
	avail, err := mulDiv(collateral, avgLTV, percent, r)
	if err != nil {
		return nil, fmt.Errorf("aavev3: calculateUserAccountData: %w", err)
	}
	if ops.BigLte(avail, debt) {
		avail.SetInt64(0)
	} else {
		avail.Sub(avail, debt)
	}
	return NewUserAccountData(collateral, debt, avail, avgLT, avgLTV, hf), nil
}
