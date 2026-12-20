package ops

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsUint(t *testing.T) {
	max256, _ := new(big.Int).SetString("115792089237316195423570985008687907853269984665640564039457584007913129639935", 10)
	cases := []struct {
		x    *big.Int
		bits uint
		want bool
	}{
		{nil, 256, false},
		{big.NewInt(-1), 256, false},
		{big.NewInt(0), 0, true},
		{big.NewInt(1), 0, false},
		{big.NewInt(255), 8, true},
		{big.NewInt(256), 8, false},
		{max256, 256, true},
		{new(big.Int).Add(max256, big.NewInt(1)), 256, false},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, IsUint(tc.x, tc.bits), "%v uint%d", tc.x, tc.bits)
	}
}

func TestIsInt(t *testing.T) {
	cases := []struct {
		x    *big.Int
		bits uint
		want bool
	}{
		{nil, 24, false},
		{big.NewInt(0), 0, false},
		{big.NewInt(0), 1, true},
		{big.NewInt(-1), 1, true},
		{big.NewInt(1), 1, false},
		{big.NewInt(127), 8, true},
		{big.NewInt(128), 8, false},
		{big.NewInt(-128), 8, true},
		{big.NewInt(-129), 8, false},
		{big.NewInt(1<<23 - 1), 24, true},
		{big.NewInt(-1 << 23), 24, true},
		{big.NewInt(1 << 23), 24, false},
		{big.NewInt(-1<<23 - 1), 24, false},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, IsInt(tc.x, tc.bits), "%v int%d", tc.x, tc.bits)
	}
}

func TestPow2(t *testing.T) {
	require.Equal(t, "1", Pow2(0).String())
	require.Equal(t, "340282366920938463463374607431768211456", Pow2(128).String())
	p := Pow2(8)
	p.SetInt64(0)
	require.Equal(t, "256", Pow2(8).String())
}

func TestMaxUint(t *testing.T) {
	require.Equal(t, "0", MaxUint(0).String())
	require.Equal(t, "255", MaxUint(8).String())
	require.Equal(t, "18446744073709551615", MaxUint(64).String())
	require.Equal(t, "115792089237316195423570985008687907853269984665640564039457584007913129639935", MaxUint(256).String())
	m := MaxUint(8)
	m.SetInt64(0)
	require.Equal(t, "255", MaxUint(8).String())
}

func TestMaxUintEveryWidth(t *testing.T) {
	want := new(big.Int)
	for bits := uint(0); bits <= 1100; bits++ {
		got := MaxUint(bits)
		require.Zero(t, want.Cmp(got), "2^%d-1", bits)
		require.Equal(t, int(bits), got.BitLen(), "2^%d-1", bits)
		require.True(t, IsUint(got, bits), "2^%d-1", bits)
		require.False(t, IsUint(new(big.Int).Add(got, big.NewInt(1)), bits), "2^%d", bits)
		require.Zero(t, Pow2(bits).Cmp(new(big.Int).Add(got, big.NewInt(1))), "2^%d", bits)
		if bits > 0 {
			require.False(t, IsUint(got, bits-1), "2^%d-1", bits)
			require.True(t, IsInt(got, bits+1), "2^%d-1", bits)
			require.False(t, IsInt(got, bits), "2^%d-1", bits)
		}
		want.Lsh(want, 1).Or(want, big.NewInt(1))
	}
}

func TestIsUintEveryWidth(t *testing.T) {
	for bits := uint(0); bits <= 300; bits++ {
		top := new(big.Int).Lsh(big.NewInt(1), bits)
		maxV := new(big.Int).Sub(top, big.NewInt(1))
		require.True(t, IsUint(big.NewInt(0), bits), "0 uint%d", bits)
		require.True(t, IsUint(maxV, bits), "2^%d-1 uint%d", bits, bits)
		require.False(t, IsUint(top, bits), "2^%d uint%d", bits, bits)
		require.False(t, IsUint(new(big.Int).Add(top, big.NewInt(1)), bits), "2^%d+1 uint%d", bits, bits)
		require.False(t, IsUint(big.NewInt(-1), bits), "-1 uint%d", bits)
		require.False(t, IsUint(new(big.Int).Neg(top), bits), "-2^%d uint%d", bits, bits)
		require.False(t, IsUint(nil, bits), "nil uint%d", bits)
		if bits > 0 {
			require.True(t, IsUint(big.NewInt(1), bits), "1 uint%d", bits)
			require.True(t, IsUint(new(big.Int).Rsh(top, 1), bits), "2^%d uint%d", bits-1, bits)
		}
	}
}

