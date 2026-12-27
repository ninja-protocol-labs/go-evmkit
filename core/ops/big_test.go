package ops

import (
	"math/big"
	"strings"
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

func TestPow10(t *testing.T) {
	for n := uint(0); n <= 100; n++ {
		v, ok := new(big.Int).SetString("1"+strings.Repeat("0", int(n)), 10)
		require.True(t, ok)
		require.Zero(t, v.Cmp(Pow10(n)), "n=%d", n)
	}
	require.NotSame(t, Pow10(18), Pow10(18))
}

func TestMulDivUint256(t *testing.T) {
	max256 := MaxUint(256)
	cases := []struct {
		a, b, d *big.Int
		r       Rounding
		want    *big.Int
		ok      bool
	}{
		{big.NewInt(7), big.NewInt(3), big.NewInt(2), RoundDown, big.NewInt(10), true},
		{big.NewInt(7), big.NewInt(3), big.NewInt(2), RoundUp, big.NewInt(11), true},
		{big.NewInt(7), big.NewInt(3), big.NewInt(2), RoundHalfUp, big.NewInt(11), true},
		{big.NewInt(5), big.NewInt(1), big.NewInt(4), RoundHalfUp, big.NewInt(1), true},
		{big.NewInt(6), big.NewInt(1), big.NewInt(4), RoundHalfUp, big.NewInt(2), true},
		{big.NewInt(5), big.NewInt(1), big.NewInt(3), RoundHalfUp, big.NewInt(2), true},
		{big.NewInt(4), big.NewInt(1), big.NewInt(3), RoundHalfUp, big.NewInt(1), true},
		{big.NewInt(8), big.NewInt(2), big.NewInt(4), RoundUp, big.NewInt(4), true},
		{big.NewInt(0), big.NewInt(9), big.NewInt(4), RoundUp, big.NewInt(0), true},
		{big.NewInt(0), big.NewInt(0), big.NewInt(1), RoundHalfUp, big.NewInt(0), true},
		{max256, big.NewInt(1), big.NewInt(1), RoundDown, max256, true},
		{max256, big.NewInt(1), big.NewInt(1), RoundUp, max256, true},
		{max256, big.NewInt(1), big.NewInt(1), RoundHalfUp, max256, true},
		{max256, big.NewInt(1), big.NewInt(2), RoundHalfUp, nil, false},
		{max256, big.NewInt(1), big.NewInt(3), RoundHalfUp, nil, false},
		{max256, big.NewInt(1), big.NewInt(2), RoundUp, new(big.Int).Add(new(big.Int).Rsh(max256, 1), big.NewInt(1)), true},
		{max256, big.NewInt(1), big.NewInt(2), RoundDown, new(big.Int).Rsh(max256, 1), true},
		{max256, big.NewInt(2), big.NewInt(2), RoundDown, nil, false},
		{Pow2(128), Pow2(128), big.NewInt(1), RoundDown, nil, false},
		{Pow2(128), MaxUint(128), big.NewInt(1), RoundDown, new(big.Int).Sub(Pow2(256), Pow2(128)), true},
		{big.NewInt(1), big.NewInt(1), big.NewInt(0), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), nil, RoundDown, nil, false},
		{nil, big.NewInt(1), big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(1), nil, big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(-1), big.NewInt(-1), big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), big.NewInt(-1), RoundDown, nil, false},
		{Pow2(256), big.NewInt(0), big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), Pow2(256), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), max256, RoundUp, big.NewInt(1), true},
		{big.NewInt(6), big.NewInt(1), big.NewInt(4), Rounding(3), nil, false},
		{big.NewInt(6), big.NewInt(1), big.NewInt(4), Rounding(255), nil, false},
	}
	for i, tc := range cases {
		v, ok := MulDivUint256(tc.a, tc.b, tc.d, tc.r)
		require.Equal(t, tc.ok, ok, "case %d", i)
		if !tc.ok {
			require.Nil(t, v, "case %d", i)
			continue
		}
		require.Zero(t, tc.want.Cmp(v), "case %d: %s", i, v)
	}
}

func TestMulDivUint256ExhaustiveSmall(t *testing.T) {
	for a := int64(0); a <= 40; a++ {
		for b := int64(0); b <= 40; b++ {
			for d := int64(1); d <= 40; d++ {
				down, ok := MulDivUint256(big.NewInt(a), big.NewInt(b), big.NewInt(d), RoundDown)
				require.True(t, ok)
				require.Equal(t, a*b/d, down.Int64())
				up, ok := MulDivUint256(big.NewInt(a), big.NewInt(b), big.NewInt(d), RoundUp)
				require.True(t, ok)
				require.Equal(t, (a*b+d-1)/d, up.Int64())
				half, ok := MulDivUint256(big.NewInt(a), big.NewInt(b), big.NewInt(d), RoundHalfUp)
				require.True(t, ok)
				require.Equal(t, (a*b+d/2)/d, half.Int64())
			}
		}
	}
}

