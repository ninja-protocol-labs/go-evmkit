package v3

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
)

func TestInterestRejectsOutOfRangeInputs(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	over := new(big.Int).Lsh(big.NewInt(1), 128)

	for _, rate := range []*big.Int{nil, big.NewInt(-1), over} {
		f, err := LinearInterest(rate, 1)
		require.Nil(t, f)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		f, err = CompoundedInterest(12, rate, 1)
		require.Nil(t, f)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
		f, err = APY(12, rate)
		require.Nil(t, f)
		require.ErrorIs(t, err, bind.ErrInvalidRequest)
	}
	f, err := LinearInterest(ray, 1<<40)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: linearInterest: invalid request: elapsed 1099511627776 exceeds uint40")
	f, err = CompoundedInterest(12, ray, 1<<40)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: compoundedInterest: invalid request: elapsed 1099511627776 exceeds uint40")
	f, err = LinearInterest(nil, 0)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: linearInterest: invalid request: rate <nil> is not a uint128")
}

func TestInterestKnownValues(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	fivePct := new(big.Int).Div(ray, big.NewInt(20))

	f, err := LinearInterest(fivePct, SecondsPerYear)
	require.NoError(t, err)
	require.Equal(t, "1050000000000000000000000000", f.String())
	f, err = LinearInterest(fivePct, 0)
	require.NoError(t, err)
	require.Zero(t, ray.Cmp(f))

	for _, rev := range []uint64{1, 7, 8, 12} {
		f, err = CompoundedInterest(rev, fivePct, 0)
		require.NoError(t, err)
		require.Zero(t, ray.Cmp(f), "revision %d", rev)
		f, err = CompoundedInterest(rev, new(big.Int), SecondsPerYear)
		require.NoError(t, err)
		require.Zero(t, ray.Cmp(f), "revision %d", rev)
	}
	taylor, err := CompoundedInterest(8, fivePct, SecondsPerYear)
	require.NoError(t, err)
	require.Equal(t, "1051270833333333333333333333", taylor.String())
	binomial, err := CompoundedInterest(7, fivePct, SecondsPerYear)
	require.NoError(t, err)
	require.Equal(t, "1051265681539063650421944000", binomial.String())
	apy, err := APY(12, fivePct)
	require.NoError(t, err)
	require.Equal(t, "51270833333333333333333333", apy.String())
}