func TestIsIntEveryWidth(t *testing.T) {
	require.False(t, IsInt(big.NewInt(0), 0))
	require.False(t, IsInt(big.NewInt(-1), 0))
	for bits := uint(1); bits <= 300; bits++ {
		half := new(big.Int).Lsh(big.NewInt(1), bits-1)
		minV := new(big.Int).Neg(half)
		maxV := new(big.Int).Sub(half, big.NewInt(1))
		require.True(t, IsInt(big.NewInt(0), bits), "0 int%d", bits)
		require.True(t, IsInt(big.NewInt(-1), bits), "-1 int%d", bits)
		require.True(t, IsInt(minV, bits), "min int%d", bits)
		require.True(t, IsInt(maxV, bits), "max int%d", bits)
		require.False(t, IsInt(half, bits), "max+1 int%d", bits)
		require.False(t, IsInt(new(big.Int).Sub(minV, big.NewInt(1)), bits), "min-1 int%d", bits)
		require.False(t, IsInt(new(big.Int).Lsh(half, 1), bits), "2^%d int%d", bits, bits)
		require.False(t, IsInt(new(big.Int).Neg(new(big.Int).Lsh(half, 1)), bits), "-2^%d int%d", bits, bits)
		require.False(t, IsInt(nil, bits), "nil int%d", bits)
		require.Equal(t, bits > 1, IsInt(big.NewInt(1), bits), "1 int%d", bits)
	}
}

func TestIsIntDoesNotModifyInput(t *testing.T) {
	x := big.NewInt(-129)
	require.False(t, IsInt(x, 8))
	require.Equal(t, "-129", x.String())
	y := big.NewInt(-128)
	require.True(t, IsInt(y, 8))
	require.Equal(t, "-128", y.String())
}

func TestIsIntExhaustiveSmallWidths(t *testing.T) {
	for bits := uint(1); bits <= 16; bits++ {
		lo := -(int64(1) << (bits - 1))
		hi := int64(1)<<(bits-1) - 1
		for v := lo - 300; v <= hi+300; v++ {
			require.Equal(t, v >= lo && v <= hi, IsInt(big.NewInt(v), bits), "%d int%d", v, bits)
			require.Equal(t, v >= 0 && v < int64(1)<<bits, IsUint(big.NewInt(v), bits), "%d uint%d", v, bits)
		}
	}
}

func TestPow2EveryExponent(t *testing.T) {
	want := big.NewInt(1)
	for n := uint(0); n <= 1100; n++ {
		got := Pow2(n)
		require.Zero(t, want.Cmp(got), "2^%d", n)
		require.Equal(t, int(n)+1, got.BitLen(), "2^%d", n)
		require.Equal(t, n, got.TrailingZeroBits(), "2^%d", n)
		want.Lsh(want, 1)
	}
	a, b := Pow2(64), Pow2(64)
	a.SetInt64(5)
	require.Equal(t, "18446744073709551616", b.String())
	require.Equal(t, "18446744073709551616", Pow2(64).String())
}

func TestBigOrZero(t *testing.T) {
	n := big.NewInt(7)
	require.Same(t, n, BigOrZero(n))
	z := BigOrZero(nil)
	require.Zero(t, z.Sign())
	z.SetInt64(5)
	require.Zero(t, BigOrZero(nil).Sign())
}

func TestBigCompare(t *testing.T) {
	one, minusOne := big.NewInt(1), big.NewInt(-1)
	require.True(t, BigEq(nil, nil))
	require.True(t, BigEq(nil, new(big.Int)))
	require.True(t, BigEq(new(big.Int), nil))
	require.True(t, BigGt(one, nil))
	require.True(t, BigLt(nil, one))
	require.True(t, BigGt(nil, minusOne))
	require.True(t, BigLt(minusOne, nil))
	require.True(t, BigGte(nil, nil))
	require.True(t, BigLte(nil, nil))
	require.False(t, BigGt(nil, nil))
	require.False(t, BigLt(nil, nil))
	require.True(t, BigGt(new(big.Int).Lsh(one, 300), new(big.Int).Lsh(one, 299)))
	require.True(t, BigLt(new(big.Int).Neg(new(big.Int).Lsh(one, 300)), minusOne))
}

