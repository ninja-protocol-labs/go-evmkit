package v4

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

func TestLinearInterestAndPremiumRay(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)

	v, err := LinearInterest(ray, 365*24*60*60)
	require.NoError(t, err)
	require.Equal(t, "2000000000000000000000000000", v.String())

	v, err = LinearInterest(big.NewInt(0), 0)
	require.NoError(t, err)
	require.Equal(t, ray, v)

	_, err = LinearInterest(new(big.Int).Lsh(big.NewInt(1), 96), 1)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = LinearInterest(nil, 1)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = LinearInterest(big.NewInt(1), 1<<40)
	require.ErrorIs(t, err, core.ErrInvalidRequest)

	v, err = PremiumRay(big.NewInt(2), big.NewInt(-5), ray)
	require.NoError(t, err)
	require.Equal(t, "2000000000000000000000000005", v.String())

	v, err = PremiumRay(big.NewInt(1), ray, ray)
	require.NoError(t, err)
	require.Zero(t, v.Sign())

	_, err = PremiumRay(big.NewInt(1), new(big.Int).Add(ray, big.NewInt(1)), ray)
	require.ErrorIs(t, err, ErrMathReverts)

	mx := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(1))
	v, err = PremiumRay(mx, big.NewInt(0), big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, mx, v)
	_, err = PremiumRay(new(big.Int).Add(mx, big.NewInt(1)), big.NewInt(0), big.NewInt(1))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = PremiumRay(big.NewInt(1), big.NewInt(-1), mx)
	require.ErrorIs(t, err, ErrMathReverts)

	_, err = PremiumRay(nil, big.NewInt(0), ray)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = PremiumRay(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), 255), ray)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
}

func TestDrawnIndexAndAssetState(t *testing.T) {
	r := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	a := &HubAsset{
		Liquidity:           big.NewInt(990),
		RealizedFees:        big.NewInt(0),
		AddedShares:         big.NewInt(1000),
		Swept:               big.NewInt(0),
		PremiumOffsetRay:    big.NewInt(0),
		DrawnShares:         big.NewInt(100),
		PremiumShares:       big.NewInt(0),
		LiquidityFee:        1000,
		DrawnIndex:          r,
		DrawnRate:           new(big.Int).Quo(r, big.NewInt(10)),
		LastUpdateTimestamp: big.NewInt(0),
		DeficitRay:          big.NewInt(0),
	}

	idx, err := DrawnIndex(a, 365*24*60*60)
	require.NoError(t, err)
	require.Equal(t, "1100000000000000000000000000", idx.String())

	fees, err := UnrealizedFees(a, idx)
	require.NoError(t, err)
	require.Equal(t, "1", fees.String())

	fees, err = UnrealizedFees(a, r)
	require.NoError(t, err)
	require.Zero(t, fees.Sign())

	s, err := NewHubAssetState(a, 365*24*60*60)
	require.NoError(t, err)
	require.Equal(t, idx, s.DrawnIndex)
	require.Equal(t, "1099", s.AddedAssets.String())
	require.Equal(t, "1000", s.AddedShares.String())

	owed, err := AssetOwed(a, 365*24*60*60)
	require.NoError(t, err)
	require.Equal(t, "110", owed.Drawn.String())
	require.Zero(t, owed.Premium.Sign())

	b := *a
	b.LastUpdateTimestamp = big.NewInt(10)
	_, err = DrawnIndex(&b, 9)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = NewHubAssetState(&b, 9)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = AssetOwed(&b, 9)
	require.ErrorIs(t, err, ErrMathReverts)

	b.DrawnShares = big.NewInt(0)
	idx, err = DrawnIndex(&b, 9)
	require.NoError(t, err)
	require.Equal(t, r, idx)

	b = *a
	b.Liquidity = new(big.Int).Lsh(big.NewInt(1), 119)
	b.Swept = new(big.Int).Lsh(big.NewInt(1), 119)
	_, err = NewHubAssetState(&b, 365*24*60*60)
	require.ErrorIs(t, err, ErrMathReverts)

	b = *a
	b.RealizedFees = big.NewInt(1100)
	_, err = NewHubAssetState(&b, 365*24*60*60)
	require.ErrorIs(t, err, ErrMathReverts)

	_, err = DrawnIndex(nil, 0)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = UnrealizedFees(a, nil)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = NewHubAssetState(&HubAsset{}, 0)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
}