func TestNormalizedIndexes(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	d := &ReserveDataLegacy{
		LiquidityIndex:            new(big.Int).Mul(ray, big.NewInt(2)),
		CurrentLiquidityRate:      new(big.Int).Div(ray, big.NewInt(10)),
		VariableBorrowIndex:       new(big.Int).Mul(ray, big.NewInt(3)),
		CurrentVariableBorrowRate: new(big.Int).Div(ray, big.NewInt(5)),
		LastUpdateTimestamp:       1_700_000_000,
	}

	income, err := NormalizedIncome(d, d.LastUpdateTimestamp)
	require.NoError(t, err)
	require.Zero(t, d.LiquidityIndex.Cmp(income))
	require.NotSame(t, d.LiquidityIndex, income)
	debt, err := NormalizedVariableDebt(12, d, d.LastUpdateTimestamp)
	require.NoError(t, err)
	require.Zero(t, d.VariableBorrowIndex.Cmp(debt))
	require.NotSame(t, d.VariableBorrowIndex, debt)

	income, err = NormalizedIncome(d, d.LastUpdateTimestamp+SecondsPerYear)
	require.NoError(t, err)
	require.Equal(t, "2200000000000000000000000000", income.String())

	income, err = NormalizedIncome(d, d.LastUpdateTimestamp-1)
	require.Nil(t, income)
	require.ErrorIs(t, err, ErrMathReverts)
	debt, err = NormalizedVariableDebt(12, d, d.LastUpdateTimestamp-1)
	require.Nil(t, debt)
	require.ErrorIs(t, err, ErrMathReverts)

	income, err = NormalizedIncome(nil, 0)
	require.Nil(t, income)
	require.EqualError(t, err, "aavev3: normalizedIncome: invalid request: reserve is nil")
	debt, err = NormalizedVariableDebt(12, nil, 0)
	require.Nil(t, debt)
	require.EqualError(t, err, "aavev3: normalizedVariableDebt: invalid request: reserve is nil")
	income, err = NormalizedIncome(&ReserveDataLegacy{}, 0)
	require.Nil(t, income)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	debt, err = NormalizedVariableDebt(12, &ReserveDataLegacy{VariableBorrowIndex: new(big.Int).Lsh(big.NewInt(1), 128)}, 0)
	require.Nil(t, debt)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	for _, at := range []uint64{d.LastUpdateTimestamp, d.LastUpdateTimestamp + 1, d.LastUpdateTimestamp - 1} {
		debt, err = NormalizedVariableDebt(0, d, at)
		require.Nil(t, debt)
		require.EqualError(t, err, "aavev3: normalizedVariableDebt: invalid request: revision 0 is not a Pool revision")
	}
	for _, rev := range []uint64{1, 9, 12} {
		debt, err = NormalizedVariableDebt(rev, d, d.LastUpdateTimestamp)
		require.NoError(t, err)
		require.Zero(t, d.VariableBorrowIndex.Cmp(debt))
		debt, err = NormalizedVariableDebt(rev, d, d.LastUpdateTimestamp+1)
		require.NoError(t, err)
		require.Positive(t, debt.Cmp(d.VariableBorrowIndex))
		debt, err = NormalizedVariableDebt(rev, d, d.LastUpdateTimestamp-1)
		require.Nil(t, debt)
		require.ErrorIs(t, err, ErrMathReverts)
	}
}

func TestScaledConversionsRoundByRevision(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	index := new(big.Int).Add(ray, new(big.Int).Div(ray, big.NewInt(2)))
	amount := big.NewInt(1000)

	for _, tc := range []struct {
		name string
		f    func(uint64, *big.Int, *big.Int) (*big.Int, error)
		in   *big.Int
		old  string
		new  string
	}{
		{"aTokenBalance", ATokenBalance, big.NewInt(667), "1001", "1000"},
		{"variableDebtBalance", VariableDebtBalance, big.NewInt(667), "1001", "1001"},
		{"scaledSupply", ScaledSupply, amount, "667", "666"},
		{"scaledWithdraw", ScaledWithdraw, amount, "667", "667"},
		{"scaledBorrow", ScaledBorrow, amount, "667", "667"},
		{"scaledRepay", ScaledRepay, amount, "667", "666"},
	} {
		got, err := tc.f(8, tc.in, index)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.old, got.String(), tc.name)
		got, err = tc.f(9, tc.in, index)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.new, got.String(), tc.name)

		got, err = tc.f(12, nil, index)
		require.Nil(t, got, tc.name)
		require.EqualError(t, err, "aavev3: "+tc.name+": invalid request: amount <nil> is not a uint256")
		got, err = tc.f(12, big.NewInt(-1), index)
		require.Nil(t, got, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		got, err = tc.f(12, amount, nil)
		require.Nil(t, got, tc.name)
		require.EqualError(t, err, "aavev3: "+tc.name+": invalid request: index <nil> is not a uint256")
	}
	for _, f := range []func(uint64, *big.Int, *big.Int) (*big.Int, error){ScaledSupply, ScaledWithdraw, ScaledBorrow, ScaledRepay} {
		for _, rev := range []uint64{8, 9} {
			got, err := f(rev, amount, new(big.Int))
			require.Nil(t, got)
			require.ErrorIs(t, err, ErrMathReverts)
		}
	}
	huge := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	got, err := ATokenBalance(12, huge, index)
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrMathReverts)
}