func TestBigCompareExhaustiveSmall(t *testing.T) {
	values := []*big.Int{nil}
	for i := int64(-20); i <= 20; i++ {
		values = append(values, big.NewInt(i))
	}
	for _, a := range values {
		for _, b := range values {
			x, y := int64(0), int64(0)
			if a != nil {
				x = a.Int64()
			}
			if b != nil {
				y = b.Int64()
			}
			require.Equal(t, x > y, BigGt(a, b), "%v > %v", a, b)
			require.Equal(t, x < y, BigLt(a, b), "%v < %v", a, b)
			require.Equal(t, x >= y, BigGte(a, b), "%v >= %v", a, b)
			require.Equal(t, x <= y, BigLte(a, b), "%v <= %v", a, b)
			require.Equal(t, x == y, BigEq(a, b), "%v == %v", a, b)
		}
	}
}

func TestBigIsZero(t *testing.T) {
	require.True(t, BigIsZero(nil))
	require.True(t, BigIsZero(new(big.Int)))
	require.True(t, BigIsZero(big.NewInt(0)))
	require.False(t, BigIsZero(big.NewInt(1)))
	require.False(t, BigIsZero(big.NewInt(-1)))
	require.False(t, BigIsZero(new(big.Int).Lsh(big.NewInt(1), 256)))
}

func TestBigArithmeticExhaustiveSmall(t *testing.T) {
	values := []*big.Int{nil}
	for i := int64(-20); i <= 20; i++ {
		values = append(values, big.NewInt(i))
	}
	for _, a := range values {
		for _, b := range values {
			x, y := int64(0), int64(0)
			if a != nil {
				x = a.Int64()
			}
			if b != nil {
				y = b.Int64()
			}
			require.Equal(t, x+y, BigAdd(a, b).Int64(), "%v + %v", a, b)
			require.Equal(t, x-y, BigSub(a, b).Int64(), "%v - %v", a, b)
			require.Equal(t, x*y, BigMul(a, b).Int64(), "%v * %v", a, b)
			if y == 0 {
				require.Panics(t, func() { BigQuo(a, b) })
				continue
			}
			require.Equal(t, x/y, BigQuo(a, b).Int64(), "%v / %v", a, b)
		}
	}
}

func TestBigArithmeticDoesNotModifyInputs(t *testing.T) {
	a, b := big.NewInt(7), big.NewInt(3)
	for _, r := range []*big.Int{BigAdd(a, b), BigSub(a, b), BigMul(a, b), BigQuo(a, b)} {
		require.NotSame(t, a, r)
		require.NotSame(t, b, r)
	}
	require.Equal(t, int64(7), a.Int64())
	require.Equal(t, int64(3), b.Int64())
	z := BigAdd(nil, nil)
	z.SetInt64(5)
	require.True(t, BigIsZero(BigAdd(nil, nil)))
}

func TestBigArithmeticLarge(t *testing.T) {
	max256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	require.Zero(t, BigAdd(max256, big.NewInt(1)).Cmp(new(big.Int).Lsh(big.NewInt(1), 256)))
	require.Zero(t, BigSub(nil, max256).Cmp(new(big.Int).Neg(max256)))
	require.Zero(t, BigMul(max256, max256).Cmp(new(big.Int).Mul(max256, max256)))
	require.Zero(t, BigQuo(max256, big.NewInt(-2)).Cmp(new(big.Int).Neg(new(big.Int).Rsh(max256, 1))))
}

func TestBigCopy(t *testing.T) {
	require.Nil(t, BigCopy(nil))
	for _, x := range []*big.Int{new(big.Int), big.NewInt(-7), new(big.Int).Lsh(big.NewInt(1), 300)} {
		c := BigCopy(x)
		require.NotSame(t, x, c)
		require.Zero(t, x.Cmp(c))
		before := new(big.Int).Set(x)
		c.Add(c, big.NewInt(1))
		require.Zero(t, x.Cmp(before))
	}
}