func TestSharesMathAndPreviewsRound(t *testing.T) {
	v, err := ToSharesDown(big.NewInt(10), big.NewInt(3e6), big.NewInt(1e6))
	require.NoError(t, err)
	require.Equal(t, "5", v.String())
	v, err = ToSharesUp(big.NewInt(10), big.NewInt(3e6), big.NewInt(1e6))
	require.NoError(t, err)
	require.Equal(t, "5", v.String())
	v, err = ToSharesUp(big.NewInt(11), big.NewInt(3e6), big.NewInt(1e6))
	require.NoError(t, err)
	require.Equal(t, "6", v.String())
	v, err = ToAssetsDown(big.NewInt(5), big.NewInt(3e6), big.NewInt(1e6))
	require.NoError(t, err)
	require.Equal(t, "10", v.String())
	v, err = ToAssetsUp(big.NewInt(3), big.NewInt(1e6), big.NewInt(3e6))
	require.NoError(t, err)
	require.Equal(t, "2", v.String())

	mx := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	v, err = ToAssetsDown(mx, big.NewInt(0), big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, mx, v)
	_, err = ToAssetsDown(mx, big.NewInt(1), big.NewInt(0))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = ToSharesDown(big.NewInt(1), mx, big.NewInt(0))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = ToSharesDown(nil, big.NewInt(0), big.NewInt(0))
	require.ErrorIs(t, err, core.ErrInvalidRequest)

	s := &HubAssetState{DrawnIndex: new(big.Int).Mul(big.NewInt(15), new(big.Int).Exp(big.NewInt(10), big.NewInt(26), nil)), AddedAssets: big.NewInt(2e6), AddedShares: big.NewInt(0)}
	one := big.NewInt(1)
	v, err = s.PreviewAddByAssets(one)
	require.NoError(t, err)
	require.Equal(t, "0", v.String())
	v, err = s.PreviewRemoveByAssets(one)
	require.NoError(t, err)
	require.Equal(t, "1", v.String())
	v, err = s.PreviewAddByShares(one)
	require.NoError(t, err)
	require.Equal(t, "3", v.String())
	v, err = s.PreviewRemoveByShares(one)
	require.NoError(t, err)
	require.Equal(t, "3", v.String())
	v, err = s.PreviewDrawByAssets(one)
	require.NoError(t, err)
	require.Equal(t, "1", v.String())
	v, err = s.PreviewRestoreByAssets(one)
	require.NoError(t, err)
	require.Equal(t, "0", v.String())
	v, err = s.PreviewDrawByShares(one)
	require.NoError(t, err)
	require.Equal(t, "1", v.String())
	v, err = s.PreviewRestoreByShares(one)
	require.NoError(t, err)
	require.Equal(t, "2", v.String())

	_, err = (&HubAssetState{DrawnIndex: big.NewInt(0)}).PreviewDrawByAssets(one)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = s.PreviewRestoreByShares(mx)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = s.PreviewDrawByShares(big.NewInt(-1))
	require.ErrorIs(t, err, core.ErrInvalidRequest)
}

func TestToValueAndUserDebt(t *testing.T) {
	v, err := ToValue(big.NewInt(5e18), 18, big.NewInt(1492e8))
	require.NoError(t, err)
	require.Equal(t, "746000000000000000000000000000", v.String())

	v, err = ToValue(big.NewInt(1e6), 6, big.NewInt(1e8))
	require.NoError(t, err)
	require.Equal(t, "100000000000000000000000000", v.String())

	_, err = ToValue(big.NewInt(1), 19, big.NewInt(1))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = ToValue(new(big.Int).Lsh(big.NewInt(1), 255), 18, big.NewInt(2))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = ToValue(new(big.Int).Lsh(big.NewInt(1), 250), 0, big.NewInt(1))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = ToValue(big.NewInt(1), 18, nil)
	require.ErrorIs(t, err, core.ErrInvalidRequest)

	idx := new(big.Int).Mul(big.NewInt(15), new(big.Int).Exp(big.NewInt(10), big.NewInt(26), nil))
	p := NewUserPosition(big.NewInt(3), big.NewInt(1), big.NewInt(0), big.NewInt(0), 0)
	d, err := UserDebt(p, idx)
	require.NoError(t, err)
	require.Equal(t, "5", d.Drawn.String())
	require.Equal(t, "2", d.Premium.String())

	total, err := UserTotalDebt(p, idx)
	require.NoError(t, err)
	require.Equal(t, "7", total.String())

	pr, err := UserPremiumDebtRay(p, idx)
	require.NoError(t, err)
	require.Equal(t, idx, pr)

	q := NewUserPosition(big.NewInt(0), big.NewInt(1), new(big.Int).Mul(big.NewInt(2), new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)), big.NewInt(0), 0)
	_, err = UserDebt(q, idx)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = UserTotalDebt(q, idx)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = UserPremiumDebtRay(q, idx)
	require.ErrorIs(t, err, ErrMathReverts)

	_, err = UserDebt(nil, idx)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = UserTotalDebt(p, nil)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = UserPremiumDebtRay(p, big.NewInt(-1))
	require.ErrorIs(t, err, core.ErrInvalidRequest)
}

