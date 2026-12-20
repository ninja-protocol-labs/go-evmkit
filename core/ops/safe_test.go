package ops

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSafeAddUint64(t *testing.T) {
	cases := []struct {
		a, b     uint64
		want     uint64
		overflow bool
	}{
		{0, 0, 0, false},
		{1, 2, 3, false},
		{^uint64(0) - 1, 1, ^uint64(0), false},
		{^uint64(0), 1, 0, true},
		{^uint64(0), ^uint64(0), ^uint64(0) - 1, true},
	}
	for _, tc := range cases {
		got, overflow := SafeAddUint64(tc.a, tc.b)
		require.Equal(t, tc.want, got, "%d + %d", tc.a, tc.b)
		require.Equal(t, tc.overflow, overflow, "%d + %d", tc.a, tc.b)
	}
}

func TestSafeMulUint64(t *testing.T) {
	cases := []struct {
		a, b     uint64
		want     uint64
		overflow bool
	}{
		{0, ^uint64(0), 0, false},
		{3, 4, 12, false},
		{^uint64(0) / 2, 2, ^uint64(0) - 1, false},
		{^uint64(0)/2 + 1, 2, 0, true},
		{1 << 32, 1 << 32, 0, true},
	}
	for _, tc := range cases {
		got, overflow := SafeMulUint64(tc.a, tc.b)
		require.Equal(t, tc.want, got, "%d * %d", tc.a, tc.b)
		require.Equal(t, tc.overflow, overflow, "%d * %d", tc.a, tc.b)
	}
}

func TestSafeUint64EdgePairs(t *testing.T) {
	maxV := ^uint64(0)
	edges := []uint64{0, 1, 2, 3, 0xff, 0x100, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1<<32 + 1, uint64(1)<<63 - 1, uint64(1) << 63, uint64(1)<<63 + 1, maxV / 3, maxV/2 - 1, maxV / 2, maxV/2 + 1, maxV - 1, maxV}
	limit := new(big.Int).Lsh(big.NewInt(1), 64)
	for _, a := range edges {
		for _, b := range edges {
			sum, overflow := SafeAddUint64(a, b)
			want := new(big.Int).Add(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
			require.Equal(t, want.Cmp(limit) >= 0, overflow, "%d + %d", a, b)
			require.Equal(t, new(big.Int).Mod(want, limit).Uint64(), sum, "%d + %d", a, b)
			require.Equal(t, a+b, sum, "%d + %d", a, b)

			prod, overflow := SafeMulUint64(a, b)
			want = new(big.Int).Mul(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
			require.Equal(t, want.Cmp(limit) >= 0, overflow, "%d * %d", a, b)
			require.Equal(t, new(big.Int).Mod(want, limit).Uint64(), prod, "%d * %d", a, b)
			require.Equal(t, a*b, prod, "%d * %d", a, b)

			sumBA, addOverflowBA := SafeAddUint64(b, a)
			sumAB, addOverflowAB := SafeAddUint64(a, b)
			require.Equal(t, sumAB, sumBA)
			require.Equal(t, addOverflowAB, addOverflowBA)
			prodBA, mulOverflowBA := SafeMulUint64(b, a)
			require.Equal(t, prod, prodBA)
			require.Equal(t, overflow, mulOverflowBA)
		}
	}
}

func TestSafeUint64Exhaustive8Bit(t *testing.T) {
	for a := uint64(0); a < 256; a++ {
		for b := uint64(0); b < 256; b++ {
			hiA, hiB := a<<56, b<<56
			sum, overflow := SafeAddUint64(hiA, hiB)
			require.Equal(t, a+b > 255, overflow, "%x + %x", hiA, hiB)
			require.Equal(t, hiA+hiB, sum)

			prod, overflow := SafeMulUint64(a<<32, b<<32)
			require.Equal(t, a != 0 && b != 0, overflow, "%x * %x", a<<32, b<<32)
			require.Equal(t, uint64(0), prod)

			prod, overflow = SafeMulUint64(a<<28, b<<28)
			require.Equal(t, a*b >= 256, overflow, "%x * %x", a<<28, b<<28)
			require.Equal(t, (a<<28)*(b<<28), prod)
		}
	}
}

func TestSafeZeroAllocs(t *testing.T) {
	require.Zero(t, testing.AllocsPerRun(100, func() { _, _ = SafeAddUint64(1<<63, 1<<63) }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _, _ = SafeMulUint64(1<<32, 1<<32) }))
}
