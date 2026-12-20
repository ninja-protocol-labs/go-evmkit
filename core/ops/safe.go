package ops

import "math/bits"

// SafeAddUint64 returns a + b and whether the sum overflowed.
func SafeAddUint64(a, b uint64) (uint64, bool) {
	sum, carry := bits.Add64(a, b, 0)
	return sum, carry != 0
}

// SafeMulUint64 returns a * b and whether the product overflowed.
func SafeMulUint64(a, b uint64) (uint64, bool) {
	hi, lo := bits.Mul64(a, b)
	return lo, hi != 0
}

// MulDivUint64 returns a*b/c truncated, computed in 128 bits, and whether it fits in uint64.
// It panics if c is zero.
func MulDivUint64(a, b, c uint64) (uint64, bool) {
	if c == 0 {
		panic("ops: MulDivUint64 division by zero")
	}
	hi, lo := bits.Mul64(a, b)
	if hi >= c {
		return 0, false
	}
	q, _ := bits.Div64(hi, lo, c)
	return q, true
}

// IsPow2 reports whether x is a positive power of two, x > 0 && x&(x-1) == 0.
func IsPow2[T FixedInt](x T) bool {
	return x > 0 && x&(x-1) == 0
}
