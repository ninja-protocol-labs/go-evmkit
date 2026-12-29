package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestReferralFeeMatchesTheBundles(t *testing.T) {
	recipient := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	fee := NewReferralFee(ReferralFeePctFromBps(10), recipient)
	require.Zero(t, fee.Pct.Cmp(ops.Pow10(15)))
	amount := big.NewInt(1_000_000_000)

	deducted, err := fee.Deduct(amount)
	require.NoError(t, err)
	require.Zero(t, deducted.Cmp(big.NewInt(1_000_000)))
	onTop, err := fee.OnTop(amount)
	require.NoError(t, err)
	require.Zero(t, onTop.Cmp(big.NewInt(1_001_001)))
	gross, err := fee.Gross(amount)
	require.NoError(t, err)
	require.Zero(t, gross.Cmp(big.NewInt(1_001_001_001)))

	borrow := new(big.Int).Add(gross, big.NewInt(2_000_000))
	require.Zero(t, borrow.Cmp(big.NewInt(1_003_001_001)))
	charged, err := fee.Deduct(new(big.Int).Sub(borrow, big.NewInt(2_000_000)))
	require.NoError(t, err)
	require.Zero(t, new(big.Int).Sub(gross, charged).Cmp(amount))

	var none *ReferralFee
	for _, f := range []func(*big.Int) (*big.Int, error){none.Deduct, none.OnTop} {
		v, err := f(amount)
		require.NoError(t, err)
		require.Zero(t, v.Sign())
	}
	same, err := none.Gross(amount)
	require.NoError(t, err)
	require.Zero(t, same.Cmp(amount))

	_, err = NewReferralFee(ops.Pow10(18), recipient).Deduct(amount)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = NewReferralFee(big.NewInt(1), nil).OnTop(amount)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	zeroPct, err := NewReferralFee(new(big.Int), nil).Deduct(amount)
	require.NoError(t, err)
	require.Zero(t, zeroPct.Sign())
	_, err = fee.Gross(nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = fee.Deduct(ops.MaxUint(256))
	require.ErrorIs(t, err, ErrMathReverts)
}

func TestPenaltyAssetsRoundsUpPerAllocation(t *testing.T) {
	vault := types.MustNewAddressFromHex("0xbeef0e0834849aCC03f0089F01f4F1Eeb06873C9")
	adapter := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	params := NewMarketParams(adapter, adapter, adapter, adapter, big.NewInt(1))

	total, err := PenaltyAssets([]PublicAllocation{
		*NewIdleAllocation(vault, adapter, params, big.NewInt(1000), 500_000_000_000_000),
		*NewIdleAllocation(vault, adapter, params, big.NewInt(2000), 500_000_000_000_000),
		*NewIdleAllocation(vault, adapter, params, big.NewInt(3_000_001), 500_000_000_000_000),
		*NewIdleAllocation(vault, adapter, params, big.NewInt(5000), 0),
	})
	require.NoError(t, err)
	require.Zero(t, total.Cmp(big.NewInt(1503)))

	empty, err := PenaltyAssets(nil)
	require.NoError(t, err)
	require.Zero(t, empty.Sign())

	_, err = PenaltyAssets([]PublicAllocation{*NewIdleAllocation(vault, adapter, params, new(big.Int).Lsh(big.NewInt(1), 128), 1)})
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
}

func TestSharePricesRoundLikeTheBundles(t *testing.T) {
	up, err := DepositSharePriceE27(big.NewInt(10), big.NewInt(3))
	require.NoError(t, err)
	require.Equal(t, "3333333333333333333333333334", up.String())
	down, err := ExitSharePriceE27(big.NewInt(10), big.NewInt(3))
	require.NoError(t, err)
	require.Equal(t, "3333333333333333333333333333", down.String())

	raw, err := DepositSharePriceE27(big.NewInt(999_000_000), new(big.Int).Mul(big.NewInt(999), ops.Pow10(18)))
	require.NoError(t, err)
	require.Zero(t, raw.Cmp(ops.Pow10(15)))

	_, err = DepositSharePriceE27(big.NewInt(10), new(big.Int))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = ExitSharePriceE27(nil, big.NewInt(1))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = DepositSharePriceE27(ops.MaxUint(256), big.NewInt(1))
	require.ErrorIs(t, err, ErrMathReverts)
}