func TestBigIsPositive(t *testing.T) {
	require.False(t, BigIsPositive(nil))
	require.False(t, BigIsPositive(new(big.Int)))
	require.False(t, BigIsPositive(big.NewInt(-1)))
	require.False(t, BigIsPositive(new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 300))))
	require.True(t, BigIsPositive(big.NewInt(1)))
	require.True(t, BigIsPositive(new(big.Int).Lsh(big.NewInt(1), 300)))
	for i := int64(-50); i <= 50; i++ {
		require.Equal(t, i > 0, BigIsPositive(big.NewInt(i)), "%d", i)
	}
}

func TestBigIsNegative(t *testing.T) {
	require.False(t, BigIsNegative(nil))
	require.False(t, BigIsNegative(new(big.Int)))
	require.False(t, BigIsNegative(big.NewInt(1)))
	require.False(t, BigIsNegative(new(big.Int).Lsh(big.NewInt(1), 300)))
	require.True(t, BigIsNegative(big.NewInt(-1)))
	require.True(t, BigIsNegative(new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 300))))
	for i := int64(-50); i <= 50; i++ {
		require.Equal(t, i < 0, BigIsNegative(big.NewInt(i)), "%d", i)
	}
}

func TestBigZeroAllocs(t *testing.T) {
	x, y := big.NewInt(5), new(big.Int).Lsh(big.NewInt(1), 300)
	neg, min256 := big.NewInt(-5), new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 255))
	for name, f := range map[string]func(){
		"IsUint":         func() { _ = IsUint(y, 256) },
		"IsInt positive": func() { _ = IsInt(x, 256) },
		"IsInt negative": func() { _ = IsInt(neg, 256) },
		"IsInt minimum":  func() { _ = IsInt(min256, 256) },
		"BigOrZero":      func() { _ = BigOrZero(x) },
		"BigGt":          func() { _ = BigGt(x, y) },
		"BigLt":          func() { _ = BigLt(nil, y) },
		"BigGte":         func() { _ = BigGte(neg, nil) },
		"BigLte":         func() { _ = BigLte(x, x) },
		"BigEq":          func() { _ = BigEq(nil, nil) },
		"BigIsZero":      func() { _ = BigIsZero(x) },
		"BigIsPositive":  func() { _ = BigIsPositive(neg) },
		"BigIsNegative":  func() { _ = BigIsNegative(neg) },
	} {
		require.Zero(t, testing.AllocsPerRun(100, f), name)
	}
}

func TestBigMulDiv(t *testing.T) {
	require.Zero(t, BigMulDiv(nil, 150, 100).Sign())
	require.Equal(t, int64(31500), BigMulDiv(big.NewInt(21000), 150, 100).Int64())
	require.Equal(t, int64(10), BigMulDiv(big.NewInt(7), 3, 2).Int64())
	require.Equal(t, int64(-10), BigMulDiv(big.NewInt(-7), 3, 2).Int64())
	require.Zero(t, BigMulDiv(big.NewInt(5), 0, 100).Sign())
	huge := new(big.Int).Lsh(big.NewInt(1), 300)
	require.Zero(t, BigMulDiv(huge, 200, 100).Cmp(new(big.Int).Lsh(big.NewInt(1), 301)))
	require.Panics(t, func() { BigMulDiv(big.NewInt(1), 1, 0) })

	x := big.NewInt(21000)
	r := BigMulDiv(x, 150, 100)
	require.NotSame(t, x, r)
	require.Equal(t, int64(21000), x.Int64())
}

func TestBigMulDivExhaustiveSmall(t *testing.T) {
	for x := int64(-50); x <= 50; x++ {
		for _, num := range []uint64{0, 1, 99, 100, 101, 150, 200, 1000} {
			for _, den := range []uint64{1, 2, 3, 100, 7} {
				require.Equal(t, x*int64(num)/int64(den), BigMulDiv(big.NewInt(x), num, den).Int64(), "%d*%d/%d", x, num, den)
			}
		}
	}
}
