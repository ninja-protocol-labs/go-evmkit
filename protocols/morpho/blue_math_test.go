package morpho

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

func TestBlueSharesMath(t *testing.T) {
	supplyAssets := big.NewInt(1_099_418_160_634_930)
	supplyShares, ok := new(big.Int).SetString("981377559602012243817", 10)
	require.True(t, ok)

	for _, tc := range []struct {
		name string
		fn   func(x, totalAssets, totalShares *big.Int) (*big.Int, error)
		x    *big.Int
		want string
	}{
		{"toSharesDown", ToSharesDown, big.NewInt(1000), "892633571"},
		{"toSharesUp", ToSharesUp, big.NewInt(1000), "892633572"},
		{"toAssetsDown", ToAssetsDown, big.NewInt(1_000_000_000_000_000), "1120280517"},
		{"toAssetsUp", ToAssetsUp, big.NewInt(1_000_000_000_000_000), "1120280518"},
	} {
		got, err := tc.fn(tc.x, supplyAssets, supplyShares)
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.want, got.String(), tc.name)

		_, err = tc.fn(nil, supplyAssets, supplyShares)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		_, err = tc.fn(ops.MaxUint(256), supplyAssets, supplyShares)
		require.ErrorIs(t, err, ErrMathReverts, tc.name)
	}

	empty, err := ToSharesDown(big.NewInt(1000), new(big.Int), new(big.Int))
	require.NoError(t, err)
	require.Equal(t, "1000000000", empty.String())
	none, err := ToAssetsDown(big.NewInt(1000), new(big.Int), new(big.Int))
	require.NoError(t, err)
	require.Zero(t, none.Sign())

	q := ops.Pow2(128)
	qMinusOne := new(big.Int).Sub(q, big.NewInt(1))
	down, err := ToSharesDown(qMinusOne, qMinusOne, new(big.Int).Sub(new(big.Int).Add(q, big.NewInt(1)), virtualShares))
	require.NoError(t, err)
	require.Equal(t, qMinusOne.String(), down.String())
	_, err = ToSharesUp(qMinusOne, qMinusOne, new(big.Int).Sub(new(big.Int).Add(q, big.NewInt(1)), virtualShares))
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = ToAssetsUp(qMinusOne, q, new(big.Int).Sub(q, virtualShares))
	require.ErrorIs(t, err, ErrMathReverts)
	exact, err := ToAssetsUp(big.NewInt(3), big.NewInt(1), big.NewInt(0))
	require.NoError(t, err)
	require.Equal(t, "1", exact.String())
}