func TestCalculateUserAccountData(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)

	acc, err := CalculateUserAccountData(nil)
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), acc.HealthFactor)
	require.Zero(t, acc.TotalCollateralValue.Sign())
	require.Zero(t, acc.RiskPremium.Sign())

	acc, err = CalculateUserAccountData([]AccountReserve{{
		ReserveID: big.NewInt(0),
		Status:    NewUserReserveStatus(true, true),
		Reserve:   NewReserve(nil, nil, 0, 6, big.NewInt(500), 0, 0),
		Position:  NewUserPosition(big.NewInt(50e6), big.NewInt(0), big.NewInt(0), big.NewInt(100e6), 0),
		Config:    NewDynamicReserveConfig(8000, 0, 0),
		Price:     big.NewInt(1e8),
		Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(100e6), AddedShares: big.NewInt(100e6)},
	}})
	require.NoError(t, err)
	require.Equal(t, "10000000000000000000000000000", acc.TotalCollateralValue.String())
	require.Equal(t, "5000000000000000000000000000000000000000000000000000000", acc.TotalDebtValueRay.String())
	require.Equal(t, "1600000000000000000", acc.HealthFactor.String())
	require.Equal(t, "800000000000000000", acc.AvgCollateralFactor.String())
	require.Equal(t, "500", acc.RiskPremium.String())
	require.Equal(t, "1", acc.ActiveCollateralCount.String())
	require.Equal(t, "1", acc.BorrowCount.String())

	acc, err = CalculateUserAccountData([]AccountReserve{
		{
			ReserveID: big.NewInt(1),
			Status:    NewUserReserveStatus(true, false),
			Reserve:   NewReserve(nil, nil, 0, 6, big.NewInt(2000), 0, 0),
			Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
			Config:    NewDynamicReserveConfig(7000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
		},
		{
			ReserveID: big.NewInt(2),
			Status:    NewUserReserveStatus(true, false),
			Reserve:   NewReserve(nil, nil, 1, 6, big.NewInt(500), 0, 0),
			Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
			Config:    NewDynamicReserveConfig(9000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
		},
		{
			ReserveID: big.NewInt(3),
			Status:    NewUserReserveStatus(true, true),
			Reserve:   NewReserve(nil, nil, 2, 6, big.NewInt(100), 0, 0),
			Position:  NewUserPosition(big.NewInt(50e6), big.NewInt(0), big.NewInt(0), big.NewInt(0), 0),
			Config:    NewDynamicReserveConfig(8000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "1100", acc.RiskPremium.String())
	require.Equal(t, "800000000000000000", acc.AvgCollateralFactor.String())
	require.Equal(t, "960000000000000000", acc.HealthFactor.String())
	require.Equal(t, "2", acc.ActiveCollateralCount.String())

	swapped, err := CalculateUserAccountData([]AccountReserve{
		{
			ReserveID: big.NewInt(3),
			Status:    NewUserReserveStatus(true, true),
			Reserve:   NewReserve(nil, nil, 2, 6, big.NewInt(100), 0, 0),
			Position:  NewUserPosition(big.NewInt(50e6), big.NewInt(0), big.NewInt(0), big.NewInt(0), 0),
			Config:    NewDynamicReserveConfig(8000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
		},
		{
			ReserveID: big.NewInt(2),
			Status:    NewUserReserveStatus(true, false),
			Reserve:   NewReserve(nil, nil, 1, 6, big.NewInt(500), 0, 0),
			Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
			Config:    NewDynamicReserveConfig(9000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
		},
		{
			ReserveID: big.NewInt(1),
			Status:    NewUserReserveStatus(true, false),
			Reserve:   NewReserve(nil, nil, 0, 6, big.NewInt(2000), 0, 0),
			Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
			Config:    NewDynamicReserveConfig(7000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
		},
	})
	require.NoError(t, err)
	require.Equal(t, acc, swapped)

	_, err = CalculateUserAccountData([]AccountReserve{
		{
			ReserveID: big.NewInt(7),
			Status:    NewUserReserveStatus(true, false),
			Reserve:   NewReserve(nil, nil, 0, 6, big.NewInt(500), 0, 0),
			Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
			Config:    NewDynamicReserveConfig(9000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(30e6), AddedShares: big.NewInt(30e6)},
		},
		{
			ReserveID: big.NewInt(7),
			Status:    NewUserReserveStatus(true, false),
			Reserve:   NewReserve(nil, nil, 0, 6, big.NewInt(500), 0, 0),
			Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
			Config:    NewDynamicReserveConfig(9000, 0, 0),
			Price:     big.NewInt(1e8),
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(30e6), AddedShares: big.NewInt(30e6)},
		},
	})
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.ErrorContains(t, err, "reserve 1 repeats reserve id 7")

	_, err = CalculateUserAccountData([]AccountReserve{{
		Status:   NewUserReserveStatus(true, false),
		Reserve:  NewReserve(nil, nil, 0, 6, big.NewInt(500), 0, 0),
		Position: NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(30e6), 0),
		Config:   NewDynamicReserveConfig(9000, 0, 0),
		Price:    big.NewInt(1e8),
		Asset:    &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(30e6), AddedShares: big.NewInt(30e6)},
	}})
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.ErrorContains(t, err, "reserve id <nil> is not a uint256")

	_, err = CalculateUserAccountData([]AccountReserve{{
		ReserveID: big.NewInt(4),
		Status:    NewUserReserveStatus(true, false),
		Reserve:   NewReserve(nil, nil, 0, 6, new(big.Int).Lsh(big.NewInt(1), 32), 0, 0),
		Position:  NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(1), 0),
		Config:    NewDynamicReserveConfig(8000, 0, 0),
		Price:     big.NewInt(1e8),
		Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)},
	}})
	require.ErrorIs(t, err, core.ErrInvalidRequest)

	_, err = CalculateUserAccountData([]AccountReserve{{Status: NewUserReserveStatus(true, false)}})
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	var nilReserve *AccountReserve
	require.ErrorIs(t, nilReserve.Validate(), core.ErrInvalidRequest)
}

func TestLiquidationBonusAndAmounts(t *testing.T) {
	cfg := NewLiquidationConfig(big.NewInt(1e18), 9e17, 5000)
	v, err := LiquidationBonus(cfg, 10500, big.NewInt(8e17))
	require.NoError(t, err)
	require.Equal(t, "10500", v.String())
	v, err = LiquidationBonus(cfg, 10500, big.NewInt(9e17))
	require.NoError(t, err)
	require.Equal(t, "10500", v.String())
	v, err = LiquidationBonus(cfg, 10500, big.NewInt(1e18))
	require.NoError(t, err)
	require.Equal(t, "10250", v.String())
	v, err = LiquidationBonus(cfg, 10500, big.NewInt(95e16))
	require.NoError(t, err)
	require.Equal(t, "10375", v.String())

	_, err = LiquidationBonus(cfg, 10500, big.NewInt(1e18+1))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = LiquidationBonus(cfg, 9999, big.NewInt(1e18))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = LiquidationBonus(nil, 10500, big.NewInt(1e18))
	require.ErrorIs(t, err, core.ErrInvalidRequest)

	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	p := &LiquidationAmountsParams{
		Collateral:         &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(1e18), AddedShares: big.NewInt(1e18)},
		SuppliedShares:     big.NewInt(1e18),
		CollateralDecimals: 18,
		CollateralPrice:    big.NewInt(1e8),
		DrawnShares:        big.NewInt(500),
		PremiumDebtRay:     big.NewInt(0),
		DrawnIndex:         ray,
		TotalDebtValueRay:  new(big.Int).Mul(big.NewInt(5e17), new(big.Int).Exp(big.NewInt(10), big.NewInt(32), nil)),
		DebtDecimals:       6,
		DebtPrice:          big.NewInt(1e8),
		DebtToCover:        big.NewInt(1),
		HealthFactor:       big.NewInt(5e17),
		Config:             cfg,
		Dynamic:            NewDynamicReserveConfig(8000, 10500, 0),
	}
	_, err = CalculateLiquidationAmounts(p)
	require.ErrorIs(t, err, ErrMustNotLeaveDust)

	p.DebtToCover = big.NewInt(500)
	out, err := CalculateLiquidationAmounts(p)
	require.NoError(t, err)
	require.Equal(t, "500", out.DrawnSharesToLiquidate.String())
	require.Zero(t, out.PremiumDebtRayToLiquidate.Sign())
	require.Equal(t, out.CollateralSharesToLiquidate, out.CollateralSharesToLiquidator)
	require.Equal(t, "525000000000000", out.CollateralSharesToLiquidate.String())

	p.Dynamic = NewDynamicReserveConfig(8000, 10500, 10000)
	out, err = CalculateLiquidationAmounts(p)
	require.NoError(t, err)
	require.Equal(t, "500000000000000", out.CollateralSharesToLiquidator.String())

	p.HealthFactor = big.NewInt(2e18)
	_, err = CalculateLiquidationAmounts(p)
	require.ErrorIs(t, err, ErrMathReverts)

	_, err = CalculateLiquidationAmounts(nil)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	p.Dynamic = nil
	require.ErrorIs(t, p.Validate(), core.ErrInvalidRequest)
}

