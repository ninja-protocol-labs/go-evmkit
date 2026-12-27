package ops

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"math/bits"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzRanges$' -fuzztime=10s ./core/ops
func FuzzRanges(f *testing.F) {
	f.Add([]byte{0x80}, uint(8))
	f.Add([]byte{0x7f, 0xff, 0xff}, uint(24))
	f.Add([]byte{}, uint(0))
	f.Add(make([]byte, 32), uint(256))
	f.Fuzz(func(t *testing.T, b []byte, bits uint) {
		if len(b) > 64 {
			b = b[:64]
		}
		bits %= 520
		u := new(big.Int).SetBytes(b)
		top := new(big.Int).Lsh(big.NewInt(1), bits)
		require.Equal(t, u.Cmp(top) < 0, IsUint(u, bits))
		require.False(t, IsUint(new(big.Int).Neg(new(big.Int).Add(u, big.NewInt(1))), bits))

		s := new(big.Int).Sub(u, new(big.Int).Rsh(top, 1))
		half := new(big.Int).Rsh(top, 1)
		want := bits > 0 && s.Cmp(new(big.Int).Neg(half)) >= 0 && s.Cmp(half) < 0
		require.Equal(t, want, IsInt(s, bits))
	})
}

// go test -run '^$' -fuzz '^FuzzSigned$' -fuzztime=10s ./core/ops
func FuzzSigned(f *testing.F) {
	f.Add([]byte{0x80})
	f.Add([]byte{0xff, 0xff, 0xc4})
	f.Add(make([]byte, 32))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) == 0 || len(b) > 64 {
			return
		}
		x := SignedFromBytes(b)
		require.True(t, IsInt(x, uint(len(b))*8))
		require.Equal(t, b, SignedToBytes(x, len(b)))
		over := new(big.Int).Lsh(big.NewInt(1), uint(len(b))*8-1)
		require.Nil(t, SignedToBytes(over, len(b)))
		require.Nil(t, SignedToBytes(new(big.Int).Sub(new(big.Int).Neg(over), big.NewInt(1)), len(b)))
	})
}

