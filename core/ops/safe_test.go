package ops

import (
	"math/big"
	"math/bits"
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
	require.Zero(t, testing.AllocsPerRun(100, func() { _, _ = SafeAddUint64(uint64(1)<<63, uint64(1)<<63) }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _, _ = SafeMulUint64(1<<32, 1<<32) }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _, _ = MulDivUint64(1<<40, 150, 100) }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsPow2(uint64(1) << 40) }))
}

func TestMulDivUint64(t *testing.T) {
	max := ^uint64(0)
	for _, c := range []struct {
		a, b, d, q uint64
		ok         bool
	}{
		{0, 0, 1, 0, true},
		{21000, 120, 100, 25200, true},
		{21000, 150, 100, 31500, true},
		{7, 3, 2, 10, true},
		{max, 100, 100, max, true},
		{max, max, max, max, true},
		{max, 2, 1, 0, false},
		{max, 101, 100, 0, false},
		{uint64(1) << 63, 2, 2, uint64(1) << 63, true},
		{uint64(1) << 63, 4, 2, 0, false},
		{max, 1, 1, max, true},
	} {
		q, ok := MulDivUint64(c.a, c.b, c.d)
		require.Equal(t, c.ok, ok, "%d*%d/%d", c.a, c.b, c.d)
		require.Equal(t, c.q, q, "%d*%d/%d", c.a, c.b, c.d)
	}
	require.Panics(t, func() { MulDivUint64(1, 1, 0) })
}

func TestMulDivUint64Exhaustive8Bit(t *testing.T) {
	for a := range uint64(256) {
		for b := range uint64(256) {
			for _, d := range []uint64{1, 2, 3, 7, 100, 255} {
				q, ok := MulDivUint64(a, b, d)
				require.True(t, ok)
				require.Equal(t, a*b/d, q)
			}
		}
	}
}

func TestMulDivUint64MatchesBig(t *testing.T) {
	max := ^uint64(0)
	edges := []uint64{0, 1, 2, 99, 100, 101, 1 << 32, 1<<32 + 1, uint64(1) << 63, uint64(1)<<63 + 1, max - 1, max}
	for _, a := range edges {
		for _, b := range edges {
			for _, d := range edges {
				if d == 0 {
					continue
				}
				e := new(big.Int).Mul(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
				e.Quo(e, new(big.Int).SetUint64(d))
				q, ok := MulDivUint64(a, b, d)
				require.Equal(t, e.IsUint64(), ok, "%d*%d/%d", a, b, d)
				if ok {
					require.Equal(t, e.Uint64(), q, "%d*%d/%d", a, b, d)
				}
			}
		}
	}
}

func TestIsPow2(t *testing.T) {
	for i := range 64 {
		require.True(t, IsPow2(uint64(1)<<i), "1<<%d", i)
	}
	for i := range 63 {
		require.True(t, IsPow2(int64(1)<<i), "int64 1<<%d", i)
	}
	for _, x := range []uint64{0, 3, 5, 6, 7, 9, 12, 255, 1<<32 + 1, ^uint64(0), uint64(1)<<63 | 1} {
		require.False(t, IsPow2(x), "%d", x)
	}
	for _, x := range []int64{0, -1, -2, -4, -1 << 62, -1 << 63, 3, 6} {
		require.False(t, IsPow2(x), "%d", x)
	}
	require.True(t, IsPow2(uint8(128)))
	require.False(t, IsPow2(int8(-128)))
	require.True(t, IsPow2(int8(64)))
	require.True(t, IsPow2(uint16(1<<15)))
	require.False(t, IsPow2(int16(-1<<15)))
	require.True(t, IsPow2(uint32(1<<31)))
	require.False(t, IsPow2(int32(-1<<31)))
}

func TestIsPow2Exhaustive16Bit(t *testing.T) {
	for x := range 1 << 16 {
		u := uint16(x)
		s := int16(u)
		require.Equal(t, bits.OnesCount16(u) == 1, IsPow2(u), "uint16 %d", u)
		require.Equal(t, s > 0 && bits.OnesCount16(u) == 1, IsPow2(s), "int16 %d", s)
	}
}