type mathCaseReserve struct {
	Coll          bool     `json:"coll"`
	Borrow        bool     `json:"borrow"`
	CF            uint16   `json:"cf"`
	Risk          *big.Int `json:"risk"`
	Dec           uint8    `json:"dec"`
	Price         *big.Int `json:"price"`
	Supplied      *big.Int `json:"supplied"`
	DrawnShares   *big.Int `json:"drawnShares"`
	PremiumShares *big.Int `json:"premiumShares"`
	Offset        *big.Int `json:"offset"`
	Idx           *big.Int `json:"idx"`
	AddedAssets   *big.Int `json:"addedAssets"`
	AddedShares   *big.Int `json:"addedShares"`
}

type mathCaseInput struct {
	Rate              *big.Int `json:"rate"`
	Elapsed           uint64   `json:"elapsed"`
	X                 *big.Int `json:"x"`
	TA                *big.Int `json:"ta"`
	TS                *big.Int `json:"ts"`
	Amount            *big.Int `json:"amount"`
	Decimals          uint8    `json:"decimals"`
	Price             *big.Int `json:"price"`
	Shares            *big.Int `json:"shares"`
	Offset            *big.Int `json:"offset"`
	Index             *big.Int `json:"index"`
	HFMax             uint64   `json:"hfMax"`
	Factor            uint16   `json:"factor"`
	HF                *big.Int `json:"hf"`
	Max               uint32   `json:"max"`
	Liquidity         *big.Int `json:"liquidity"`
	RealizedFees      *big.Int `json:"realizedFees"`
	AddedShares       *big.Int `json:"addedShares"`
	Swept             *big.Int `json:"swept"`
	PremiumOffsetRay  *big.Int `json:"premiumOffsetRay"`
	DrawnShares       *big.Int `json:"drawnShares"`
	PremiumShares     *big.Int `json:"premiumShares"`
	LiquidityFee      uint16   `json:"liquidityFee"`
	DrawnIndex        *big.Int `json:"drawnIndex"`
	DrawnRate         *big.Int `json:"drawnRate"`
	LastUpdate        *big.Int `json:"lastUpdate"`
	DeficitRay        *big.Int `json:"deficitRay"`
	AddedAssets       *big.Int `json:"addedAssets"`
	SuppliedShares    *big.Int `json:"suppliedShares"`
	CDec              uint8    `json:"cDec"`
	CPrice            *big.Int `json:"cPrice"`
	PremiumDebtRay    *big.Int `json:"premiumDebtRay"`
	TotalDebtValueRay *big.Int `json:"totalDebtValueRay"`
	DDec              uint8    `json:"dDec"`
	DPrice            *big.Int `json:"dPrice"`
	DebtToCover       *big.Int `json:"debtToCover"`
	CF                uint16   `json:"cf"`
	MaxBonus          uint32   `json:"maxBonus"`
	Target            *big.Int `json:"target"`
	Fee               uint16   `json:"fee"`

	Reserves []mathCaseReserve `json:"reserves"`
}

type mathCase struct {
	Kind string        `json:"kind"`
	In   mathCaseInput `json:"in"`
	Out  []string      `json:"out"`
}

type mathCases struct {
	Source string     `json:"source"`
	Cases  []mathCase `json:"cases"`
}