func TestCalculateUserAccountData(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	weth := NewReserveConfiguration(new(big.Int).SetUint64(8000 | 8250<<16 | 18<<48 | 1<<56))
	usdc := NewReserveConfiguration(new(big.Int).SetUint64(7500 | 7800<<16 | 6<<48 | 1<<56))
	ether := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)

	for _, positions := range [][]AccountPosition{nil, {{Configuration: weth, Price: big.NewInt(1)}}} {
		got, err := CalculateUserAccountData(12, positions)
		require.NoError(t, err)
		require.Equal(t, NewUserAccountData(new(big.Int), new(big.Int), new(big.Int), new(big.Int), new(big.Int), top), got)
	}

	positions := []AccountPosition{
		{Configuration: weth, Price: big.NewInt(2000_00000000), Collateral: true, ScaledBalance: ether, NormalizedIncome: ray},
		{Configuration: usdc, Price: big.NewInt(1_00000000), Borrowing: true, ScaledVariableDebt: big.NewInt(1000_000000), NormalizedVariableDebt: ray},
	}
	for _, rev := range []uint64{1, 8, 9, 12} {
		got, err := CalculateUserAccountData(rev, positions)
		require.NoError(t, err)
		require.Equal(t, "200000000000", got.TotalCollateralBase.String(), "revision %d", rev)
		require.Equal(t, "100000000000", got.TotalDebtBase.String(), "revision %d", rev)
		require.Equal(t, "60000000000", got.AvailableBorrowsBase.String(), "revision %d", rev)
		require.Equal(t, "8250", got.CurrentLiquidationThreshold.String(), "revision %d", rev)
		require.Equal(t, "8000", got.LTV.String(), "revision %d", rev)
		require.Equal(t, "1650000000000000000", got.HealthFactor.String(), "revision %d", rev)
	}

	(&positions[0]).EMode = &AccountEMode{LTV: 9300, LiquidationThreshold: 9500, Collateral: true}
	got, err := CalculateUserAccountData(12, positions)
	require.NoError(t, err)
	require.Equal(t, "9300", got.LTV.String())
	require.Equal(t, "1900000000000000000", got.HealthFactor.String())
	(&positions[0]).EMode = &AccountEMode{LTV: 9300, LiquidationThreshold: 9500, Collateral: true, LTVZero: true}
	got, err = CalculateUserAccountData(12, positions)
	require.NoError(t, err)
	require.Zero(t, got.LTV.Sign())
	require.Zero(t, got.AvailableBorrowsBase.Sign())
	got, err = CalculateUserAccountData(9, positions)
	require.NoError(t, err)
	require.Equal(t, "9300", got.LTV.String(), "ltvzero only exists from revision 10")
	(&positions[0]).EMode = &AccountEMode{LTV: 9300, LiquidationThreshold: 9500, Isolated: true}
	got, err = CalculateUserAccountData(11, positions)
	require.NoError(t, err)
	require.Zero(t, got.LTV.Sign())
	require.Equal(t, "8250", got.CurrentLiquidationThreshold.String())
	got, err = CalculateUserAccountData(10, positions)
	require.NoError(t, err)
	require.Equal(t, "8000", got.LTV.String(), "isolated eMode only exists from revision 11")
	(&positions[0]).EMode = nil

	(&positions[1]).StableDebt = big.NewInt(500_000000)
	got, err = CalculateUserAccountData(4, positions)
	require.NoError(t, err)
	require.Equal(t, "150000000000", got.TotalDebtBase.String())
	got, err = CalculateUserAccountData(5, positions)
	require.NoError(t, err)
	require.Equal(t, "100000000000", got.TotalDebtBase.String())
	(&positions[1]).StableDebt = big.NewInt(-1)
	got, err = CalculateUserAccountData(4, positions)
	require.Nil(t, got)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	(&positions[1]).StableDebt = nil

	(&positions[1]).Price = nil
	got, err = CalculateUserAccountData(12, positions)
	require.Nil(t, got)
	require.EqualError(t, err, "aavev3: calculateUserAccountData: position 1: invalid request: price <nil> is not a uint256")
	(&positions[1]).Price = top
	got, err = CalculateUserAccountData(12, positions)
	require.Nil(t, got)
	require.ErrorIs(t, err, ErrMathReverts)
	(&positions[1]).Price = big.NewInt(1_00000000)
	(&positions[1]).ScaledVariableDebt = nil
	got, err = CalculateUserAccountData(12, positions)
	require.Nil(t, got)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	(&positions[1]).ScaledVariableDebt = big.NewInt(1000_000000)

	for _, tc := range []struct {
		name string
		cfg  *ReserveConfiguration
		want string
	}{
		{"nil configuration", nil, "aavev3: calculateUserAccountData: position 1: invalid request: configuration is nil"},
		{"nil word", &ReserveConfiguration{}, "aavev3: calculateUserAccountData: position 1: invalid request: configuration is nil"},
		{"negative word", &ReserveConfiguration{Data: big.NewInt(-1)}, "aavev3: calculateUserAccountData: position 1: invalid request: aavev3: reserveConfiguration: data -1: abi: integer out of range"},
		{"word above uint256", &ReserveConfiguration{Data: new(big.Int).Lsh(big.NewInt(1), 256)}, "aavev3: calculateUserAccountData: position 1: invalid request: aavev3: reserveConfiguration: data 115792089237316195423570985008687907853269984665640564039457584007913129639936: abi: integer out of range"},
	} {
		(&positions[1]).Configuration = tc.cfg
		got, err = CalculateUserAccountData(12, positions)
		require.Nil(t, got, tc.name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.EqualError(t, err, tc.want, tc.name)
	}
	(&positions[1]).Configuration = usdc

	missing, err := ParseReserveConfiguration(nil)
	require.Nil(t, missing)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	zeroWord, err := ParseReserveConfiguration(new(big.Int))
	require.NoError(t, err)
	(&positions[1]).Configuration = zeroWord
	got, err = CalculateUserAccountData(12, positions)
	require.NoError(t, err)
	require.Equal(t, "1650000000000", got.HealthFactor.String(), "an explicit zero word is a 0-decimals asset, a million times the 6-decimals debt")
	(&positions[1]).Configuration = usdc

	(&positions[1]).NormalizedVariableDebt = big.NewInt(0)
	got, err = CalculateUserAccountData(12, positions)
	require.Nil(t, got)
	require.EqualError(t, err, "aavev3: calculateUserAccountData: position 1: invalid request: normalized variable debt is zero for scaled debt 1000000000")
	(&positions[1]).ScaledVariableDebt = big.NewInt(0)
	got, err = CalculateUserAccountData(12, positions)
	require.NoError(t, err)
	require.Zero(t, got.TotalDebtBase.Sign())
	(&positions[1]).ScaledVariableDebt = big.NewInt(1000_000000)
	(&positions[1]).NormalizedVariableDebt = ray

	(&positions[0]).NormalizedIncome = big.NewInt(0)
	got, err = CalculateUserAccountData(12, positions)
	require.Nil(t, got)
	require.EqualError(t, err, "aavev3: calculateUserAccountData: position 0: invalid request: normalized income is zero for scaled balance 1000000000000000000")
	(&positions[0]).NormalizedIncome = ray

	got, err = CalculateUserAccountData(0, positions)
	require.Nil(t, got)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "aavev3: calculateUserAccountData: invalid request: revision 0 is not a Pool revision")

	got, err = CalculateUserAccountData(12, append(positions, AccountPosition{Price: big.NewInt(1)}))
	require.NoError(t, err)
	require.Equal(t, "1650000000000000000", got.HealthFactor.String(), "an inactive row needs no configuration")
	got, err = CalculateUserAccountData(13, positions)
	require.NoError(t, err)
	require.Equal(t, "1650000000000000000", got.HealthFactor.String())
}

