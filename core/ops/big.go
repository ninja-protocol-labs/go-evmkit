// Package ops holds the integer, byte and decimal-unit helpers shared by the codecs and contract clients.
package ops

import "math/big"

// IsUint reports whether x is set and 0 <= x < 2^bits.
func IsUint(x *big.Int, bits uint) bool {
	return x != nil && x.Sign() >= 0 && x.BitLen() <= int(bits)
}

// IsInt reports whether x is set and in the signed bits-bit range,
// -2^(bits-1) <= x < 2^(bits-1).
func IsInt(x *big.Int, bits uint) bool {
	if x == nil || bits == 0 {
		return false
	}
	n := x.BitLen()
	if x.Sign() >= 0 {
		return n < int(bits)
	}
	return n < int(bits) || (n == int(bits) && x.TrailingZeroBits() == bits-1)
}

// Pow2 returns 2^n.
func Pow2(n uint) *big.Int {
	return new(big.Int).Lsh(big.NewInt(1), n)
}

// Pow10 returns 10^n.
func Pow10(n uint) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), BigFromUint(n), nil)
}

// MulDivUint256 returns a*b/d rounded by r, and false when r is unknown, an input is not a uint256, d is zero, or a*b (plus d/2 for RoundHalfUp) exceeds uint256.
func MulDivUint256(a, b, d *big.Int, r Rounding) (*big.Int, bool) {
	if r > RoundHalfUp || !IsUint(a, 256) || !IsUint(b, 256) || !IsUint(d, 256) || d.Sign() == 0 {
		return nil, false
	}
	n := new(big.Int).Mul(a, b)
	if r == RoundHalfUp {
		n.Add(n, new(big.Int).Rsh(d, 1))
	}
	if n.BitLen() > 256 {
		return nil, false
	}
	q, m := n.QuoRem(n, d, new(big.Int))
	if r == RoundUp && m.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	return q, true
}

// MulDivFull returns a*b/d rounded by r from the full 512-bit product, as OpenZeppelin Math.mulDiv does.
// It returns false when r is unknown, an input is not a uint256, d is zero, or the rounded quotient exceeds uint256.
func MulDivFull(a, b, d *big.Int, r Rounding) (*big.Int, bool) {
	if r > RoundHalfUp || !IsUint(a, 256) || !IsUint(b, 256) || !IsUint(d, 256) || d.Sign() == 0 {
		return nil, false
	}
	n := new(big.Int).Mul(a, b)
	if r == RoundHalfUp {
		n.Add(n, new(big.Int).Rsh(d, 1))
	}
	q, m := n.QuoRem(n, d, new(big.Int))
	if r == RoundUp && m.Sign() != 0 {
		q.Add(q, big.NewInt(1))
	}
	if q.BitLen() > 256 {
		return nil, false
	}
	return q, true
}

// MaxUint returns 2^bits - 1, the largest bits-bit unsigned integer.
func MaxUint(bits uint) *big.Int {
	x := Pow2(bits)
	return x.Sub(x, big.NewInt(1))
}

// BigOrZero returns n, or a new zero when n is nil.
func BigOrZero(n *big.Int) *big.Int {
	if n == nil {
		return new(big.Int)
	}
	return n
}

// bigCmp compares a and b like big.Int.Cmp, treating nil as zero.
func bigCmp(a, b *big.Int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -b.Sign()
	case b == nil:
		return a.Sign()
	}
	return a.Cmp(b)
}

// BigGt reports whether a > b, treating nil as zero.
func BigGt(a, b *big.Int) bool {
	return bigCmp(a, b) > 0
}

// BigLt reports whether a < b, treating nil as zero.
func BigLt(a, b *big.Int) bool {
	return bigCmp(a, b) < 0
}

// BigGte reports whether a >= b, treating nil as zero.
func BigGte(a, b *big.Int) bool {
	return bigCmp(a, b) >= 0
}

// BigLte reports whether a <= b, treating nil as zero.
func BigLte(a, b *big.Int) bool {
	return bigCmp(a, b) <= 0
}

// BigEq reports whether a == b, treating nil as zero.
func BigEq(a, b *big.Int) bool {
	return bigCmp(a, b) == 0
}

// BigEqInt reports whether x is set and equals v, for any signed or unsigned integer type.
func BigEqInt[T Signed | Unsigned](x *big.Int, v T) bool {
	if x == nil {
		return false
	}
	if v < 0 {
		return x.IsInt64() && x.Int64() == int64(v)
	}
	return x.IsUint64() && x.Uint64() == uint64(v)
}

// BigIsZero reports whether x is nil or zero.
func BigIsZero(x *big.Int) bool {
	return x == nil || x.Sign() == 0
}

// BigIsNegative reports whether x is set and x < 0.
func BigIsNegative(x *big.Int) bool {
	return x != nil && x.Sign() < 0
}

// BigIsPositive reports whether x is set and x > 0.
func BigIsPositive(x *big.Int) bool {
	return x != nil && x.Sign() > 0
}

// BigAdd returns a new a + b, treating nil as zero.
func BigAdd(a, b *big.Int) *big.Int {
	return new(big.Int).Add(BigOrZero(a), BigOrZero(b))
}

// BigSub returns a new a - b, treating nil as zero.
func BigSub(a, b *big.Int) *big.Int {
	return new(big.Int).Sub(BigOrZero(a), BigOrZero(b))
}

// BigMul returns a new a * b, treating nil as zero.
func BigMul(a, b *big.Int) *big.Int {
	return new(big.Int).Mul(BigOrZero(a), BigOrZero(b))
}

// BigQuo returns a new a / b truncated toward zero like Solidity, treating nil as zero.
// It panics if b is nil or zero.
func BigQuo(a, b *big.Int) *big.Int {
	return new(big.Int).Quo(BigOrZero(a), BigOrZero(b))
}

// BigMin returns a new copy of the smaller of a and b, treating nil as zero.
func BigMin(a, b *big.Int) *big.Int {
	if bigCmp(a, b) <= 0 {
		return new(big.Int).Set(BigOrZero(a))
	}
	return new(big.Int).Set(BigOrZero(b))
}

// BigMulDiv returns a new x*num/den truncated toward zero, treating nil as zero.
// It panics if den is zero.
func BigMulDiv(x *big.Int, num, den uint64) *big.Int {
	v := new(big.Int).Mul(BigOrZero(x), BigFromUint(num))
	return v.Quo(v, BigFromUint(den))
}

// BigFromUint returns a new big.Int holding v.
func BigFromUint[T Unsigned](v T) *big.Int {
	return new(big.Int).SetUint64(uint64(v))
}

// BigFromInt returns a new big.Int holding v, keeping the sign.
func BigFromInt[T Signed](v T) *big.Int {
	return big.NewInt(int64(v))
}

// BigCopy returns a new copy of x, or nil when x is nil.
func BigCopy(x *big.Int) *big.Int {
	if x == nil {
		return nil
	}
	return new(big.Int).Set(x)
}
