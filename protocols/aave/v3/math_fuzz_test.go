package v3

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzScaledRoundingBrackets$' -fuzztime=10s ./protocols/aave/v3
func FuzzScaledRoundingBrackets(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, []byte{0x04, 0xd8, 0xc0, 0x15, 0x31, 0xd4, 0x14, 0x52, 0x5c, 0xfa, 0x00, 0x00})
	f.Add([]byte{0x01}, []byte{0x01})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, []byte{0x07})

	f.Fuzz(func(t *testing.T, a, i []byte) {
		if len(a) > 32 || len(i) > 32 {
			return
		}
		amount := new(big.Int).SetBytes(a)
		index := new(big.Int).SetBytes(i)
		for _, pair := range [][2]func(uint64, *big.Int, *big.Int) (*big.Int, error){
			{ATokenBalance, VariableDebtBalance},
			{ScaledSupply, ScaledWithdraw},
			{ScaledRepay, ScaledBorrow},
		} {
			half, errHalf := pair[0](8, amount, index)
			floor, errFloor := pair[0](9, amount, index)
			ceil, errCeil := pair[1](9, amount, index)
			if errHalf != nil || errFloor != nil || errCeil != nil {
				for _, err := range []error{errHalf, errFloor, errCeil} {
					require.True(t, err == nil || errors.Is(err, ErrMathReverts), "%v", err)
				}
				continue
			}
			require.LessOrEqual(t, floor.Cmp(half), 0, "floor %s above half-up %s", floor, half)
			require.LessOrEqual(t, half.Cmp(ceil), 0, "half-up %s above ceil %s", half, ceil)
			require.LessOrEqual(t, new(big.Int).Sub(ceil, floor).Cmp(big.NewInt(1)), 0, "floor %s and ceil %s differ by more than 1", floor, ceil)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzCompoundedInterestIsMonotonic$' -fuzztime=10s ./protocols/aave/v3
func FuzzCompoundedInterestIsMonotonic(f *testing.F) {
	f.Add([]byte{0x29, 0x5b, 0xe9, 0x6e, 0x64, 0x06, 0x69, 0x72, 0x00, 0x00, 0x00}, uint64(3600), uint64(86400))
	f.Add([]byte{0x00}, uint64(0), uint64(1))
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, uint64(1), uint64(31536000))

	f.Fuzz(func(t *testing.T, r []byte, e1, e2 uint64) {
		if len(r) > 16 {
			return
		}
		rate := new(big.Int).SetBytes(r)
		e1 &= 1<<40 - 1
		e2 &= 1<<40 - 1
		if e1 > e2 {
			e1, e2 = e2, e1
		}
		for _, rev := range []uint64{7, 8} {
			lo, errLo := CompoundedInterest(rev, rate, e1)
			hi, errHi := CompoundedInterest(rev, rate, e2)
			lin, errLin := LinearInterest(rate, e2)
			if errLo != nil || errHi != nil || errLin != nil {
				for _, err := range []error{errLo, errHi, errLin} {
					require.True(t, err == nil || errors.Is(err, ErrMathReverts), "%v", err)
				}
				continue
			}
			require.LessOrEqual(t, lo.Cmp(hi), 0, "revision %d: %ds gives %s, %ds gives %s", rev, e1, lo, e2, hi)
			require.GreaterOrEqual(t, hi.Cmp(lin), 0, "revision %d: compounded %s below linear %s", rev, hi, lin)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzCalculateUserAccountDataInvariants$' -fuzztime=10s ./protocols/aave/v3
func FuzzCalculateUserAccountDataInvariants(f *testing.F) {
	f.Add(uint64(12), uint64(8000|8250<<16|18<<48), uint64(2000_00000000), uint64(1e18), uint64(7500|7800<<16|6<<48), uint64(1_00000000), uint64(1e9), uint8(3))
	f.Add(uint64(1), uint64(0), uint64(0), uint64(0), uint64(0), uint64(0), uint64(0), uint8(0))
	f.Add(uint64(9), uint64(9000|9500<<16|8<<48), uint64(1), uint64(1)<<63, uint64(1|2<<16|24<<48), uint64(1<<40), uint64(1<<62), uint8(0xff))
	f.Add(uint64(141), uint64(0), uint64(0), uint64(155), uint64(141), uint64(103), uint64(99), uint8('q'))

	f.Fuzz(func(t *testing.T, rev, cfgA, priceA, balA, cfgB, priceB, debtB uint64, flags uint8) {
		ray := new(big.Int).Exp(big.NewInt(10), big.NewInt(27), nil)
		positions := []AccountPosition{
			{Asset: types.NewAddressFromBig(big.NewInt(1)), Configuration: NewReserveConfiguration(new(big.Int).SetUint64(cfgA & (1<<56 - 1))), Price: new(big.Int).SetUint64(priceA), Collateral: flags&1 == 1, Borrowing: flags&2 == 2, ScaledBalance: new(big.Int).SetUint64(balA), NormalizedIncome: ray, ScaledVariableDebt: new(big.Int).SetUint64(balA / 3), NormalizedVariableDebt: ray},
			{Asset: types.NewAddressFromBig(big.NewInt(2)), Configuration: NewReserveConfiguration(new(big.Int).SetUint64(cfgB & (1<<56 - 1))), Price: new(big.Int).SetUint64(priceB), Collateral: flags&4 == 4, Borrowing: flags&8 == 8, ScaledBalance: new(big.Int).SetUint64(debtB / 2), NormalizedIncome: ray, ScaledVariableDebt: new(big.Int).SetUint64(debtB), NormalizedVariableDebt: ray},
		}
		if flags&16 == 16 {
			(&positions[0]).EMode = &AccountEMode{LTV: uint16(cfgB), LiquidationThreshold: uint16(cfgB >> 16), Collateral: flags&32 == 32, LTVZero: flags&64 == 64, Isolated: flags&128 == 128}
		}
		got, err := CalculateUserAccountData(rev%12+1, positions)
		if err != nil && strings.Contains(err.Error(), "is priced at zero") {
			require.ErrorIs(t, err, core.ErrInvalidRequest)
			require.True(t, priceA == 0 || priceB == 0)
			return
		}
		if err != nil {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
		if got.TotalDebtBase.Sign() == 0 {
			require.Zero(t, got.HealthFactor.Cmp(top))
		}
		require.LessOrEqual(t, got.LTV.Cmp(big.NewInt(65535)), 0)
		require.LessOrEqual(t, got.CurrentLiquidationThreshold.Cmp(big.NewInt(65535)), 0)
		if got.TotalCollateralBase.Sign() == 0 {
			require.Zero(t, got.LTV.Sign())
			require.Zero(t, got.CurrentLiquidationThreshold.Sign())
			require.Zero(t, got.AvailableBorrowsBase.Sign())
		}
		require.GreaterOrEqual(t, got.AvailableBorrowsBase.Sign(), 0)
	})
}
