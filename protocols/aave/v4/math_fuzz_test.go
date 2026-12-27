package v4

import (
	"errors"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

// go test -run '^$' -fuzz '^FuzzSharesMathRounds$' -fuzztime=10s ./protocols/aave/v4
func FuzzSharesMathRounds(f *testing.F) {
	f.Add([]byte{0x0a}, []byte{0x2d, 0xc6, 0xc0}, []byte{0x0f, 0x42, 0x40})
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 32), []byte{0xff}, []byte{0x01})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, []byte{0x01}, []byte{})
	f.Add(make([]byte, 33), []byte{0x01}, []byte{0x01})

	f.Fuzz(func(t *testing.T, xb, tab, tsb []byte) {
		x, ta, ts := new(big.Int).SetBytes(xb), new(big.Int).SetBytes(tab), new(big.Int).SetBytes(tsb)
		down, derr := ToSharesDown(x, ta, ts)
		up, uerr := ToSharesUp(x, ta, ts)
		if derr != nil {
			require.True(t, errors.Is(derr, ErrMathReverts) || errors.Is(derr, core.ErrInvalidRequest))
			require.Error(t, uerr)
			return
		}
		if uerr == nil {
			require.LessOrEqual(t, down.Cmp(up), 0)
			require.LessOrEqual(t, up.Cmp(new(big.Int).Add(down, big.NewInt(1))), 0)
		}
		back, err := ToAssetsDown(down, ta, ts)
		if err == nil {
			require.LessOrEqual(t, back.Cmp(x), 0)
		}

		ad, aerr := ToAssetsDown(x, ta, ts)
		au, auerr := ToAssetsUp(x, ta, ts)
		if aerr == nil && auerr == nil {
			require.LessOrEqual(t, ad.Cmp(au), 0)
			require.LessOrEqual(t, au.Cmp(new(big.Int).Add(ad, big.NewInt(1))), 0)
		}

		s := &HubAssetState{DrawnIndex: ts, AddedAssets: ta, AddedShares: ts}
		v, err := s.PreviewDrawByAssets(x)
		if err == nil && ts.Sign() > 0 {
			r, rerr := s.PreviewRestoreByAssets(x)
			require.NoError(t, rerr)
			require.LessOrEqual(t, r.Cmp(v), 0)
		}
		v, err = s.PreviewAddByAssets(x)
		if err == nil {
			r, rerr := s.PreviewRemoveByAssets(x)
			require.NoError(t, rerr)
			require.LessOrEqual(t, v.Cmp(r), 0)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzDrawnIndexMonotone$' -fuzztime=10s ./protocols/aave/v4
func FuzzDrawnIndexMonotone(f *testing.F) {
	f.Add([]byte{0x01}, []byte{0x03, 0x3b, 0x2e, 0x3c, 0x9f, 0xd0, 0x80, 0x3c, 0xe8, 0x00, 0x00, 0x00}, uint64(100), uint64(0), uint64(50), uint16(1000), []byte{0x05})
	f.Add([]byte{}, []byte{}, uint64(0), uint64(0), uint64(0), uint16(0), []byte{})
	f.Add([]byte{0xff, 0xff}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, uint64(1)<<39, uint64(1), uint64(1)<<20, uint16(10000), []byte{0x01, 0x00})

	f.Fuzz(func(t *testing.T, sharesb, rateb []byte, last, dt1, dt2 uint64, fee uint16, premb []byte) {
		ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
		a := &HubAsset{
			Liquidity:           big.NewInt(1000),
			RealizedFees:        big.NewInt(0),
			AddedShares:         big.NewInt(1000),
			Swept:               big.NewInt(0),
			PremiumOffsetRay:    big.NewInt(0),
			DrawnShares:         new(big.Int).SetBytes(sharesb),
			PremiumShares:       new(big.Int).SetBytes(premb),
			LiquidityFee:        fee,
			DrawnIndex:          ray,
			DrawnRate:           new(big.Int).SetBytes(rateb),
			LastUpdateTimestamp: new(big.Int).SetUint64(last),
			DeficitRay:          big.NewInt(0),
		}
		t1 := last + dt1%(1<<40)
		t2 := t1 + dt2%(1<<40)
		i1, err1 := DrawnIndex(a, t1)
		i2, err2 := DrawnIndex(a, t2)
		if err1 != nil || err2 != nil {
			require.True(t, errors.Is(err1, ErrMathReverts) || errors.Is(err1, core.ErrInvalidRequest) || errors.Is(err2, ErrMathReverts) || errors.Is(err2, core.ErrInvalidRequest))
			return
		}
		require.LessOrEqual(t, ray.Cmp(i1), 0)
		require.LessOrEqual(t, i1.Cmp(i2), 0)

		fees, err := UnrealizedFees(a, i2)
		if err == nil {
			require.GreaterOrEqual(t, fees.Sign(), 0)
		}
		s, err := NewHubAssetState(a, t2)
		if err == nil {
			require.Equal(t, i2, s.DrawnIndex)
			require.GreaterOrEqual(t, s.AddedAssets.Sign(), 0)
		}
		if last > 0 && (a.DrawnShares.Sign() > 0 || a.PremiumShares.Sign() > 0) {
			_, err = DrawnIndex(a, last-1)
			require.ErrorIs(t, err, ErrMathReverts)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzAccountAndLiquidationNeverPanic$' -fuzztime=10s ./protocols/aave/v4
func FuzzAccountAndLiquidationNeverPanic(f *testing.F) {
	f.Add([]byte{0x05, 0xf5, 0xe1, 0x00}, []byte{0x02, 0xfa, 0xf0, 0x80}, []byte{0x05, 0xf5, 0xe1, 0x00}, uint8(6), uint16(8000), uint32(10500), uint16(1000), []byte{0x06, 0xf0, 0x5b, 0x59, 0xd3, 0xb2, 0x00, 0x00}, []byte{0x01, 0xf4})
	f.Add([]byte{}, []byte{}, []byte{}, uint8(0), uint16(0), uint32(0), uint16(0), []byte{}, []byte{})
	f.Add([]byte{0xff}, []byte{0xff}, []byte{0xff}, uint8(77), uint16(65535), uint32(1<<32-1), uint16(65535), []byte{0xff}, []byte{0xff})

	f.Fuzz(func(t *testing.T, suppliedb, drawnb, priceb []byte, dec uint8, cf uint16, maxBonus uint32, fee uint16, hfb, coverb []byte) {
		ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
		supplied, drawn, price := new(big.Int).SetBytes(suppliedb), new(big.Int).SetBytes(drawnb), new(big.Int).SetBytes(priceb)
		asset := &HubAssetState{DrawnIndex: ray, AddedAssets: new(big.Int).Set(supplied), AddedShares: new(big.Int).Set(supplied)}
		acc, err := CalculateUserAccountData([]AccountReserve{{
			ReserveID: big.NewInt(0),
			Status:    NewUserReserveStatus(true, true),
			Reserve:   NewReserve(nil, nil, 0, dec, big.NewInt(int64(fee)), 0, 0),
			Position:  NewUserPosition(drawn, big.NewInt(0), big.NewInt(0), supplied, 0),
			Config:    NewDynamicReserveConfig(cf, maxBonus, fee),
			Price:     price,
			Asset:     asset,
		}})
		if err != nil {
			require.True(t, errors.Is(err, ErrMathReverts) || errors.Is(err, core.ErrInvalidRequest) || errors.Is(err, ErrInvalidPrice))
			if price.Sign() == 0 && supplied.BitLen() <= 120 && drawn.BitLen() <= 120 {
				require.ErrorIs(t, err, ErrInvalidPrice)
			}
			return
		}
		require.Positive(t, price.Sign())
		if acc.TotalCollateralValue.Sign() > 0 {
			require.Zero(t, acc.AvgCollateralFactor.Cmp(new(big.Int).Mul(big.NewInt(int64(cf)), big.NewInt(1e14))))
		}

		hf := new(big.Int).SetBytes(hfb)
		cfg := NewLiquidationConfig(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil), 9e17, 5000)
		bonus, err := LiquidationBonus(cfg, maxBonus, hf)
		if err == nil && hf.Cmp(big.NewInt(9e17)) > 0 {
			require.LessOrEqual(t, bonus.Cmp(new(big.Int).SetUint64(uint64(maxBonus))), 0)
		}
		out, err := CalculateLiquidationAmounts(&LiquidationAmountsParams{
			Collateral:         asset,
			SuppliedShares:     supplied,
			CollateralDecimals: dec,
			CollateralPrice:    price,
			DrawnShares:        drawn,
			PremiumDebtRay:     big.NewInt(0),
			DrawnIndex:         ray,
			TotalDebtValueRay:  acc.TotalDebtValueRay,
			DebtDecimals:       dec,
			DebtPrice:          price,
			DebtToCover:        new(big.Int).SetBytes(coverb),
			HealthFactor:       hf,
			Config:             cfg,
			Dynamic:            NewDynamicReserveConfig(cf, maxBonus, fee),
		})
		if err != nil {
			require.True(t, errors.Is(err, ErrMathReverts) || errors.Is(err, ErrMustNotLeaveDust) || errors.Is(err, core.ErrInvalidRequest))
			return
		}
		require.LessOrEqual(t, out.CollateralSharesToLiquidate.Cmp(supplied), 0)
		require.LessOrEqual(t, out.CollateralSharesToLiquidator.Cmp(out.CollateralSharesToLiquidate), 0)
		require.LessOrEqual(t, out.DrawnSharesToLiquidate.Cmp(drawn), 0)
	})
}