// go test -run '^$' -fuzz '^FuzzSafeUint64$' -fuzztime=10s ./core/ops
func FuzzSafeUint64(f *testing.F) {
	f.Add(uint64(0), uint64(0))
	f.Add(^uint64(0), uint64(1))
	f.Add(uint64(1)<<32, uint64(1)<<32)
	f.Fuzz(func(t *testing.T, a, b uint64) {
		limit := new(big.Int).Lsh(big.NewInt(1), 64)

		sum, overflow := SafeAddUint64(a, b)
		want := new(big.Int).Add(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
		require.Equal(t, want.Cmp(limit) >= 0, overflow)
		require.Equal(t, new(big.Int).Mod(want, limit).Uint64(), sum)

		prod, overflow := SafeMulUint64(a, b)
		want = new(big.Int).Mul(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
		require.Equal(t, want.Cmp(limit) >= 0, overflow)
		require.Equal(t, new(big.Int).Mod(want, limit).Uint64(), prod)
	})
}

// go test -run '^$' -fuzz '^FuzzUint64FromBytes$' -fuzztime=10s ./core/ops
func FuzzUint64FromBytes(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Add(append([]byte{1}, make([]byte, 8)...))
	f.Fuzz(func(t *testing.T, b []byte) {
		want := new(big.Int).SetBytes(b)
		got, ok := Uint64FromBytes(b)
		require.Equal(t, want.IsUint64(), ok)
		if ok {
			require.Equal(t, want.Uint64(), got)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzIntFromBytes$' -fuzztime=10s ./core/ops
func FuzzIntFromBytes(f *testing.F) {
	f.Add([]byte{0x20}, 32)
	f.Add([]byte{0x21}, 32)
	f.Add([]byte{}, -1)
	f.Fuzz(func(t *testing.T, b []byte, max int) {
		want := new(big.Int).SetBytes(b)
		got, ok := IntFromBytes(b, max)
		require.Equal(t, max >= 0 && want.Cmp(big.NewInt(int64(max))) <= 0, ok)
		if ok {
			require.Equal(t, want.Int64(), int64(got))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzTail$' -fuzztime=10s ./core/ops
func FuzzTail(f *testing.F) {
	f.Add(make([]byte, 32), uint64(0))
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8}, ^uint64(0))
	f.Add([]byte{0x80, 0, 0, 0, 0, 0, 0, 0, 0x7f}, uint64(1)<<63)
	f.Fuzz(func(t *testing.T, b []byte, v uint64) {
		if len(b) < 8 {
			require.Panics(t, func() { Tail[uint64](b) })
			require.Panics(t, func() { PutTail(b, int64(v)) })
			return
		}
		n := len(b)
		require.Equal(t, b[n-1], Tail[uint8](b))
		require.Equal(t, int8(b[n-1]), Tail[int8](b))
		require.Equal(t, binary.BigEndian.Uint16(b[n-2:]), Tail[uint16](b))
		require.Equal(t, int16(binary.BigEndian.Uint16(b[n-2:])), Tail[int16](b))
		require.Equal(t, binary.BigEndian.Uint32(b[n-4:]), Tail[uint32](b))
		require.Equal(t, int32(binary.BigEndian.Uint32(b[n-4:])), Tail[int32](b))
		require.Equal(t, binary.BigEndian.Uint64(b[n-8:]), Tail[uint64](b))
		require.Equal(t, int64(binary.BigEndian.Uint64(b[n-8:])), Tail[int64](b))

		head := append([]byte{}, b[:n-8]...)
		PutTail(b, int64(v))
		require.Equal(t, int64(v), Tail[int64](b))
		require.Equal(t, v, Tail[uint64](b))
		require.Equal(t, head, b[:n-8])

		mid := append([]byte{}, b[:n-4]...)
		PutTail(b, uint32(v))
		require.Equal(t, uint32(v), Tail[uint32](b))
		require.Equal(t, int32(v), Tail[int32](b))
		require.Equal(t, mid, b[:n-4])

		mid = append([]byte{}, b[:n-2]...)
		PutTail(b, int16(v))
		require.Equal(t, int16(v), Tail[int16](b))
		require.Equal(t, uint16(v), Tail[uint16](b))
		require.Equal(t, mid, b[:n-2])

		mid = append([]byte{}, b[:n-1]...)
		PutTail(b, uint8(v))
		require.Equal(t, uint8(v), Tail[uint8](b))
		require.Equal(t, int8(v), Tail[int8](b))
		require.Equal(t, mid, b[:n-1])
	})
}

// go test -run '^$' -fuzz '^FuzzSignedToBytes$' -fuzztime=10s ./core/ops
func FuzzSignedToBytes(f *testing.F) {
	f.Add([]byte{0x80}, true, uint8(1))
	f.Add([]byte{0x7f}, false, uint8(1))
	f.Add([]byte{0x80}, false, uint8(1))
	f.Add(make([]byte, 40), true, uint8(32))
	f.Fuzz(func(t *testing.T, raw []byte, neg bool, size uint8) {
		if len(raw) > 80 {
			raw = raw[:80]
		}
		n := int(size % 70)
		x := new(big.Int).SetBytes(raw)
		if neg {
			x.Neg(x)
		}
		before := new(big.Int).Set(x)
		out := SignedToBytes(x, n)
		require.Zero(t, before.Cmp(x))
		fits := false
		if n > 0 {
			half := new(big.Int).Lsh(big.NewInt(1), uint(n*8-1))
			fits = x.Cmp(new(big.Int).Neg(half)) >= 0 && x.Cmp(half) < 0
		}
		if !fits {
			require.Nil(t, out)
			return
		}
		require.Len(t, out, n)
		require.Zero(t, x.Cmp(SignedFromBytes(out)))
		require.Equal(t, x.Sign() < 0, out[0]&0x80 != 0)
	})
}

// go test -run '^$' -fuzz '^FuzzAllBytesEqual$' -fuzztime=10s ./core/ops
func FuzzAllBytesEqual(f *testing.F) {
	f.Add([]byte{}, byte(0))
	f.Add([]byte{0, 0, 0}, byte(0))
	f.Add([]byte{0xff, 0xfe}, byte(0xff))
	f.Fuzz(func(t *testing.T, b []byte, v byte) {
		want := true
		for _, c := range b {
			if c != v {
				want = false
			}
		}
		require.Equal(t, want, AllBytesEqual(b, v))
	})
}

// go test -run '^$' -fuzz '^FuzzPow2$' -fuzztime=10s ./core/ops
func FuzzPow2(f *testing.F) {
	f.Add(uint16(0))
	f.Add(uint16(255))
	f.Add(uint16(256))
	f.Fuzz(func(t *testing.T, n uint16) {
		got := Pow2(uint(n))
		require.Equal(t, int(n)+1, got.BitLen())
		require.Equal(t, uint(n), got.TrailingZeroBits())
		require.True(t, IsUint(got, uint(n)+1))
		require.False(t, IsUint(got, uint(n)))
	})
}

// go test -run '^$' -fuzz '^FuzzMaxUint$' -fuzztime=10s ./core/ops
func FuzzMaxUint(f *testing.F) {
	f.Add(uint16(0))
	f.Add(uint16(1))
	f.Add(uint16(255))
	f.Add(uint16(256))
	f.Fuzz(func(t *testing.T, n uint16) {
		got := MaxUint(uint(n))
		require.Equal(t, int(n), got.BitLen())
		require.GreaterOrEqual(t, got.Sign(), 0)
		require.True(t, IsUint(got, uint(n)))
		require.False(t, IsUint(new(big.Int).Add(got, big.NewInt(1)), uint(n)))
		require.Zero(t, Pow2(uint(n)).Cmp(new(big.Int).Add(got, big.NewInt(1))))
		for i := 0; i < int(n); i++ {
			require.Equal(t, uint(1), got.Bit(i))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPad$' -fuzztime=10s ./core/ops
func FuzzPad(f *testing.F) {
	f.Add([]byte{}, uint8(0))
	f.Add([]byte{1, 2}, uint8(32))
	f.Add([]byte{0xff, 0xff, 0xff}, uint8(2))
	f.Fuzz(func(t *testing.T, b []byte, n uint8) {
		size := int(n)
		if len(b) > size {
			require.Panics(t, func() { PadLeft(b, size) })
			require.Panics(t, func() { PadRight(b, size) })
			return
		}
		left := PadLeft(b, size)
		right := PadRight(b, size)
		require.Len(t, left, size)
		require.Len(t, right, size)
		require.True(t, bytes.Equal(b, left[size-len(b):]))
		require.True(t, bytes.Equal(b, right[:len(b)]))
		require.True(t, AllBytesEqual(left[:size-len(b)], 0))
		require.True(t, AllBytesEqual(right[len(b):], 0))
		require.Zero(t, new(big.Int).SetBytes(left).Cmp(new(big.Int).SetBytes(b)))
	})
}

// go test -run '^$' -fuzz '^FuzzBigOps$' -fuzztime=10s ./core/ops
func FuzzBigOps(f *testing.F) {
	f.Add([]byte{}, false, []byte{}, false, uint8(0))
	f.Add([]byte{0x01}, true, []byte{0x02}, false, uint8(1))
	f.Add(bytes.Repeat([]byte{0xff}, 32), false, bytes.Repeat([]byte{0xff}, 33), true, uint8(2))
	f.Fuzz(func(t *testing.T, ab []byte, an bool, bb []byte, bn bool, nils uint8) {
		var a, b *big.Int
		x, y := new(big.Int).SetBytes(ab), new(big.Int).SetBytes(bb)
		if an {
			x.Neg(x)
		}
		if bn {
			y.Neg(y)
		}
		if nils&1 == 0 {
			a = new(big.Int).Set(x)
		} else {
			x.SetInt64(0)
		}
		if nils&2 == 0 {
			b = new(big.Int).Set(y)
		} else {
			y.SetInt64(0)
		}
		c := x.Cmp(y)
		require.Equal(t, c > 0, BigGt(a, b))
		require.Equal(t, c < 0, BigLt(a, b))
		require.Equal(t, c >= 0, BigGte(a, b))
		require.Equal(t, c <= 0, BigLte(a, b))
		require.Equal(t, c == 0, BigEq(a, b))
		require.Equal(t, x.Sign() == 0, BigIsZero(a))
		require.Equal(t, x.Sign() > 0, BigIsPositive(a))
		if a == nil {
			require.Nil(t, BigCopy(a))
			require.Zero(t, BigOrZero(a).Sign())
		} else {
			c := BigCopy(a)
			require.NotSame(t, a, c)
			require.Zero(t, c.Cmp(a))
			c.Add(c, big.NewInt(1))
			require.Zero(t, a.Cmp(x))
			require.Same(t, a, BigOrZero(a))
		}
		require.Zero(t, BigAdd(a, b).Cmp(new(big.Int).Add(x, y)))
		require.Zero(t, BigSub(a, b).Cmp(new(big.Int).Sub(x, y)))
		require.Zero(t, BigMul(a, b).Cmp(new(big.Int).Mul(x, y)))
		if y.Sign() == 0 {
			require.Panics(t, func() { BigQuo(a, b) })
			return
		}
		require.Zero(t, BigQuo(a, b).Cmp(new(big.Int).Quo(x, y)))
		if a != nil {
			require.Zero(t, a.Cmp(x))
		}
		if b != nil {
			require.Zero(t, b.Cmp(y))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMulDiv$' -fuzztime=10s ./core/ops
func FuzzMulDiv(f *testing.F) {
	f.Add(uint64(21000), uint64(150), uint64(100), false)
	f.Add(^uint64(0), uint64(101), uint64(100), true)
	f.Add(uint64(0), uint64(0), uint64(0), false)
	f.Fuzz(func(t *testing.T, a, b, d uint64, neg bool) {
		if d == 0 {
			require.Panics(t, func() { MulDivUint64(a, b, d) })
			require.Panics(t, func() { BigMulDiv(new(big.Int).SetUint64(a), b, d) })
			return
		}
		e := new(big.Int).Mul(new(big.Int).SetUint64(a), new(big.Int).SetUint64(b))
		e.Quo(e, new(big.Int).SetUint64(d))
		q, ok := MulDivUint64(a, b, d)
		require.Equal(t, e.IsUint64(), ok)
		if ok {
			require.Equal(t, e.Uint64(), q)
		}
		x := new(big.Int).SetUint64(a)
		if neg {
			x.Neg(x)
			e.Neg(e)
		}
		require.Zero(t, BigMulDiv(x, b, d).Cmp(e))
	})
}

// go test -run '^$' -fuzz '^FuzzIsPow2$' -fuzztime=10s ./core/ops
func FuzzIsPow2(f *testing.F) {
	f.Add(uint64(0))
	f.Add(uint64(1))
	f.Add(uint64(1) << 63)
	f.Add(^uint64(0))
	f.Fuzz(func(t *testing.T, x uint64) {
		require.Equal(t, bits.OnesCount64(x) == 1, IsPow2(x))
		require.Equal(t, int64(x) > 0 && bits.OnesCount64(x) == 1, IsPow2(int64(x)))
		require.Equal(t, bits.OnesCount32(uint32(x)) == 1, IsPow2(uint32(x)))
		require.Equal(t, int32(x) > 0 && bits.OnesCount32(uint32(x)) == 1, IsPow2(int32(x)))
	})
}

// go test -run '^$' -fuzz '^FuzzAppend$' -fuzztime=10s ./core/ops
func FuzzAppend(f *testing.F) {
	f.Add([]byte{}, uint64(0))
	f.Add([]byte{0xaa}, ^uint64(0))
	f.Add([]byte{1, 2, 3}, uint64(1)<<63)
	f.Fuzz(func(t *testing.T, prefix []byte, v uint64) {
		before := bytes.Clone(prefix)
		r := Append(bytes.Clone(prefix), uint16(v))
		require.Equal(t, binary.BigEndian.AppendUint16(bytes.Clone(prefix), uint16(v)), r)
		require.Equal(t, uint16(v), Tail[uint16](r))
		r = Append(bytes.Clone(prefix), int32(v))
		require.Equal(t, binary.BigEndian.AppendUint32(bytes.Clone(prefix), uint32(v)), r)
		require.Equal(t, int32(v), Tail[int32](r))
		r = Append(bytes.Clone(prefix), v)
		require.Equal(t, binary.BigEndian.AppendUint64(bytes.Clone(prefix), v), r)
		require.Equal(t, v, Tail[uint64](r))
		require.Equal(t, before, prefix)
	})
}

// go test -run '^$' -fuzz '^FuzzASCII$' -fuzztime=10s ./core/ops
func FuzzASCII(f *testing.F) {
	f.Add(byte('0'))
	f.Add(byte('f'))
	f.Add(byte('G'))
	f.Add(byte(0xff))
	f.Fuzz(func(t *testing.T, c byte) {
		require.Equal(t, strings.IndexByte("0123456789", c) >= 0, IsDigit(c))
		require.Equal(t, strings.IndexByte("abcdefghijklmnopqrstuvwxyz", c) >= 0, IsLower(c))
		require.Equal(t, strings.IndexByte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", c) >= 0, IsAlpha(c))
		require.Equal(t, strings.IndexByte("0123456789abcdefABCDEF", c) >= 0, IsHexDigit(c))
		require.Equal(t, strings.IndexByte("ABCDEFGHIJKLMNOPQRSTUVWXYZ", c) >= 0, IsUpper(c))
		require.Equal(t, strings.IndexByte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ", c) >= 0, IsAlnum(c))
	})
}

// go test -run '^$' -fuzz '^FuzzASCIIStrings$' -fuzztime=10s ./core/ops
func FuzzASCIIStrings(f *testing.F) {
	f.Add("")
	f.Add("0123")
	f.Add("d8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	f.Add("abcXYZ")
	f.Add("é1")
	f.Fuzz(func(t *testing.T, s string) {
		require.Equal(t, s != "" && strings.Trim(s, "0123456789") == "", IsDigits(s))
		lower := strings.ContainsFunc(s, func(r rune) bool { return r >= 'a' && r <= 'z' })
		upper := strings.ContainsFunc(s, func(r rune) bool { return r >= 'A' && r <= 'Z' })
		require.Equal(t, lower && upper, HasMixedCase(s))
	})
}

// go test -run '^$' -fuzz '^FuzzMulDivUint256$' -fuzztime=10s ./core/ops
func FuzzMulDivUint256(f *testing.F) {
	f.Add([]byte{7}, []byte{3}, []byte{2}, uint8(0))
	f.Add([]byte{0xff}, []byte{0xff}, []byte{0}, uint8(1))
	f.Add(bytes.Repeat([]byte{0xff}, 32), []byte{1}, []byte{2}, uint8(2))
	f.Add(bytes.Repeat([]byte{0xff}, 33), []byte{1}, []byte{1}, uint8(0))
	f.Add([]byte{6}, []byte{1}, []byte{4}, uint8(255))
	f.Fuzz(func(t *testing.T, ab, bb, db []byte, rb uint8) {
		a, b, d := new(big.Int).SetBytes(ab), new(big.Int).SetBytes(bb), new(big.Int).SetBytes(db)
		r := Rounding(rb)
		v, ok := MulDivUint256(a, b, d, r)
		n := new(big.Int).Mul(a, b)
		if r == RoundHalfUp {
			n.Add(n, new(big.Int).Rsh(d, 1))
		}
		valid := r <= RoundHalfUp && a.BitLen() <= 256 && b.BitLen() <= 256 && d.BitLen() <= 256 && d.Sign() != 0 && n.BitLen() <= 256
		require.Equal(t, valid, ok)
		if !ok {
			require.Nil(t, v)
			return
		}
		require.True(t, IsUint(v, 256))
		lo := new(big.Int).Mul(v, d)
		hi := new(big.Int).Add(lo, d)
		switch r {
		case RoundDown, RoundHalfUp:
			require.LessOrEqual(t, lo.Cmp(n), 0)
			require.Positive(t, hi.Cmp(n))
		case RoundUp:
			require.GreaterOrEqual(t, lo.Cmp(n), 0)
			require.Negative(t, new(big.Int).Sub(lo, d).Cmp(n))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzPow10$' -fuzztime=10s ./core/ops
func FuzzPow10(f *testing.F) {
	f.Add(uint16(0))
	f.Add(uint16(18))
	f.Add(uint16(77))
	f.Fuzz(func(t *testing.T, n uint16) {
		v := Pow10(uint(n % 2000))
		require.Equal(t, "1"+strings.Repeat("0", int(n%2000)), v.String())
	})
}

// go test -run '^$' -fuzz '^FuzzUnitsRoundTrip$' -fuzztime=10s ./core/ops
func FuzzUnitsRoundTrip(f *testing.F) {
	f.Add([]byte{}, uint8(0), false)
	f.Add([]byte{0x01}, uint8(18), true)
	f.Add(MaxUint(256).Bytes(), uint8(255), false)
	f.Add([]byte{0x12, 0xc4, 0xb0}, uint8(6), true)
	f.Fuzz(func(t *testing.T, b []byte, d uint8, neg bool) {
		if len(b) > 32 {
			b = b[:32]
		}
		x := new(big.Int).SetBytes(b)
		short, err := FormatUnits(x, d)
		require.NoError(t, err)
		fixed, err := FormatUnitsFixed(x, d)
		require.NoError(t, err)
		back, err := ParseUnits(short, d)
		require.NoError(t, err, "%s d=%d", short, d)
		require.Zero(t, x.Cmp(back))
		back, err = ParseUnits(fixed, d)
		require.NoError(t, err, "%s d=%d", fixed, d)
		require.Zero(t, x.Cmp(back))
		r, err := ToRat(x, d)
		require.NoError(t, err)
		require.Zero(t, r.Cmp(new(big.Rat).SetFrac(x, Pow10(uint(d)))))
		if neg && x.Sign() != 0 {
			n := new(big.Int).Neg(x)
			nshort, err := FormatUnits(n, d)
			require.NoError(t, err)
			require.Equal(t, "-"+short, nshort)
			nfixed, err := FormatUnitsFixed(n, d)
			require.NoError(t, err)
			require.Equal(t, "-"+fixed, nfixed)
			_, err = ParseUnits(nshort, d)
			require.ErrorIs(t, err, ErrUnitsSyntax)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzParseUnits$' -fuzztime=10s ./core/ops
func FuzzParseUnits(f *testing.F) {
	f.Add("1.23", uint8(6))
	f.Add("01", uint8(0))
	f.Add("1.0", uint8(0))
	f.Add("1e9", uint8(18))
	f.Add("0.000000000000000001", uint8(18))
	f.Add("115792089237316195423570985008687907853269984665640564039457584007913129639936", uint8(0))
	f.Add("115792089237316195423570985008687907853269984665640564039457.584007913129639935", uint8(18))
	grammar := regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)
	limit := new(big.Rat).SetInt(Pow2(256))
	f.Fuzz(func(t *testing.T, s string, d uint8) {
		x, err := ParseUnits(s, d)
		_, frac, _ := strings.Cut(s, ".")
		switch {
		case len(s) > 334:
			require.ErrorIs(t, err, ErrUnitsRange, "%q", s)
		case !grammar.MatchString(s):
			require.ErrorIs(t, err, ErrUnitsSyntax, "%q", s)
		case len(frac) > int(d):
			require.ErrorIs(t, err, ErrUnitsPrecision, "%q d=%d", s, d)
		default:
			r, ok := new(big.Rat).SetString(s)
			require.True(t, ok, "%q", s)
			r.Mul(r, new(big.Rat).SetInt(Pow10(uint(d))))
			require.True(t, r.IsInt())
			if r.Cmp(limit) >= 0 {
				require.ErrorIs(t, err, ErrUnitsRange, "%q d=%d", s, d)
				break
			}
			require.NoError(t, err, "%q d=%d", s, d)
			require.Zero(t, r.Num().Cmp(x), "%q d=%d", s, d)
			fixed, err := FormatUnitsFixed(x, d)
			require.NoError(t, err)
			back, err := ParseUnits(fixed, d)
			require.NoError(t, err)
			require.Zero(t, x.Cmp(back))
			return
		}
		require.Nil(t, x)
	})
}

// go test -run '^$' -fuzz '^FuzzFormatUnits$' -fuzztime=10s ./core/ops
func FuzzFormatUnits(f *testing.F) {
	f.Add([]byte{}, uint8(0), false)
	f.Add([]byte{0x05}, uint8(2), true)
	f.Add(MaxUint(256).Bytes(), uint8(18), false)
	f.Add(Pow2(300).Bytes(), uint8(255), true)
	f.Fuzz(func(t *testing.T, b []byte, d uint8, neg bool) {
		if len(b) > 64 {
			b = b[:64]
		}
		x := new(big.Int).SetBytes(b)
		if neg {
			x.Neg(x)
		}
		orig := new(big.Int).Set(x)
		r := new(big.Rat).SetFrac(x, Pow10(uint(d)))
		fixed, err := FormatUnitsFixed(x, d)
		require.NoError(t, err)
		require.Equal(t, r.FloatString(int(d)), fixed)
		short, err := FormatUnits(x, d)
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(fixed, short))
		require.False(t, strings.HasSuffix(short, "."))
		if strings.Contains(short, ".") {
			require.False(t, strings.HasSuffix(short, "0"), short)
		}
		parsed, ok := new(big.Rat).SetString(short)
		require.True(t, ok, short)
		require.Zero(t, parsed.Cmp(r), short)
		got, err := ToRat(x, d)
		require.NoError(t, err)
		require.Zero(t, got.Cmp(r))
		require.Zero(t, orig.Cmp(x))
		if x.Sign() < 0 || !IsUint(x, 256) {
			_, err = ParseUnits(short, d)
			require.Error(t, err)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzRescale$' -fuzztime=10s ./core/ops
func FuzzRescale(f *testing.F) {
	f.Add([]byte{0x0f}, uint8(1), uint8(0), uint8(2), true)
	f.Add([]byte{}, uint8(255), uint8(0), uint8(0), false)
	f.Add(MaxUint(256).Bytes(), uint8(0), uint8(255), uint8(1), false)
	f.Fuzz(func(t *testing.T, b []byte, from, to, mode uint8, neg bool) {
		if len(b) > 64 {
			b = b[:64]
		}
		x := new(big.Int).SetBytes(b)
		if neg {
			x.Neg(x)
		}
		orig := new(big.Int).Set(x)
		r := Rounding(mode % 4)
		exact := new(big.Rat).SetFrac(new(big.Int).Mul(x, Pow10(uint(to))), Pow10(uint(from)))

		got, err := Rescale(x, from, to, r)
		if r > RoundHalfUp {
			require.ErrorIs(t, err, ErrUnknownRounding)
			require.Nil(t, got)
		} else {
			require.NoError(t, err)
			diff := new(big.Rat).Sub(exact, new(big.Rat).SetInt(got))
			absDiff := new(big.Rat).Abs(diff)
			require.True(t, absDiff.Cmp(big.NewRat(1, 1)) < 0)
			if exact.IsInt() {
				require.Zero(t, exact.Num().Cmp(got))
			}
			switch r {
			case RoundDown:
				require.True(t, new(big.Rat).Abs(new(big.Rat).SetInt(got)).Cmp(new(big.Rat).Abs(exact)) <= 0)
			case RoundUp:
				require.True(t, new(big.Rat).Abs(new(big.Rat).SetInt(got)).Cmp(new(big.Rat).Abs(exact)) >= 0)
			case RoundHalfUp:
				require.True(t, absDiff.Cmp(big.NewRat(1, 2)) <= 0)
				if absDiff.Cmp(big.NewRat(1, 2)) == 0 {
					require.True(t, new(big.Rat).Abs(new(big.Rat).SetInt(got)).Cmp(new(big.Rat).Abs(exact)) > 0)
				}
			}
			if got.Sign() != 0 {
				require.Equal(t, x.Sign(), got.Sign())
			}
		}

		ex, err := RescaleExact(x, from, to)
		if exact.IsInt() {
			require.NoError(t, err)
			require.Zero(t, exact.Num().Cmp(ex))
			back, err := RescaleExact(ex, to, from)
			require.NoError(t, err)
			require.Zero(t, x.Cmp(back))
		} else {
			require.ErrorIs(t, err, ErrInexactRescale)
			require.Nil(t, ex)
		}
		require.Zero(t, orig.Cmp(x))
	})
}

// go test -run '^$' -fuzz '^FuzzBigFromInteger$' -fuzztime=10s ./core/ops
func FuzzBigFromInteger(f *testing.F) {
	f.Add(uint64(0), int64(0))
	f.Add(^uint64(0), int64(-1<<63))
	f.Add(uint64(1<<63), int64(1<<63-1))
	f.Fuzz(func(t *testing.T, u uint64, i int64) {
		require.Equal(t, strconv.FormatUint(u, 10), BigFromUint(u).String())
		require.Equal(t, strconv.FormatUint(uint64(uint32(u)), 10), BigFromUint(uint32(u)).String())
		require.Equal(t, strconv.FormatUint(uint64(uint16(u)), 10), BigFromUint(uint16(u)).String())
		require.Equal(t, strconv.FormatUint(uint64(uint8(u)), 10), BigFromUint(uint8(u)).String())
		require.Equal(t, strconv.FormatInt(i, 10), BigFromInt(i).String())
		require.Equal(t, strconv.FormatInt(int64(int32(i)), 10), BigFromInt(int32(i)).String())
		require.Equal(t, strconv.FormatInt(int64(int8(i)), 10), BigFromInt(int8(i)).String())
		require.True(t, BigFromUint(u).IsUint64())
		require.Equal(t, u, BigFromUint(u).Uint64())
		require.Equal(t, i, BigFromInt(i).Int64())
	})
}

// go test -run '^$' -fuzz '^FuzzChunk$' -fuzztime=10s ./core/ops
func FuzzChunk(f *testing.F) {
	f.Add([]byte{}, 0)
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7}, 3)
	f.Add([]byte{1}, -5)
	f.Fuzz(func(t *testing.T, items []byte, size int) {
		chunks := Chunk(items, size)
		if len(items) == 0 {
			require.Nil(t, chunks)
			return
		}
		var joined []byte
		for i, c := range chunks {
			require.NotEmpty(t, c)
			require.Equal(t, len(c), cap(c))
			if size > 0 {
				require.LessOrEqual(t, len(c), size)
				if i < len(chunks)-1 {
					require.Len(t, c, size)
				}
			}
			joined = append(joined, c...)
		}
		require.Equal(t, items, joined)
		if size <= 0 || len(items) <= size {
			require.Len(t, chunks, 1)
		} else {
			require.Len(t, chunks, (len(items)+size-1)/size)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzIsHexInteger$' -fuzztime=10s ./core/ops
func FuzzIsHexInteger(f *testing.F) {
	for _, s := range []string{"", "0x", "0x0", "-0x0", "0x1b4", "0X1", "0xff", "-0x80", "0x80", "0xffffffffffffffff", "0x10000000000000000", "-0x8000000000000000", "0x0000ffffffffffffffff", "0x0x1", "1b4", "--0x1"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_, err := encoding.Hex.DecodeUint64(s)
		require.Equal(t, err == nil && strings.HasPrefix(s, "0x"), IsHexUint[uint64](s), "%q", s)
		require.Equal(t, regexp.MustCompile(`^0x[0-9a-fA-F]+$`).MatchString(s), IsHexString(s), "%q", s)
		for _, n := range []int{0, 1, 20, 32, len(s)/2 - 1} {
			require.Equal(t, n > 0 && len(s) == 2+2*n && regexp.MustCompile(`^0x[0-9a-fA-F]+$`).MatchString(s), IsHexBytes(s, n), "%q %d", s, n)
		}

		body, neg := strings.CutPrefix(s, "-")
		digits, prefixed := strings.CutPrefix(body, "0x")
		well := prefixed && len(digits) > 0
		for i := range len(digits) {
			well = well && IsHexDigit(digits[i])
		}
		var v *big.Int
		if well {
			v, _ = new(big.Int).SetString(digits, 16)
			if neg {
				v.Neg(v)
			}
		}
		for _, bits := range []uint{8, 16, 32, 64} {
			inUint := well && !neg && IsUint(v, bits)
			inInt := well && IsInt(v, bits)
			switch bits {
			case 8:
				require.Equal(t, inUint, IsHexUint[uint8](s), "%q", s)
				require.Equal(t, inInt, IsHexInt[int8](s), "%q", s)
			case 16:
				require.Equal(t, inUint, IsHexUint[uint16](s), "%q", s)
				require.Equal(t, inInt, IsHexInt[int16](s), "%q", s)
			case 32:
				require.Equal(t, inUint, IsHexUint[uint32](s), "%q", s)
				require.Equal(t, inInt, IsHexInt[int32](s), "%q", s)
			case 64:
				require.Equal(t, inUint, IsHexUint[uint64](s), "%q", s)
				require.Equal(t, inInt, IsHexInt[int64](s), "%q", s)
			}
		}
	})
}

// go test -run '^$' -fuzz '^FuzzMulDivFull$' -fuzztime=10s ./core/ops
func FuzzMulDivFull(f *testing.F) {
	f.Add([]byte{7}, []byte{3}, []byte{2}, uint8(0))
	f.Add([]byte{0xff}, []byte{0xff}, []byte{0}, uint8(1))
	f.Add(bytes.Repeat([]byte{0xff}, 32), bytes.Repeat([]byte{0xff}, 32), bytes.Repeat([]byte{0xff}, 32), uint8(1))
	f.Add(bytes.Repeat([]byte{0xff}, 33), []byte{1}, []byte{1}, uint8(0))
	f.Add([]byte{6}, []byte{1}, []byte{4}, uint8(255))
	f.Fuzz(func(t *testing.T, ab, bb, db []byte, rb uint8) {
		a, b, d := new(big.Int).SetBytes(ab), new(big.Int).SetBytes(bb), new(big.Int).SetBytes(db)
		r := Rounding(rb)
		v, ok := MulDivFull(a, b, d, r)
		valid := r <= RoundHalfUp && a.BitLen() <= 256 && b.BitLen() <= 256 && d.BitLen() <= 256 && d.Sign() != 0
		var want *big.Int
		if valid {
			n := new(big.Int).Mul(a, b)
			switch r {
			case RoundUp:
				n.Add(n, new(big.Int).Sub(d, big.NewInt(1)))
			case RoundHalfUp:
				n.Add(n, new(big.Int).Rsh(d, 1))
			}
			want = n.Div(n, d)
			valid = want.BitLen() <= 256
		}
		require.Equal(t, valid, ok)
		if !ok {
			require.Nil(t, v)
			return
		}
		require.Zero(t, want.Cmp(v))
		if w, ok2 := MulDivUint256(a, b, d, r); ok2 {
			require.Zero(t, w.Cmp(v))
		}
	})
}

// go test -run '^$' -fuzz '^FuzzBigMin$' -fuzztime=10s ./core/ops
func FuzzBigMin(f *testing.F) {
	f.Add([]byte{7}, false, []byte{2}, true)
	f.Add([]byte{}, false, []byte{}, false)
	f.Fuzz(func(t *testing.T, ab []byte, an bool, bb []byte, bn bool) {
		a, b := new(big.Int).SetBytes(ab), new(big.Int).SetBytes(bb)
		if an {
			a.Neg(a)
		}
		if bn {
			b.Neg(b)
		}
		v := BigMin(a, b)
		require.LessOrEqual(t, v.Cmp(a), 0)
		require.LessOrEqual(t, v.Cmp(b), 0)
		require.True(t, v.Cmp(a) == 0 || v.Cmp(b) == 0)
		require.NotSame(t, a, v)
		require.NotSame(t, b, v)
	})
}

// go test -run '^$' -fuzz '^FuzzBigEqInt$' -fuzztime=10s ./core/ops
func FuzzBigEqInt(f *testing.F) {
	f.Add([]byte{}, false, uint64(0), int64(0))
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, true, ^uint64(0), int64(-1))
	f.Add([]byte{1, 0, 0, 0, 0, 0, 0, 0, 2}, false, uint64(2), int64(2))
	f.Fuzz(func(t *testing.T, mag []byte, neg bool, u uint64, i int64) {
		x := new(big.Int).SetBytes(mag)
		if neg {
			x.Neg(x)
		}
		require.Equal(t, x.Cmp(new(big.Int).SetUint64(u)) == 0, BigEqInt(x, u))
		require.Equal(t, x.Cmp(big.NewInt(i)) == 0, BigEqInt(x, i))
		require.Equal(t, x.Cmp(big.NewInt(int64(int8(i)))) == 0, BigEqInt(x, int8(i)))
		require.Equal(t, x.Cmp(new(big.Int).SetUint64(uint64(uint32(u)))) == 0, BigEqInt(x, uint32(u)))
		require.Equal(t, x.Cmp(big.NewInt(int64(int(i)))) == 0, BigEqInt(x, int(i)))
	})
}