func TestMulDivUint256DoesNotMutateInputs(t *testing.T) {
	a, b, d := big.NewInt(7), big.NewInt(3), big.NewInt(2)
	for _, r := range []Rounding{RoundDown, RoundUp, RoundHalfUp} {
		v, ok := MulDivUint256(a, b, d, r)
		require.True(t, ok)
		require.NotSame(t, a, v)
		require.NotSame(t, b, v)
		require.NotSame(t, d, v)
		require.Equal(t, int64(7), a.Int64())
		require.Equal(t, int64(3), b.Int64())
		require.Equal(t, int64(2), d.Int64())
	}
	v, ok := MulDivUint256(a, a, a, RoundUp)
	require.True(t, ok)
	require.Equal(t, int64(7), v.Int64())
	require.Equal(t, int64(7), a.Int64())
}

func TestBigFromUint(t *testing.T) {
	type seconds uint64
	require.Equal(t, "0", BigFromUint(uint8(0)).String())
	require.Equal(t, "255", BigFromUint(uint8(255)).String())
	require.Equal(t, "65535", BigFromUint(uint16(65535)).String())
	require.Equal(t, "4294967295", BigFromUint(uint32(4294967295)).String())
	require.Equal(t, "18446744073709551615", BigFromUint(^uint64(0)).String())
	require.Equal(t, "18446744073709551615", BigFromUint(^uint(0)).String())
	require.Equal(t, "3600", BigFromUint(seconds(3600)).String())
	a := BigFromUint(uint64(7))
	b := BigFromUint(uint64(7))
	require.NotSame(t, a, b)
	a.SetInt64(1)
	require.Equal(t, "7", b.String())
}

func TestBigFromInt(t *testing.T) {
	type delta int32
	require.Equal(t, "-128", BigFromInt(int8(-128)).String())
	require.Equal(t, "127", BigFromInt(int8(127)).String())
	require.Equal(t, "-32768", BigFromInt(int16(-32768)).String())
	require.Equal(t, "-2147483648", BigFromInt(int32(-2147483648)).String())
	require.Equal(t, "-9223372036854775808", BigFromInt(int64(-1<<63)).String())
	require.Equal(t, "9223372036854775807", BigFromInt(int64(1<<63-1)).String())
	require.Equal(t, "-5", BigFromInt(delta(-5)).String())
	require.Equal(t, "0", BigFromInt(0).String())
}

func TestMulDivFull(t *testing.T) {
	max256 := MaxUint(256)
	cases := []struct {
		a, b, d *big.Int
		r       Rounding
		want    *big.Int
		ok      bool
	}{
		{big.NewInt(7), big.NewInt(3), big.NewInt(2), RoundDown, big.NewInt(10), true},
		{big.NewInt(7), big.NewInt(3), big.NewInt(2), RoundUp, big.NewInt(11), true},
		{big.NewInt(7), big.NewInt(3), big.NewInt(2), RoundHalfUp, big.NewInt(11), true},
		{big.NewInt(5), big.NewInt(1), big.NewInt(4), RoundHalfUp, big.NewInt(1), true},
		{max256, max256, max256, RoundDown, max256, true},
		{max256, max256, max256, RoundUp, max256, true},
		{max256, big.NewInt(2), big.NewInt(2), RoundDown, max256, true},
		{max256, big.NewInt(2), big.NewInt(1), RoundDown, nil, false},
		{Pow2(128), Pow2(128), big.NewInt(1), RoundDown, nil, false},
		{Pow2(128), Pow2(128), big.NewInt(2), RoundDown, Pow2(255), true},
		{max256, max256, new(big.Int).Sub(max256, big.NewInt(1)), RoundDown, nil, false},
		{max256, big.NewInt(1), big.NewInt(1), RoundUp, max256, true},
		{max256, big.NewInt(1), big.NewInt(1), RoundHalfUp, max256, true},
		{max256, big.NewInt(3), big.NewInt(3), RoundHalfUp, max256, true},
		{big.NewInt(1), big.NewInt(1), big.NewInt(0), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), nil, RoundDown, nil, false},
		{nil, big.NewInt(1), big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(1), nil, big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(-1), big.NewInt(-1), big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), big.NewInt(-1), RoundDown, nil, false},
		{Pow2(256), big.NewInt(0), big.NewInt(1), RoundDown, nil, false},
		{big.NewInt(1), big.NewInt(1), Pow2(256), RoundDown, nil, false},
		{big.NewInt(6), big.NewInt(1), big.NewInt(4), Rounding(3), nil, false},
	}
	for i, tc := range cases {
		v, ok := MulDivFull(tc.a, tc.b, tc.d, tc.r)
		require.Equal(t, tc.ok, ok, "case %d", i)
		if !tc.ok {
			require.Nil(t, v, "case %d", i)
			continue
		}
		require.Zero(t, tc.want.Cmp(v), "case %d: %s", i, v)
	}
}

