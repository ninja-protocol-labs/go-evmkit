package v3

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMathMatchesSolidityGoldens(t *testing.T) {
	raw, err := os.ReadFile("testdata/math_goldens.json")
	require.NoError(t, err)
	var g struct {
		Versions []struct {
			Source   string   `json:"source"`
			Revision uint64   `json:"revision"`
			Results  []string `json:"results"`
		} `json:"versions"`
		Cases []struct {
			Kind    string   `json:"kind"`
			Rate    *big.Int `json:"rate"`
			Elapsed uint64   `json:"elapsed"`
			Amount  *big.Int `json:"amount"`
			Index   *big.Int `json:"index"`
			Last    uint64   `json:"last"`
			At      uint64   `json:"at"`
			Cat     uint8    `json:"cat"`
			EMode   struct {
				LTV      uint16 `json:"ltv"`
				LT       uint16 `json:"lt"`
				Isolated bool   `json:"isolated"`
			} `json:"emode"`
			Reserves []struct {
				Decimals   uint     `json:"decimals"`
				LTV        int64    `json:"ltv"`
				LT         int64    `json:"lt"`
				Price      *big.Int `json:"price"`
				Collateral bool     `json:"collateral"`
				Borrowing  bool     `json:"borrowing"`
				ScaledA    *big.Int `json:"scaledA"`
				ScaledV    *big.Int `json:"scaledV"`
				Stable     *big.Int `json:"stable"`
				LI         *big.Int `json:"li"`
				VBI        *big.Int `json:"vbi"`
				InE        bool     `json:"inE"`
				LTVZero    bool     `json:"ltvZero"`
			} `json:"reserves"`
		} `json:"cases"`
	}
	require.NoError(t, json.Unmarshal(raw, &g))
	require.Len(t, g.Versions, 7)
	require.Len(t, g.Cases, 1363)

	for _, v := range g.Versions {
		require.Len(t, v.Results, len(g.Cases), v.Source)
		for i := range g.Cases {
			c := &g.Cases[i]
			want := v.Results[i]
			name := fmt.Sprintf("%s case %d %s", v.Source, i, c.Kind)
			var got *big.Int
			var acct *UserAccountData
			switch c.Kind {
			case "linear":
				got, err = LinearInterest(c.Rate, c.Elapsed)
			case "compounded":
				got, err = CompoundedInterest(v.Revision, c.Rate, c.Elapsed)
			case "aBal":
				got, err = ATokenBalance(v.Revision, c.Amount, c.Index)
			case "vBal":
				got, err = VariableDebtBalance(v.Revision, c.Amount, c.Index)
			case "mintA":
				got, err = ScaledSupply(v.Revision, c.Amount, c.Index)
			case "burnA":
				got, err = ScaledWithdraw(v.Revision, c.Amount, c.Index)
			case "mintV":
				got, err = ScaledBorrow(v.Revision, c.Amount, c.Index)
			case "burnV":
				got, err = ScaledRepay(v.Revision, c.Amount, c.Index)
			case "normIncome":
				got, err = NormalizedIncome(&ReserveDataLegacy{LiquidityIndex: c.Index, CurrentLiquidityRate: c.Rate, LastUpdateTimestamp: c.Last}, c.At)
			case "normDebt":
				got, err = NormalizedVariableDebt(v.Revision, &ReserveDataLegacy{VariableBorrowIndex: c.Index, CurrentVariableBorrowRate: c.Rate, LastUpdateTimestamp: c.Last}, c.At)
			case "account":
				positions := make([]AccountPosition, len(c.Reserves))
				for j := range c.Reserves {
					r := &c.Reserves[j]
					cfg := new(big.Int).Or(big.NewInt(r.LTV), new(big.Int).Lsh(big.NewInt(r.LT), 16))
					cfg.Or(cfg, new(big.Int).Lsh(big.NewInt(int64(r.Decimals)), 48)).SetBit(cfg, 56, 1)
					positions[j] = AccountPosition{
						Configuration:          NewReserveConfiguration(cfg),
						Price:                  r.Price,
						Collateral:             r.Collateral,
						Borrowing:              r.Borrowing,
						ScaledBalance:          r.ScaledA,
						NormalizedIncome:       r.LI,
						ScaledVariableDebt:     r.ScaledV,
						NormalizedVariableDebt: r.VBI,
						StableDebt:             r.Stable,
					}
					if c.Cat != 0 {
						positions[j].EMode = &AccountEMode{
							LTV:                  c.EMode.LTV,
							LiquidationThreshold: c.EMode.LT,
							Collateral:           r.InE,
							LTVZero:              r.LTVZero,
							Isolated:             c.EMode.Isolated,
						}
					}
				}
				acct, err = CalculateUserAccountData(v.Revision, positions)
			default:
				t.Fatalf("%s: unknown kind", name)
			}
			if want == "REVERT" {
				require.ErrorIs(t, err, ErrMathReverts, name)
				continue
			}
			require.NoError(t, err, name)
			if acct == nil {
				require.Equal(t, want, got.String(), name)
				continue
			}
			require.Equal(t, want, strings.Join([]string{
				acct.TotalCollateralBase.String(),
				acct.TotalDebtBase.String(),
				acct.AvailableBorrowsBase.String(),
				acct.CurrentLiquidationThreshold.String(),
				acct.LTV.String(),
				acct.HealthFactor.String(),
			}, " "), name)
		}
	}
}
