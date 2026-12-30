package morpho

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzBlueSharesRoundInFavorOfTheProtocol$' -fuzztime=10s ./protocols/morpho
func FuzzBlueSharesRoundInFavorOfTheProtocol(f *testing.F) {
	f.Add([]byte{0x03, 0xe8}, []byte{0x0f, 0x42, 0x40}, []byte{0xe8, 0xd4, 0xa5, 0x10, 0x00})
	f.Add([]byte{}, []byte{}, []byte{})
	f.Add(make([]byte, 16), make([]byte, 16), make([]byte, 16))

	f.Fuzz(func(t *testing.T, xRaw, assetsRaw, sharesRaw []byte) {
		if len(xRaw) > 16 {
			xRaw = xRaw[:16]
		}
		if len(assetsRaw) > 16 {
			assetsRaw = assetsRaw[:16]
		}
		if len(sharesRaw) > 16 {
			sharesRaw = sharesRaw[:16]
		}
		x := new(big.Int).SetBytes(xRaw)
		totalAssets := new(big.Int).SetBytes(assetsRaw)
		totalShares := new(big.Int).SetBytes(sharesRaw)

		down, err := ToSharesDown(x, totalAssets, totalShares)
		if new(big.Int).Mul(x, new(big.Int).Add(totalShares, virtualShares)).BitLen() > 256 {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		require.NoError(t, err)
		up, err := ToSharesUp(x, totalAssets, totalShares)
		if new(big.Int).Add(new(big.Int).Mul(x, new(big.Int).Add(totalShares, virtualShares)), totalAssets).BitLen() > 256 {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		require.NoError(t, err)
		require.LessOrEqual(t, new(big.Int).Sub(up, down).Int64(), int64(1))
		require.GreaterOrEqual(t, up.Cmp(down), 0)

		back, err := ToAssetsDown(down, totalAssets, totalShares)
		require.NoError(t, err)
		require.LessOrEqual(t, back.Cmp(x), 0)
		owed, err := ToAssetsUp(up, totalAssets, totalShares)
		if new(big.Int).Add(new(big.Int).Mul(up, new(big.Int).Add(totalAssets, virtualAssets)), new(big.Int).Add(totalShares, big.NewInt(999_999))).BitLen() > 256 {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		require.NoError(t, err)
		require.GreaterOrEqual(t, owed.Cmp(x), 0)
	})
}

// go test -run '^$' -fuzz '^FuzzBlueLiquidationPriceIsTheHealthBoundary$' -fuzztime=10s ./protocols/morpho
func FuzzBlueLiquidationPriceIsTheHealthBoundary(f *testing.F) {
	f.Add([]byte{0x5a, 0xf3, 0x10, 0x7a, 0x40, 0x00}, []byte{0x03, 0x0d, 0x40}, uint64(860_000_000_000_000_000))
	f.Add([]byte{0x01}, []byte{0x01}, uint64(1))
	f.Add(make([]byte, 16), make([]byte, 16), uint64(999_999_999_999_999_999))

	f.Fuzz(func(t *testing.T, collateralRaw, borrowedRaw []byte, lltvRaw uint64) {
		if len(collateralRaw) > 16 {
			collateralRaw = collateralRaw[:16]
		}
		if len(borrowedRaw) > 16 {
			borrowedRaw = borrowedRaw[:16]
		}
		collateral := new(big.Int).SetBytes(collateralRaw)
		borrowed := new(big.Int).SetBytes(borrowedRaw)
		lltv := new(big.Int).SetUint64(lltvRaw%1_000_000_000_000_000_000 + 1)
		if collateral.Sign() == 0 {
			collateral.SetInt64(1)
		}

		price, err := LiquidationPrice(collateral, borrowed, lltv)
		if err != nil {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		atPrice, err := MaxBorrow(collateral, price, lltv)
		if err != nil {
			require.ErrorIs(t, err, ErrMathReverts)
			return
		}
		require.GreaterOrEqual(t, atPrice.Cmp(borrowed), 0)
		if price.Sign() == 0 {
			return
		}
		below, err := MaxBorrow(collateral, new(big.Int).Sub(price, big.NewInt(1)), lltv)
		require.NoError(t, err)
		require.Negative(t, below.Cmp(borrowed))
	})
}

// go test -run '^$' -fuzz '^FuzzBlueDecodersNeverPanic$' -fuzztime=10s ./protocols/morpho
func FuzzBlueDecodersNeverPanic(f *testing.F) {
	f.Add([]byte{}, uint64(0))
	f.Add(make([]byte, 192), uint64(1_800_000_000))
	f.Add([]byte{0x08, 0xc3, 0x79, 0xa0}, uint64(1))

	f.Fuzz(func(t *testing.T, data []byte, timestamp uint64) {
		_, _ = DecodeBlueMarket(data)
		_, _ = DecodeBluePosition(data)
		_, _ = DecodeBlueIDToMarketParams(data)
		_, _ = DecodeBlueAssetsShares(data)
		_, _ = DecodeIrmRateAtTarget(data)
		require.Error(t, DecodeError(data))
		_, _ = ExtractBlueSupplies([]core.Log{{Topics: []types.Hash{}, Data: data}})
		_, _ = ExtractBlueLiquidations([]core.Log{{Data: data}})

		if m, err := DecodeBlueMarket(data); err == nil {
			_, _ = m.Accrue(new(big.Int).SetBytes(data[:min(len(data), 8)]), timestamp)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzReferralFeeGrossLeavesTheNet$' -fuzztime=10s ./protocols/morpho
func FuzzReferralFeeGrossLeavesTheNet(f *testing.F) {
	f.Add(uint64(10), []byte{0x3b, 0x9a, 0xca, 0x00})
	f.Add(uint64(0), []byte{})
	f.Add(uint64(9_999), make([]byte, 16))

	f.Fuzz(func(t *testing.T, bps uint64, netRaw []byte) {
		if len(netRaw) > 16 {
			netRaw = netRaw[:16]
		}
		fee := NewReferralFee(ReferralFeePctFromBps(bps%10_000), types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333"))
		net := new(big.Int).SetBytes(netRaw)

		gross, err := fee.Gross(net)
		require.NoError(t, err)
		deducted, err := fee.Deduct(gross)
		require.NoError(t, err)
		left := new(big.Int).Sub(gross, deducted)
		require.GreaterOrEqual(t, left.Cmp(net), 0)
		require.LessOrEqual(t, new(big.Int).Sub(left, net).Int64(), int64(1))

		onTop, err := fee.OnTop(net)
		require.NoError(t, err)
		require.LessOrEqual(t, new(big.Int).Add(net, onTop).Cmp(gross), 0)
	})
}