func TestMathMatchesSolidity(t *testing.T) {
	raw, err := os.ReadFile("testdata/math_cases.json")
	require.NoError(t, err)
	var g mathCases
	require.NoError(t, json.Unmarshal(raw, &g))
	require.Len(t, g.Cases, 2550)
	kinds := map[string]int{}
	for i := range g.Cases {
		kinds[(&g.Cases[i]).Kind]++
	}
	require.Equal(t, map[string]int{"liquidation": 600, "asset": 400, "account": 400, "shares": 300, "bonus": 300, "value": 200, "premium": 200, "linear": 150}, kinds)

	slotMin := new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 199))
	slotMax := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 199), big.NewInt(1))
	var outOfSlot, unpriced, accounts int
	for i, c := range g.Cases {
		name := fmt.Sprintf("case %d %s", i, c.Kind)
		var got []string
		switch c.Kind {
		case "linear":
			v, err := LinearInterest(c.In.Rate, c.In.Elapsed)
			require.NoError(t, err, name)
			got = []string{v.String()}
		case "shares":
			for _, f := range []func(x, ta, ts *big.Int) (*big.Int, error){ToSharesDown, ToSharesUp, ToAssetsDown, ToAssetsUp} {
				v, err := f(c.In.X, c.In.TA, c.In.TS)
				if err != nil {
					require.ErrorIs(t, err, ErrMathReverts, name)
					got = append(got, "REVERT")
					continue
				}
				got = append(got, v.String())
			}
		case "value":
			v, err := ToValue(c.In.Amount, c.In.Decimals, c.In.Price)
			if err != nil {
				require.ErrorIs(t, err, ErrMathReverts, name)
				got = []string{"REVERT"}
				break
			}
			got = []string{v.String()}
		case "premium":
			v, err := PremiumRay(c.In.Shares, c.In.Offset, c.In.Index)
			if err != nil {
				require.ErrorIs(t, err, ErrMathReverts, name)
				got = []string{"REVERT"}
				break
			}
			got = []string{v.String()}
		case "bonus":
			v, err := LiquidationBonus(NewLiquidationConfig(big.NewInt(0), c.In.HFMax, c.In.Factor), c.In.Max, c.In.HF)
			if err != nil {
				require.ErrorIs(t, err, ErrMathReverts, name)
				got = []string{"REVERT"}
				break
			}
			got = []string{v.String()}
		case "asset":
			a := &HubAsset{
				Liquidity:           c.In.Liquidity,
				RealizedFees:        c.In.RealizedFees,
				AddedShares:         c.In.AddedShares,
				Swept:               c.In.Swept,
				PremiumOffsetRay:    c.In.PremiumOffsetRay,
				DrawnShares:         c.In.DrawnShares,
				PremiumShares:       c.In.PremiumShares,
				LiquidityFee:        c.In.LiquidityFee,
				DrawnIndex:          c.In.DrawnIndex,
				DrawnRate:           c.In.DrawnRate,
				LastUpdateTimestamp: c.In.LastUpdate,
				DeficitRay:          c.In.DeficitRay,
			}
			ts := c.In.TS.Uint64()
			idx, err := DrawnIndex(a, ts)
			if err != nil {
				require.ErrorIs(t, err, ErrMathReverts, name)
				got = append(got, "REVERT")
			} else {
				got = append(got, idx.String())
			}
			st, serr := NewHubAssetState(a, ts)
			if serr != nil {
				require.ErrorIs(t, serr, ErrMathReverts, name)
				got = append(got, "REVERT")
			} else {
				got = append(got, st.AddedAssets.String())
			}
			if err != nil {
				got = append(got, "REVERT", "REVERT")
			} else {
				fees, ferr := UnrealizedFees(a, idx)
				if ferr != nil {
					require.ErrorIs(t, ferr, ErrMathReverts, name)
					got = append(got, "REVERT")
				} else {
					got = append(got, fees.String())
				}
				owed, oerr := AssetOwed(a, ts)
				if oerr != nil {
					require.ErrorIs(t, oerr, ErrMathReverts, name)
					got = append(got, "REVERT")
				} else {
					got = append(got, owed.Drawn.String()+" "+owed.Premium.String())
				}
			}
			for k := range 8 {
				if (k < 4 && serr != nil) || (k >= 4 && err != nil) {
					got = append(got, "REVERT")
					continue
				}
				s := st
				if k >= 4 {
					s = &HubAssetState{DrawnIndex: idx}
				}
				var v *big.Int
				var perr error
				switch k {
				case 0:
					v, perr = s.PreviewAddByAssets(c.In.X)
				case 1:
					v, perr = s.PreviewAddByShares(c.In.X)
				case 2:
					v, perr = s.PreviewRemoveByAssets(c.In.X)
				case 3:
					v, perr = s.PreviewRemoveByShares(c.In.X)
				case 4:
					v, perr = s.PreviewDrawByAssets(c.In.X)
				case 5:
					v, perr = s.PreviewDrawByShares(c.In.X)
				case 6:
					v, perr = s.PreviewRestoreByAssets(c.In.X)
				default:
					v, perr = s.PreviewRestoreByShares(c.In.X)
				}
				if perr != nil {
					require.ErrorIs(t, perr, ErrMathReverts, name)
					got = append(got, "REVERT")
					continue
				}
				got = append(got, v.String())
			}
		case "account":
			rs := make([]AccountReserve, len(c.In.Reserves))
			for j, r := range c.In.Reserves {
				rs[j] = AccountReserve{
					ReserveID: big.NewInt(int64(j)),
					Status:    NewUserReserveStatus(r.Coll, r.Borrow),
					Reserve:   &Reserve{Decimals: r.Dec, CollateralRisk: r.Risk},
					Position:  NewUserPosition(r.DrawnShares, r.PremiumShares, r.Offset, r.Supplied, 0),
					Config:    NewDynamicReserveConfig(r.CF, 0, 0),
					Price:     r.Price,
					Asset:     &HubAssetState{DrawnIndex: r.Idx, AddedAssets: r.AddedAssets, AddedShares: r.AddedShares},
				}
			}
			a, err := CalculateUserAccountData(rs)
			var wide, zero bool
			for _, r := range c.In.Reserves {
				wide = wide || r.Supplied.BitLen() > 120 || r.DrawnShares.BitLen() > 120 || r.PremiumShares.BitLen() > 120 || r.Offset.Cmp(slotMin) < 0 || r.Offset.Cmp(slotMax) > 0
				zero = zero || ((r.Coll || r.Borrow) && r.Price.Sign() == 0)
			}
			if wide {
				require.ErrorIs(t, err, core.ErrInvalidRequest, name)
				outOfSlot++
				continue
			}
			if zero {
				require.True(t, errors.Is(err, ErrInvalidPrice) || errors.Is(err, ErrMathReverts), name)
				unpriced++
				continue
			}
			accounts++
			if err != nil {
				require.ErrorIs(t, err, ErrMathReverts, name)
				got = []string{"REVERT"}
				break
			}
			got = []string{strings.Join([]string{
				a.RiskPremium.String(),
				a.AvgCollateralFactor.String(),
				a.HealthFactor.String(),
				a.TotalCollateralValue.String(),
				a.TotalDebtValueRay.String(),
				a.ActiveCollateralCount.String(),
				a.BorrowCount.String(),
			}, " ")}
		case "liquidation":
			r, err := CalculateLiquidationAmounts(&LiquidationAmountsParams{
				Collateral:         &HubAssetState{AddedAssets: c.In.AddedAssets, AddedShares: c.In.AddedShares, DrawnIndex: big.NewInt(0)},
				SuppliedShares:     c.In.SuppliedShares,
				CollateralDecimals: c.In.CDec,
				CollateralPrice:    c.In.CPrice,
				DrawnShares:        c.In.DrawnShares,
				PremiumDebtRay:     c.In.PremiumDebtRay,
				DrawnIndex:         c.In.DrawnIndex,
				TotalDebtValueRay:  c.In.TotalDebtValueRay,
				DebtDecimals:       c.In.DDec,
				DebtPrice:          c.In.DPrice,
				DebtToCover:        c.In.DebtToCover,
				HealthFactor:       c.In.HF,
				Config:             NewLiquidationConfig(c.In.Target, c.In.HFMax, c.In.Factor),
				Dynamic:            NewDynamicReserveConfig(c.In.CF, c.In.MaxBonus, c.In.Fee),
			})
			switch {
			case err == nil:
				got = []string{strings.Join([]string{
					r.CollateralSharesToLiquidate.String(),
					r.CollateralSharesToLiquidator.String(),
					r.DrawnSharesToLiquidate.String(),
					r.PremiumDebtRayToLiquidate.String(),
				}, " ")}
			case c.Out[0] == "DUST":
				require.ErrorIs(t, err, ErrMustNotLeaveDust, name)
				got = []string{"DUST"}
			default:
				require.ErrorIs(t, err, ErrMathReverts, name)
				got = []string{"REVERT"}
			}
		default:
			t.Fatalf("%s: unknown kind", name)
		}
		require.Equal(t, c.Out, got, name)
	}
	require.Equal(t, 70, outOfSlot)
	require.Equal(t, 3, unpriced)
	require.Equal(t, 327, accounts)
}

