package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestMidnightUpdateView(t *testing.T) {
	maxUint := ops.MaxUint(128)
	tenth := new(big.Int).Div(maxUint, big.NewInt(10))
	p := NewMidnightPosition(big.NewInt(1_000_000), big.NewInt(10_000), big.NewInt(0), big.NewInt(1000), big.NewInt(0), big.NewInt(0))

	u, err := p.UpdateView(tenth, big.NewInt(2000), 1500)
	require.NoError(t, err)
	require.Equal(t, "895500 4500 4500", u.Credit.String()+" "+u.PendingFee.String()+" "+u.AccruedFee.String())

	u, err = p.UpdateView(tenth, big.NewInt(2000), 9999)
	require.NoError(t, err)
	require.Equal(t, "891000 0 9000", u.Credit.String()+" "+u.PendingFee.String()+" "+u.AccruedFee.String())
	face, err := u.FaceValue()
	require.NoError(t, err)
	require.Equal(t, "891000", face.String())

	u, err = p.UpdateView(big.NewInt(0), big.NewInt(2000), 1000)
	require.NoError(t, err)
	require.Equal(t, "1000000 10000 0", u.Credit.String()+" "+u.PendingFee.String()+" "+u.AccruedFee.String())

	wiped := NewMidnightPosition(big.NewInt(500), big.NewInt(5), maxUint, big.NewInt(1000), big.NewInt(0), big.NewInt(0))
	u, err = wiped.UpdateView(maxUint, big.NewInt(2000), 1500)
	require.NoError(t, err)
	require.Equal(t, "0 0 0", u.Credit.String()+" "+u.PendingFee.String()+" "+u.AccruedFee.String())

	matured := NewMidnightPosition(big.NewInt(700), big.NewInt(0), big.NewInt(0), big.NewInt(3000), big.NewInt(0), big.NewInt(0))
	u, err = matured.UpdateView(big.NewInt(0), big.NewInt(2000), 5000)
	require.NoError(t, err)
	require.Equal(t, "700 0 0", u.Credit.String()+" "+u.PendingFee.String()+" "+u.AccruedFee.String())

	_, err = p.UpdateView(tenth, big.NewInt(2000), 500)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = NewMidnightPosition(big.NewInt(1_000_000), big.NewInt(0), tenth, big.NewInt(0), big.NewInt(0), big.NewInt(0)).UpdateView(big.NewInt(0), big.NewInt(2000), 1500)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = NewMidnightPosition(nil, big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0)).UpdateView(big.NewInt(0), big.NewInt(2000), 1500)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = p.UpdateView(new(big.Int).Lsh(big.NewInt(1), 128), big.NewInt(2000), 1500)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	var nilPosition *MidnightPosition
	_, err = nilPosition.UpdateView(big.NewInt(0), big.NewInt(0), 0)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestMidnightWithdrawMath(t *testing.T) {
	u := NewMidnightUpdatedPosition(big.NewInt(895_500), big.NewInt(4500), big.NewInt(0))

	n, err := u.WithdrawableUnits(big.NewInt(10_000_000))
	require.NoError(t, err)
	require.Equal(t, "895500", n.String())
	n, err = u.WithdrawableUnits(big.NewInt(300_000))
	require.NoError(t, err)
	require.Equal(t, "300000", n.String())

	decrease, err := u.PendingFeeDecrease(big.NewInt(300_000))
	require.NoError(t, err)
	require.Equal(t, "1508", decrease.String())
	decrease, err = u.PendingFeeDecrease(big.NewInt(895_500))
	require.NoError(t, err)
	require.Equal(t, "4500", decrease.String())
	decrease, err = NewMidnightUpdatedPosition(big.NewInt(0), big.NewInt(0), big.NewInt(0)).PendingFeeDecrease(big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, "0", decrease.String())

	_, err = u.PendingFeeDecrease(big.NewInt(895_501))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = u.WithdrawableUnits(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewMidnightUpdatedPosition(big.NewInt(1), big.NewInt(2), big.NewInt(0)).FaceValue()
	require.ErrorIs(t, err, ErrMathReverts)
	var nilUpdated *MidnightUpdatedPosition
	_, err = nilUpdated.FaceValue()
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestMidnightSettlementFee(t *testing.T) {
	s := NewMidnightMarketState(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), [7]uint16{10, 20, 30, 40, 50, 60, 70}, 0, 4)
	for ttm, want := range map[int64]string{
		0:          "10000000000000",
		43_200:     "15000000000000",
		604_800:    "30000000000000",
		1_296_000:  "33478260869565",
		8_640_000:  "51111111111111",
		17_280_000: "61111111111111",
		31_104_000: "70000000000000",
		34_560_000: "70000000000000",
	} {
		fee, err := s.SettlementFee(big.NewInt(ttm))
		require.NoError(t, err)
		require.Equal(t, want, fee.String(), ttm)
	}

	zero := NewMidnightMarketState(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), [7]uint16{}, 0, 4)
	fee, err := zero.SettlementFee(big.NewInt(1_000_000))
	require.NoError(t, err)
	require.Equal(t, "0", fee.String())

	_, err = NewMidnightMarketState(big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0), [7]uint16{}, 0, 0).SettlementFee(big.NewInt(1))
	require.ErrorIs(t, err, ErrMarketNotCreated)
	_, err = s.SettlementFee(big.NewInt(-1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestMidnightMaxLifAndMaxDebt(t *testing.T) {
	for _, tc := range [][3]string{
		{"860000000000000000", "300000000000000000", "1043841336116910229"},
		{"980000000000000000", "300000000000000000", "1006036217303822937"},
		{"1000000000000000000", "300000000000000000", "1000000000000000000"},
	} {
		lltv, ok := new(big.Int).SetString(tc[0], 10)
		require.True(t, ok)
		cursor, ok := new(big.Int).SetString(tc[1], 10)
		require.True(t, ok)
		v, err := MidnightMaxLif(lltv, cursor)
		require.NoError(t, err)
		require.Equal(t, tc[2], v.String())
	}
	_, err := MidnightMaxLif(new(big.Int).Add(ops.Pow10(18), big.NewInt(1)), big.NewInt(0))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = MidnightMaxLif(big.NewInt(0), ops.Pow10(18))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = MidnightMaxLif(nil, big.NewInt(0))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	usdc := types.MustNewAddressFromHex("0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913")
	cbBTC := types.MustNewAddressFromHex("0xcbB7C0000aB88B473b1f5aFd9ef808440eed33Bf")
	market := NewMidnightMarket(big.NewInt(8453), types.MustNewAddressFromHex("0xAdedD8ab6dE832766Fedf0FaC4992E5C4D3EA18A"), usdc, []MidnightCollateralParams{
		*NewMidnightCollateralParams(usdc, big.NewInt(980_000_000_000_000_000), big.NewInt(300_000_000_000_000_000), types.MustNewAddressFromHex("0x4429112b3C00b40Cf295db81cfcdE39d7d5ADC1d")),
		*NewMidnightCollateralParams(cbBTC, big.NewInt(860_000_000_000_000_000), big.NewInt(300_000_000_000_000_000), types.MustNewAddressFromHex("0x663BECd10daE6C4A3Dcd89F1d76c1174199639B9")),
	}, big.NewInt(1_801_234_800), big.NewInt(3_000_000_000), types.ZeroAddress(), types.ZeroAddress())
	btcPrice, ok := new(big.Int).SetString("900000000000000000000000000000000000000", 10)
	require.True(t, ok)
	collateral := []*big.Int{big.NewInt(5_000_000), big.NewInt(100_000)}
	prices := []*big.Int{ops.Pow10(36), btcPrice}

	v, err := market.MaxDebt(big.NewInt(3), collateral, prices)
	require.NoError(t, err)
	require.Equal(t, "82300000", v.String())
	v, err = market.MaxDebt(big.NewInt(2), collateral, prices)
	require.NoError(t, err)
	require.Equal(t, "77400000", v.String())
	v, err = market.MaxDebt(big.NewInt(0), collateral, prices)
	require.NoError(t, err)
	require.Equal(t, "0", v.String())

	_, err = market.MaxDebt(big.NewInt(4), collateral, prices)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = market.MaxDebt(big.NewInt(1), collateral[:1], prices)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = market.MaxDebt(big.NewInt(1), []*big.Int{nil, big.NewInt(0)}, prices)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}