func TestMathRejectsRevisionZero(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)

	f, err := CompoundedInterest(0, ray, 0)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: compoundedInterest: invalid request: revision 0 is not a Pool revision")
	f, err = APY(0, ray)
	require.Nil(t, f)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	f, err = NormalizedVariableDebt(0, &ReserveDataLegacy{VariableBorrowIndex: ray, CurrentVariableBorrowRate: ray, LastUpdateTimestamp: 1}, 2)
	require.Nil(t, f)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	f, err = ATokenBalance(0, ray, ray)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: aTokenBalance: invalid request: revision 0 is not a Pool revision")
	f, err = VariableDebtBalance(0, ray, ray)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: variableDebtBalance: invalid request: revision 0 is not a Pool revision")
	f, err = ScaledSupply(0, ray, ray)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: scaledSupply: invalid request: revision 0 is not a Pool revision")
	f, err = ScaledWithdraw(0, ray, ray)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: scaledWithdraw: invalid request: revision 0 is not a Pool revision")
	f, err = ScaledBorrow(0, ray, ray)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: scaledBorrow: invalid request: revision 0 is not a Pool revision")
	f, err = ScaledRepay(0, ray, ray)
	require.Nil(t, f)
	require.EqualError(t, err, "aavev3: scaledRepay: invalid request: revision 0 is not a Pool revision")
}