func TestCalculateUserAccountDataRejectsUnpricedAndUnriskedReserves(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	maxHF := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	for _, tc := range []struct {
		coll, borrow bool
		price        *big.Int
		risk         *big.Int
		err          error
	}{
		{true, true, big.NewInt(1e8), big.NewInt(500), nil},
		{false, true, big.NewInt(0), big.NewInt(500), ErrInvalidPrice},
		{true, false, big.NewInt(0), big.NewInt(500), ErrInvalidPrice},
		{true, true, nil, big.NewInt(500), core.ErrInvalidRequest},
		{true, true, big.NewInt(-1), big.NewInt(500), core.ErrInvalidRequest},
		{false, false, big.NewInt(0), big.NewInt(500), nil},
		{true, true, big.NewInt(1e8), nil, core.ErrInvalidRequest},
		{true, true, big.NewInt(1e8), big.NewInt(-1), core.ErrInvalidRequest},
		{true, true, big.NewInt(1e8), big.NewInt(0), nil},
		{true, true, big.NewInt(1e8), big.NewInt(1<<24 - 1), nil},
		{true, true, big.NewInt(1e8), big.NewInt(1 << 24), core.ErrInvalidRequest},
	} {
		acc, err := CalculateUserAccountData([]AccountReserve{{
			ReserveID: big.NewInt(0),
			Status:    NewUserReserveStatus(tc.coll, tc.borrow),
			Reserve:   &Reserve{Decimals: 6, CollateralRisk: tc.risk},
			Position:  NewUserPosition(big.NewInt(50e6), big.NewInt(0), big.NewInt(0), big.NewInt(100e6), 0),
			Config:    NewDynamicReserveConfig(8000, 0, 0),
			Price:     tc.price,
			Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(100e6), AddedShares: big.NewInt(100e6)},
		}})
		if tc.err != nil {
			require.Nil(t, acc, "%+v", tc)
			require.ErrorIs(t, err, tc.err, "%+v", tc)
			continue
		}
		require.NoError(t, err, "%+v", tc)
		if tc.borrow {
			require.Equal(t, "1600000000000000000", acc.HealthFactor.String(), "%+v", tc)
			require.Equal(t, tc.risk.String(), acc.RiskPremium.String(), "%+v", tc)
			continue
		}
		require.Equal(t, maxHF, acc.HealthFactor)
		require.Zero(t, acc.BorrowCount.Sign())
	}
}