func TestBlueMarketAccrue(t *testing.T) {
	supplyShares, ok := new(big.Int).SetString("981377559602012243817", 10)
	require.True(t, ok)
	borrowShares, ok := new(big.Int).SetString("870885909482314447123", 10)
	require.True(t, ok)
	market := NewMarket(big.NewInt(1_099_418_160_634_930), supplyShares, big.NewInt(989_676_038_204_617), borrowShares, big.NewInt(1_798_522_516), big.NewInt(100_000_000_000_000_000))
	rate := big.NewInt(1_500_000_000)

	for _, tc := range []struct {
		elapsed uint64
		growth  string
		want    string
	}{
		{86_400, "129608398442797", "[1099546430961218 981389008239809601735 989804308530905 870885909482314447123 1798608916 100000000000000000]"},
		{31_536_000, "48440475985791744", "[1147358538997294 985495279999927709744 1037616416566981 870885909482314447123 1830058516 100000000000000000]"},
	} {
		growth, err := WTaylorCompounded(rate, tc.elapsed)
		require.NoError(t, err)
		require.Equal(t, tc.growth, growth.String())

		accrued, err := market.Accrue(rate, 1_798_522_516+tc.elapsed)
		require.NoError(t, err)
		require.Equal(t, tc.want, fmt.Sprint([]*big.Int{accrued.TotalSupplyAssets, accrued.TotalSupplyShares, accrued.TotalBorrowAssets, accrued.TotalBorrowShares, accrued.LastUpdate, accrued.Fee}))
	}
	require.Equal(t, "1099418160634930", market.TotalSupplyAssets.String())

	same, err := market.Accrue(rate, 1_798_522_516)
	require.NoError(t, err)
	require.Zero(t, same.TotalBorrowAssets.Cmp(market.TotalBorrowAssets))
	idle, err := NewMarket(big.NewInt(5), big.NewInt(5), new(big.Int), new(big.Int), big.NewInt(1), new(big.Int)).Accrue(rate, 1_000)
	require.NoError(t, err)
	require.Equal(t, "5", idle.TotalSupplyAssets.String())
	require.Equal(t, "1000", idle.LastUpdate.String())
	noFee, err := NewMarket(big.NewInt(100), big.NewInt(100), big.NewInt(100), big.NewInt(100), new(big.Int), new(big.Int)).Accrue(big.NewInt(1_000_000_000_000_000_000), 1)
	require.NoError(t, err)
	require.Equal(t, "[266 100 266 100]", fmt.Sprint([]*big.Int{noFee.TotalSupplyAssets, noFee.TotalSupplyShares, noFee.TotalBorrowAssets, noFee.TotalBorrowShares}))

	_, err = market.Accrue(rate, 1_798_522_515)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = market.Accrue(nil, 1_798_522_516)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewMarket(nil, nil, nil, nil, nil, nil).Accrue(rate, 0)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = (*Market)(nil).Accrue(rate, 0)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewMarket(ops.MaxUint(128), big.NewInt(1), ops.MaxUint(128), big.NewInt(1), new(big.Int), new(big.Int)).Accrue(rate, 1_000_000)
	require.ErrorIs(t, err, ErrMathReverts)
	_, err = WTaylorCompounded(ops.MaxUint(256), 2)
	require.ErrorIs(t, err, ErrMathReverts)
}

func TestBluePositionAssetsAndHealth(t *testing.T) {
	market := NewMarket(big.NewInt(2_000_000), big.NewInt(1_000_000_000_000), big.NewInt(1_000_001), big.NewInt(1_000_000_000_000), new(big.Int), new(big.Int))
	position := NewPosition(big.NewInt(1_000_000_000), big.NewInt(1_000_000_000), big.NewInt(100_000_000_000_000))

	supplied, err := market.SupplyAssets(position)
	require.NoError(t, err)
	require.Equal(t, "1999", supplied.String())
	owed, err := market.BorrowAssets(position)
	require.NoError(t, err)
	require.Equal(t, "1001", owed.String())
	_, err = market.SupplyAssets(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = (*Market)(nil).BorrowAssets(position)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)

	price, ok := new(big.Int).SetString("3000000000000000000000000000", 10)
	require.True(t, ok)
	lltv := big.NewInt(860_000_000_000_000_000)
	maxBorrow, err := MaxBorrow(position.Collateral, price, lltv)
	require.NoError(t, err)
	require.Equal(t, "258000", maxBorrow.String())

	liquidation, err := LiquidationPrice(position.Collateral, big.NewInt(200_000), lltv)
	require.NoError(t, err)
	require.Equal(t, "2325590000000000000000000000", liquidation.String())
	atLiquidation, err := MaxBorrow(position.Collateral, liquidation, lltv)
	require.NoError(t, err)
	require.Equal(t, "200000", atLiquidation.String())
	below, err := MaxBorrow(position.Collateral, new(big.Int).Sub(liquidation, big.NewInt(1)), lltv)
	require.NoError(t, err)
	require.Equal(t, "199999", below.String())

	zero, err := LiquidationPrice(new(big.Int), new(big.Int), lltv)
	require.NoError(t, err)
	require.Zero(t, zero.Sign())
	_, err = LiquidationPrice(new(big.Int), big.NewInt(1), lltv)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = LiquidationPrice(big.NewInt(1), ops.Pow2(127), big.NewInt(1))
	require.ErrorIs(t, err, ErrMathReverts)
	require.EqualError(t, err, "morpho: liquidationPrice: math reverts: price "+new(big.Int).Mul(ops.Pow2(127), ops.Pow10(54)).String()+" is not a uint256")
	_, err = MaxBorrow(nil, price, lltv)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = MaxBorrow(ops.MaxUint(256), price, lltv)
	require.ErrorIs(t, err, ErrMathReverts)
}
