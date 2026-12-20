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