func TestHubAssetStatePreviewsRejectNilState(t *testing.T) {
	var nilState *HubAssetState
	noIndex := &HubAssetState{AddedAssets: big.NewInt(1), AddedShares: big.NewInt(1)}
	empty := &HubAssetState{DrawnIndex: new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil), AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)}

	for name, preview := range map[string]func(s *HubAssetState, x *big.Int) (*big.Int, error){
		"previewAddByAssets":     (*HubAssetState).PreviewAddByAssets,
		"previewAddByShares":     (*HubAssetState).PreviewAddByShares,
		"previewRemoveByAssets":  (*HubAssetState).PreviewRemoveByAssets,
		"previewRemoveByShares":  (*HubAssetState).PreviewRemoveByShares,
		"previewDrawByAssets":    (*HubAssetState).PreviewDrawByAssets,
		"previewDrawByShares":    (*HubAssetState).PreviewDrawByShares,
		"previewRestoreByAssets": (*HubAssetState).PreviewRestoreByAssets,
		"previewRestoreByShares": (*HubAssetState).PreviewRestoreByShares,
	} {
		v, err := preview(nilState, big.NewInt(1))
		require.Nil(t, v, name)
		require.ErrorIs(t, err, core.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)

		v, err = preview(empty, big.NewInt(1_000_000))
		require.NoError(t, err, name)
		require.Equal(t, "1000000", v.String(), name)
	}

	for name, preview := range map[string]func(s *HubAssetState, x *big.Int) (*big.Int, error){
		"previewDrawByAssets":    (*HubAssetState).PreviewDrawByAssets,
		"previewDrawByShares":    (*HubAssetState).PreviewDrawByShares,
		"previewRestoreByAssets": (*HubAssetState).PreviewRestoreByAssets,
		"previewRestoreByShares": (*HubAssetState).PreviewRestoreByShares,
	} {
		v, err := preview(noIndex, big.NewInt(1))
		require.Nil(t, v, name)
		require.ErrorIs(t, err, core.ErrInvalidRequest, name)
		require.False(t, errors.Is(err, ErrMathReverts), name)
	}

	v, err := noIndex.PreviewAddByAssets(big.NewInt(1))
	require.NoError(t, err)
	require.Equal(t, "1", v.String())
}

func TestAccountReserveValidateRejectsEachField(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	lim := new(big.Int).Lsh(big.NewInt(1), 256)
	r := AccountReserve{
		ReserveID: big.NewInt(3),
		Status:    NewUserReserveStatus(true, true),
		Reserve:   &Reserve{Decimals: 6, CollateralRisk: big.NewInt(500)},
		Position:  NewUserPosition(big.NewInt(50e6), big.NewInt(0), big.NewInt(0), big.NewInt(100e6), 0),
		Config:    NewDynamicReserveConfig(8000, 0, 0),
		Price:     big.NewInt(1e8),
		Asset:     &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(100e6), AddedShares: big.NewInt(100e6)},
	}
	require.NoError(t, r.Validate())
	require.ErrorIs(t, (*AccountReserve)(nil).Validate(), core.ErrInvalidRequest)

	c := r
	c.ReserveID = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.ReserveID = big.NewInt(-1)
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.ReserveID = lim
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.ReserveID = new(big.Int).Sub(lim, big.NewInt(1))
	require.NoError(t, c.Validate())

	c = r
	c.Status = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = r
	c.Reserve = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = r
	c.Config = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = r
	c.Asset = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = r
	c.Position = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Position = NewUserPosition(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(0), big.NewInt(0), big.NewInt(0), 0)
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Position = NewUserPosition(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(1)), big.NewInt(0), big.NewInt(0), big.NewInt(0), 0)
	require.NoError(t, c.Validate())

	c = r
	c.Price = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Price = lim
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Price = big.NewInt(0)
	require.NoError(t, c.Validate())

	c = r
	c.Asset = &HubAssetState{AddedAssets: big.NewInt(1), AddedShares: big.NewInt(1)}
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Asset = &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(-1), AddedShares: big.NewInt(1)}
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Asset = &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(1), AddedShares: lim}
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Asset = &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(1), AddedShares: nil}
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Asset = &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(0), AddedShares: big.NewInt(0)}
	require.NoError(t, c.Validate())

	acc, err := CalculateUserAccountData([]AccountReserve{c})
	require.NoError(t, err)
	require.Equal(t, "1", acc.ActiveCollateralCount.String())
	c.Price = nil
	acc, err = CalculateUserAccountData([]AccountReserve{r, c})
	require.Nil(t, acc)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.ErrorContains(t, err, "reserve 1")
}

func TestLiquidationAmountsParamsValidateRejectsEachField(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	lim := new(big.Int).Lsh(big.NewInt(1), 256)
	p := LiquidationAmountsParams{
		Collateral:         &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(1e18), AddedShares: big.NewInt(1e18)},
		SuppliedShares:     big.NewInt(1e18),
		CollateralDecimals: 18,
		CollateralPrice:    big.NewInt(1e8),
		DrawnShares:        big.NewInt(500),
		PremiumDebtRay:     big.NewInt(0),
		DrawnIndex:         ray,
		TotalDebtValueRay:  new(big.Int).Mul(big.NewInt(5e17), new(big.Int).Exp(big.NewInt(10), big.NewInt(32), nil)),
		DebtDecimals:       6,
		DebtPrice:          big.NewInt(1e8),
		DebtToCover:        big.NewInt(500),
		HealthFactor:       big.NewInt(5e17),
		Config:             NewLiquidationConfig(big.NewInt(1e18), 9e17, 5000),
		Dynamic:            NewDynamicReserveConfig(8000, 10500, 0),
	}
	require.NoError(t, p.Validate())
	require.ErrorIs(t, (*LiquidationAmountsParams)(nil).Validate(), core.ErrInvalidRequest)

	c := p
	c.Collateral = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.Config = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.Dynamic = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.Collateral = &HubAssetState{DrawnIndex: ray, AddedAssets: nil, AddedShares: big.NewInt(1)}
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Collateral = &HubAssetState{DrawnIndex: ray, AddedAssets: big.NewInt(1), AddedShares: lim}
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Collateral = &HubAssetState{AddedAssets: big.NewInt(1), AddedShares: big.NewInt(1)}
	require.NoError(t, c.Validate())

	c = p
	c.SuppliedShares = big.NewInt(-1)
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.CollateralPrice = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.DrawnShares = lim
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.PremiumDebtRay = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.DrawnIndex = big.NewInt(-1)
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.TotalDebtValueRay = lim
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.DebtPrice = nil
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.DebtToCover = big.NewInt(-1)
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.HealthFactor = lim
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c = p
	c.Config = NewLiquidationConfig(nil, 9e17, 5000)
	require.ErrorIs(t, c.Validate(), core.ErrInvalidRequest)
	c.Config = NewLiquidationConfig(new(big.Int).Sub(lim, big.NewInt(1)), 9e17, 5000)
	require.NoError(t, c.Validate())

	c = p
	c.DebtToCover = nil
	out, err := CalculateLiquidationAmounts(&c)
	require.Nil(t, out)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	require.False(t, errors.Is(err, ErrMathReverts))
}