func TestMulDivFullExhaustiveSmall(t *testing.T) {
	for a := int64(0); a <= 40; a++ {
		for b := int64(0); b <= 40; b++ {
			for d := int64(1); d <= 40; d++ {
				down, ok := MulDivFull(big.NewInt(a), big.NewInt(b), big.NewInt(d), RoundDown)
				require.True(t, ok)
				require.Equal(t, a*b/d, down.Int64())
				up, ok := MulDivFull(big.NewInt(a), big.NewInt(b), big.NewInt(d), RoundUp)
				require.True(t, ok)
				require.Equal(t, (a*b+d-1)/d, up.Int64())
				half, ok := MulDivFull(big.NewInt(a), big.NewInt(b), big.NewInt(d), RoundHalfUp)
				require.True(t, ok)
				require.Equal(t, (a*b+d/2)/d, half.Int64())
			}
		}
	}
}

func TestMulDivFullDoesNotMutateInputs(t *testing.T) {
	a, b, d := big.NewInt(7), big.NewInt(3), big.NewInt(2)
	for _, r := range []Rounding{RoundDown, RoundUp, RoundHalfUp} {
		v, ok := MulDivFull(a, b, d, r)
		require.True(t, ok)
		require.NotSame(t, a, v)
		require.NotSame(t, b, v)
		require.NotSame(t, d, v)
		require.Equal(t, int64(7), a.Int64())
		require.Equal(t, int64(3), b.Int64())
		require.Equal(t, int64(2), d.Int64())
	}
	v, ok := MulDivFull(a, a, a, RoundUp)
	require.True(t, ok)
	require.Equal(t, int64(7), v.Int64())
	require.Equal(t, int64(7), a.Int64())
}

func TestBigMin(t *testing.T) {
	for a := int64(-5); a <= 5; a++ {
		for b := int64(-5); b <= 5; b++ {
			want := a
			if b < a {
				want = b
			}
			x, y := big.NewInt(a), big.NewInt(b)
			v := BigMin(x, y)
			require.Equal(t, want, v.Int64())
			require.NotSame(t, x, v)
			require.NotSame(t, y, v)
			v.SetInt64(99)
			require.Equal(t, a, x.Int64())
			require.Equal(t, b, y.Int64())
		}
	}
	require.Equal(t, "0", BigMin(nil, big.NewInt(3)).String())
	require.Equal(t, "-3", BigMin(nil, big.NewInt(-3)).String())
	require.Equal(t, "0", BigMin(big.NewInt(1), nil).String())
	require.Equal(t, "0", BigMin(nil, nil).String())
	x := big.NewInt(4)
	v := BigMin(x, x)
	require.NotSame(t, x, v)
	require.Equal(t, "4", v.String())
}

func TestBigEqInt(t *testing.T) {
	over := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(2))
	require.False(t, BigEqInt(nil, 0))
	require.True(t, BigEqInt(big.NewInt(0), 0))
	require.True(t, BigEqInt(big.NewInt(2), 2))
	require.False(t, BigEqInt(big.NewInt(2), 3))
	require.False(t, BigEqInt(over, 2))
	require.False(t, BigEqInt(over, uint64(2)))
	require.True(t, BigEqInt(big.NewInt(-1), -1))
	require.False(t, BigEqInt(big.NewInt(-1), uint64(1<<64-1)))
	require.False(t, BigEqInt(new(big.Int).SetUint64(1<<64-1), -1))
	require.True(t, BigEqInt(new(big.Int).SetUint64(1<<64-1), uint64(1<<64-1)))
	require.True(t, BigEqInt(big.NewInt(-1<<63), int64(-1<<63)))
	require.False(t, BigEqInt(new(big.Int).Sub(big.NewInt(-1<<63), big.NewInt(1)), int64(-1<<63)))
	require.True(t, BigEqInt(big.NewInt(255), uint8(255)))
	require.True(t, BigEqInt(big.NewInt(-128), int8(-128)))
}