func TestCalculateUserAccountDataWithReserveIDGap(t *testing.T) {
	ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
	weth := NewReserveConfiguration(new(big.Int).SetUint64(8000 | 8250<<16 | 18<<48 | 1<<56))
	usdc := NewReserveConfiguration(new(big.Int).SetUint64(7500 | 7800<<16 | 6<<48 | 1<<56))
	ether := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	ids := []uint16{0, 2}
	cfgs := []*ReserveConfiguration{weth, usdc}
	prices := []*big.Int{big.NewInt(2000_00000000), big.NewInt(1_00000000)}
	user := NewUserConfiguration(big.NewInt(0b110010))

	var byIndex, byID []AccountPosition
	for i := range ids {
		borrowing, err := user.IsBorrowing(uint16(i))
		require.NoError(t, err)
		collateral, err := user.IsUsingAsCollateral(uint16(i))
		require.NoError(t, err)
		byIndex = append(byIndex, AccountPosition{Configuration: cfgs[i], Price: prices[i], Collateral: collateral, Borrowing: borrowing, ScaledBalance: ether, NormalizedIncome: ray, ScaledVariableDebt: big.NewInt(1000_000000), NormalizedVariableDebt: ray})
		borrowing, err = user.IsBorrowing(ids[i])
		require.NoError(t, err)
		collateral, err = user.IsUsingAsCollateral(ids[i])
		require.NoError(t, err)
		byID = append(byID, AccountPosition{Configuration: cfgs[i], Price: prices[i], Collateral: collateral, Borrowing: borrowing, ScaledBalance: ether, NormalizedIncome: ray, ScaledVariableDebt: big.NewInt(1000_000000), NormalizedVariableDebt: ray})
	}
	(&byID[1]).ScaledBalance = new(big.Int)
	(&byIndex[1]).ScaledBalance = new(big.Int)

	require.Equal(t, []uint16{0, 2}, user.CollateralReserveIDs())
	require.Equal(t, []uint16{2}, user.BorrowedReserveIDs())
	require.False(t, (&byIndex[1]).Borrowing)

	got, err := CalculateUserAccountData(12, byID)
	require.NoError(t, err)
	require.Equal(t, "200000000000", got.TotalCollateralBase.String())
	require.Equal(t, "100000000000", got.TotalDebtBase.String())
	require.Equal(t, "1650000000000000000", got.HealthFactor.String())

	got, err = CalculateUserAccountData(12, byIndex)
	require.NoError(t, err)
	require.Equal(t, "200000000000", got.TotalCollateralBase.String())
	require.Zero(t, got.TotalDebtBase.Sign())
}