func TestUserPremiumDebtRayRejectsPositions(t *testing.T) {
	idx := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	_, err := UserPremiumDebtRay(nil, idx)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = UserPremiumDebtRay(NewUserPosition(big.NewInt(0), new(big.Int).Lsh(big.NewInt(1), 120), big.NewInt(0), big.NewInt(0), 0), idx)
	require.ErrorIs(t, err, core.ErrInvalidRequest)
	_, err = UserPremiumDebtRay(NewUserPosition(big.NewInt(0), big.NewInt(0), new(big.Int).Lsh(big.NewInt(1), 199), big.NewInt(0), 0), idx)
	require.ErrorIs(t, err, core.ErrInvalidRequest)

	pr, err := UserPremiumDebtRay(NewUserPosition(big.NewInt(0), big.NewInt(4), new(big.Int).Mul(big.NewInt(3), idx), big.NewInt(0), 0), new(big.Int).Mul(big.NewInt(2), idx))
	require.NoError(t, err)
	require.Equal(t, new(big.Int).Mul(big.NewInt(5), idx), pr)
	pr, err = UserPremiumDebtRay(NewUserPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), 0), idx)
	require.NoError(t, err)
	require.Zero(t, pr.Sign())
}

func TestCalculateLiquidationAmountsPremiumDrawnAndCollateralCaps(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	p := LiquidationAmountsParams{
		Collateral:         &HubAssetState{DrawnIndex: ray, AddedAssets: new(big.Int).Mul(big.NewInt(1e4), big.NewInt(1e18)), AddedShares: new(big.Int).Mul(big.NewInt(1e4), big.NewInt(1e18))},
		SuppliedShares:     new(big.Int).Mul(big.NewInt(1e4), big.NewInt(1e18)),
		CollateralDecimals: 18,
		CollateralPrice:    big.NewInt(1e8),
		DrawnShares:        big.NewInt(5000e6),
		PremiumDebtRay:     new(big.Int).Mul(big.NewInt(100e6), ray),
		DrawnIndex:         ray,
		TotalDebtValueRay:  new(big.Int).Mul(new(big.Int).Mul(big.NewInt(5100), new(big.Int).Exp(big.NewInt(10), big.NewInt(26), nil)), ray),
		DebtDecimals:       6,
		DebtPrice:          big.NewInt(1e8),
		DebtToCover:        big.NewInt(50e6),
		HealthFactor:       big.NewInt(5e17),
		Config:             NewLiquidationConfig(big.NewInt(1e18), 9e17, 5000),
		Dynamic:            NewDynamicReserveConfig(8000, 10500, 0),
	}

	out, err := CalculateLiquidationAmounts(&p)
	require.NoError(t, err)
	require.Zero(t, out.DrawnSharesToLiquidate.Sign())
	require.Equal(t, new(big.Int).Mul(big.NewInt(50e6), ray), out.PremiumDebtRayToLiquidate)
	require.Equal(t, "52500000000000000000", out.CollateralSharesToLiquidate.String())
	require.Equal(t, out.CollateralSharesToLiquidate, out.CollateralSharesToLiquidator)

	c := p
	c.DebtToCover = big.NewInt(1000e6)
	out, err = CalculateLiquidationAmounts(&c)
	require.NoError(t, err)
	require.Equal(t, "900000000", out.DrawnSharesToLiquidate.String())
	require.Equal(t, p.PremiumDebtRay, out.PremiumDebtRayToLiquidate)
	require.Equal(t, "1050000000000000000000", out.CollateralSharesToLiquidate.String())

	c.SuppliedShares = new(big.Int).Mul(big.NewInt(100), big.NewInt(1e18))
	out, err = CalculateLiquidationAmounts(&c)
	require.NoError(t, err)
	require.Equal(t, c.SuppliedShares, out.CollateralSharesToLiquidate)
	require.Equal(t, c.SuppliedShares, out.CollateralSharesToLiquidator)
	require.Zero(t, out.DrawnSharesToLiquidate.Sign())
	require.Equal(t, new(big.Int).Mul(big.NewInt(95238096), ray), out.PremiumDebtRayToLiquidate)

	c = p
	c.DebtToCover = big.NewInt(1000e6)
	c.DrawnIndex = big.NewInt(0)
	_, err = CalculateLiquidationAmounts(&c)
	require.ErrorIs(t, err, ErrMathReverts)

	c = p
	c.CollateralDecimals = 77
	_, err = CalculateLiquidationAmounts(&c)
	require.ErrorIs(t, err, ErrMathReverts)

	c = p
	c.Dynamic = NewDynamicReserveConfig(8000, 9000, 0)
	_, err = CalculateLiquidationAmounts(&c)
	require.ErrorIs(t, err, ErrMathReverts)

	c = p
	c.CollateralPrice = big.NewInt(0)
	_, err = CalculateLiquidationAmounts(&c)
	require.ErrorIs(t, err, ErrMathReverts)
}
