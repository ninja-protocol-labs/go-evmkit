package ops

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUint64FromBytes(t *testing.T) {
	cases := []struct {
		b    []byte
		want uint64
		ok   bool
	}{
		{nil, 0, true},
		{[]byte{0x01, 0x02}, 0x0102, true},
		{[]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, ^uint64(0), true},
		{append(make([]byte, 24), 0x80, 0, 0, 0, 0, 0, 0, 1), uint64(1)<<63 | 1, true},
		{append([]byte{1}, make([]byte, 8)...), 0, false},
		{append(append(make([]byte, 23), 1), make([]byte, 8)...), 0, false},
	}
	for _, tc := range cases {
		got, ok := Uint64FromBytes(tc.b)
		require.Equal(t, tc.ok, ok, "%x", tc.b)
		require.Equal(t, tc.want, got, "%x", tc.b)
	}
}

func TestIntFromBytes(t *testing.T) {
	cases := []struct {
		b    []byte
		max  int
		want int
		ok   bool
	}{
		{nil, 0, 0, true},
		{[]byte{0x20}, 32, 32, true},
		{[]byte{0x21}, 32, 0, false},
		{[]byte{0x00}, -1, 0, false},
		{append(make([]byte, 31), 0x40), 64, 64, true},
		{append([]byte{1}, make([]byte, 31)...), int(^uint(0) >> 1), 0, false},
	}
	for _, tc := range cases {
		got, ok := IntFromBytes(tc.b, tc.max)
		require.Equal(t, tc.ok, ok, "%x <= %d", tc.b, tc.max)
		require.Equal(t, tc.want, got, "%x <= %d", tc.b, tc.max)
	}
}

func TestSignedFromBytes(t *testing.T) {
	cases := []struct {
		b    []byte
		want string
	}{
		{nil, "0"},
		{[]byte{0x00}, "0"},
		{[]byte{0x7f}, "127"},
		{[]byte{0x80}, "-128"},
		{[]byte{0xff}, "-1"},
		{[]byte{0x7f, 0xff, 0xff}, "8388607"},
		{[]byte{0x80, 0x00, 0x00}, "-8388608"},
		{[]byte{0xff, 0xff, 0xc4}, "-60"},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, SignedFromBytes(tc.b).String(), "%x", tc.b)
	}
}

func TestSignedToBytes(t *testing.T) {
	cases := []struct {
		x    *big.Int
		n    int
		want string
	}{
		{big.NewInt(0), 1, "00"},
		{big.NewInt(127), 1, "7f"},
		{big.NewInt(-128), 1, "80"},
		{big.NewInt(-1), 4, "ffffffff"},
		{big.NewInt(-60), 3, "ffffc4"},
		{big.NewInt(1), 32, "0000000000000000000000000000000000000000000000000000000000000001"},
		{big.NewInt(-2), 32, "fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe"},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, fmt.Sprintf("%x", SignedToBytes(tc.x, tc.n)), "%v in %d bytes", tc.x, tc.n)
	}
	require.Nil(t, SignedToBytes(big.NewInt(128), 1))
	require.Nil(t, SignedToBytes(big.NewInt(-129), 1))
	require.Nil(t, SignedToBytes(nil, 32))
	require.Nil(t, SignedToBytes(big.NewInt(0), 0))
}

func TestAllBytesEqual(t *testing.T) {
	require.True(t, AllBytesEqual(nil, 0xff))
	require.True(t, AllBytesEqual([]byte{0, 0, 0}, 0))
	require.True(t, AllBytesEqual([]byte{0xff, 0xff}, 0xff))
	require.False(t, AllBytesEqual([]byte{0, 0, 1}, 0))
	require.False(t, AllBytesEqual([]byte{0xff, 0xfe}, 0xff))
}

func TestTail(t *testing.T) {
	word := make([]byte, 32)
	for i := range word {
		word[i] = byte(i)
	}
	require.Equal(t, uint8(0x1f), Tail[uint8](word))
	require.Equal(t, uint16(0x1e1f), Tail[uint16](word))
	require.Equal(t, uint32(0x1c1d1e1f), Tail[uint32](word))
	require.Equal(t, uint64(0x18191a1b1c1d1e1f), Tail[uint64](word))

	neg := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x80}
	require.Equal(t, int8(-128), Tail[int8](neg))
	require.Equal(t, int16(-128), Tail[int16](neg))
	require.Equal(t, int32(-128), Tail[int32](neg))
	require.Equal(t, int64(-128), Tail[int64](neg))
	require.Panics(t, func() { Tail[uint32]([]byte{1, 2, 3}) })
}

func TestPutTail(t *testing.T) {
	word := make([]byte, 32)
	PutTail(word, uint64(0x0102030405060708))
	require.Equal(t, append(make([]byte, 24), 1, 2, 3, 4, 5, 6, 7, 8), word)

	word = make([]byte, 4)
	PutTail(word, int16(-2))
	require.Equal(t, []byte{0, 0, 0xff, 0xfe}, word)

	word = []byte{9, 9, 9}
	PutTail(word, uint8(7))
	require.Equal(t, []byte{9, 9, 7}, word)
	require.Panics(t, func() { PutTail(make([]byte, 7), uint64(1)) })
}

func TestUint64FromBytesEveryLengthAndPosition(t *testing.T) {
	for n := 0; n <= 40; n++ {
		ones := make([]byte, n)
		for i := range ones {
			ones[i] = 0xff
		}
		got, ok := Uint64FromBytes(ones)
		require.Equal(t, n <= 8, ok, "%d bytes of 0xff", n)
		if ok {
			require.Equal(t, new(big.Int).SetBytes(ones).Uint64(), got, "%d bytes of 0xff", n)
		} else {
			require.Equal(t, uint64(0), got)
		}

		for p := range n {
			b := make([]byte, n)
			b[p] = 0x01
			got, ok := Uint64FromBytes(b)
			require.Equal(t, n-p <= 8, ok, "byte %d of %d", p, n)
			if ok {
				require.Equal(t, uint64(1)<<(8*(n-1-p)), got, "byte %d of %d", p, n)
			}
			require.Equal(t, byte(0x01), b[p])
		}
	}
}

func TestIntFromBytesEdges(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	values := []uint64{0, 1, 31, 32, 33, 0xff, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, uint64(1)<<63 - 1, uint64(1) << 63, ^uint64(0)}
	for _, v := range values {
		word := new(big.Int).SetUint64(v).FillBytes(make([]byte, 32))
		limits := []int{-1, 0, 1, 32, maxInt}
		if v <= uint64(maxInt) {
			limits = append(limits, int(v))
			if v > 0 {
				limits = append(limits, int(v)-1)
			}
			if v < uint64(maxInt) {
				limits = append(limits, int(v)+1)
			}
		}
		for _, limit := range limits {
			got, ok := IntFromBytes(word, limit)
			want := limit >= 0 && v <= uint64(limit)
			require.Equal(t, want, ok, "%d <= %d", v, limit)
			if ok {
				require.Equal(t, int(v), got)
			} else {
				require.Equal(t, 0, got)
			}
		}
	}
	over := append([]byte{1}, make([]byte, 32)...)
	_, ok := IntFromBytes(over, maxInt)
	require.False(t, ok)
}

func TestSignedExhaustiveOneAndTwoBytes(t *testing.T) {
	for v := range 256 {
		b := []byte{byte(v)}
		x := SignedFromBytes(b)
		require.Equal(t, int64(int8(v)), x.Int64(), "%x", b)
		require.Equal(t, b, SignedToBytes(x, 1), "%x", b)
	}
	for v := range 65536 {
		b := []byte{byte(v >> 8), byte(v)}
		x := SignedFromBytes(b)
		require.Equal(t, int64(int16(v)), x.Int64(), "%x", b)
		require.Equal(t, b, SignedToBytes(x, 2), "%x", b)
		require.Equal(t, append([]byte{0}, b...), SignedToBytes(big.NewInt(int64(uint16(v))), 3), "%x", b)
	}
}

func TestSignedEveryWidth(t *testing.T) {
	for n := 1; n <= 64; n++ {
		half := new(big.Int).Lsh(big.NewInt(1), uint(n*8-1))
		minV := new(big.Int).Neg(half)
		maxV := new(big.Int).Sub(half, big.NewInt(1))
		for _, x := range []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(-1), minV, maxV} {
			out := SignedToBytes(x, n)
			require.Len(t, out, n, "%v in %d bytes", x, n)
			require.Zero(t, x.Cmp(SignedFromBytes(out)), "%v in %d bytes", x, n)
		}
		require.Nil(t, SignedToBytes(half, n), "max+1 in %d bytes", n)
		require.Nil(t, SignedToBytes(new(big.Int).Sub(minV, big.NewInt(1)), n), "min-1 in %d bytes", n)

		ones := make([]byte, n)
		for i := range ones {
			ones[i] = 0xff
		}
		require.Equal(t, "-1", SignedFromBytes(ones).String(), "%d bytes of 0xff", n)
		top := make([]byte, n)
		top[0] = 0x80
		require.Zero(t, minV.Cmp(SignedFromBytes(top)), "0x80 then zeros in %d bytes", n)
		low := make([]byte, n)
		low[0] = 0x7f
		for i := 1; i < n; i++ {
			low[i] = 0xff
		}
		require.Zero(t, maxV.Cmp(SignedFromBytes(low)), "0x7f then 0xff in %d bytes", n)
	}
}

func TestSignedDoNotModifyInput(t *testing.T) {
	x := big.NewInt(-5)
	out := SignedToBytes(x, 4)
	require.Equal(t, "-5", x.String())
	out[0] = 0
	require.Equal(t, "-5", x.String())

	b := []byte{0xff, 0xfb}
	y := SignedFromBytes(b)
	y.SetInt64(9)
	require.Equal(t, []byte{0xff, 0xfb}, b)
}

func TestAllBytesEqualEveryPosition(t *testing.T) {
	for _, v := range []byte{0x00, 0xff, 0x5a} {
		for n := 0; n <= 64; n++ {
			b := make([]byte, n)
			for i := range b {
				b[i] = v
			}
			require.True(t, AllBytesEqual(b, v), "%d bytes of %x", n, v)
			require.Equal(t, n == 0, AllBytesEqual(b, v^1), "%d bytes of %x against %x", n, v, v^1)
			for p := range n {
				b[p] = v ^ 0x80
				require.False(t, AllBytesEqual(b, v), "byte %d of %d", p, n)
				b[p] = v
			}
		}
	}
}

func TestTailEveryType(t *testing.T) {
	for n := 8; n <= 40; n++ {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i*37 + 11)
		}
		require.Equal(t, b[n-1], Tail[uint8](b), "len %d", n)
		require.Equal(t, int8(b[n-1]), Tail[int8](b), "len %d", n)
		require.Equal(t, binary.BigEndian.Uint16(b[n-2:]), Tail[uint16](b), "len %d", n)
		require.Equal(t, int16(binary.BigEndian.Uint16(b[n-2:])), Tail[int16](b), "len %d", n)
		require.Equal(t, binary.BigEndian.Uint32(b[n-4:]), Tail[uint32](b), "len %d", n)
		require.Equal(t, int32(binary.BigEndian.Uint32(b[n-4:])), Tail[int32](b), "len %d", n)
		require.Equal(t, binary.BigEndian.Uint64(b[n-8:]), Tail[uint64](b), "len %d", n)
		require.Equal(t, int64(binary.BigEndian.Uint64(b[n-8:])), Tail[int64](b), "len %d", n)
	}
	require.Panics(t, func() { Tail[uint8]([]byte{}) })
	require.Panics(t, func() { Tail[int16]([]byte{1}) })
	require.Panics(t, func() { Tail[int32]([]byte{1, 2, 3}) })
	require.Panics(t, func() { Tail[int64](make([]byte, 7)) })
}

func TestPutTailEveryType(t *testing.T) {
	for n := 8; n <= 40; n++ {
		base := make([]byte, n)
		for i := range base {
			base[i] = byte(i*37 + 11)
		}

		b := append([]byte{}, base...)
		PutTail(b, uint8(0xa5))
		require.Equal(t, base[:n-1], b[:n-1])
		require.Equal(t, byte(0xa5), b[n-1])

		b = append([]byte{}, base...)
		PutTail(b, int8(-2))
		require.Equal(t, base[:n-1], b[:n-1])
		require.Equal(t, byte(0xfe), b[n-1])

		b = append([]byte{}, base...)
		PutTail(b, uint16(0xbeef))
		require.Equal(t, base[:n-2], b[:n-2])
		require.Equal(t, uint16(0xbeef), binary.BigEndian.Uint16(b[n-2:]))

		b = append([]byte{}, base...)
		PutTail(b, int16(-300))
		require.Equal(t, base[:n-2], b[:n-2])
		require.Equal(t, int16(-300), int16(binary.BigEndian.Uint16(b[n-2:])))

		b = append([]byte{}, base...)
		PutTail(b, uint32(0xdeadbeef))
		require.Equal(t, base[:n-4], b[:n-4])
		require.Equal(t, uint32(0xdeadbeef), binary.BigEndian.Uint32(b[n-4:]))

		b = append([]byte{}, base...)
		PutTail(b, int32(-70000))
		require.Equal(t, base[:n-4], b[:n-4])
		require.Equal(t, int32(-70000), int32(binary.BigEndian.Uint32(b[n-4:])))

		b = append([]byte{}, base...)
		PutTail(b, uint64(0x0123456789abcdef))
		require.Equal(t, base[:n-8], b[:n-8])
		require.Equal(t, uint64(0x0123456789abcdef), binary.BigEndian.Uint64(b[n-8:]))

		b = append([]byte{}, base...)
		PutTail(b, int64(-1)<<40)
		require.Equal(t, base[:n-8], b[:n-8])
		require.Equal(t, int64(-1)<<40, int64(binary.BigEndian.Uint64(b[n-8:])))
	}
	require.Panics(t, func() { PutTail([]byte{}, uint8(1)) })
	require.Panics(t, func() { PutTail([]byte{1}, int16(1)) })
	require.Panics(t, func() { PutTail([]byte{1, 2, 3}, int32(1)) })
	require.Panics(t, func() { PutTail(make([]byte, 7), int64(1)) })
}

func TestTailPutTailExhaustive16Bit(t *testing.T) {
	word := make([]byte, 32)
	for v := range 65536 {
		PutTail(word, uint16(v))
		require.Equal(t, uint16(v), Tail[uint16](word))
		require.Equal(t, int16(v), Tail[int16](word))
		require.Equal(t, uint8(v), Tail[uint8](word))
		require.True(t, AllBytesEqual(word[:30], 0))

		PutTail(word, int16(v))
		require.Equal(t, int16(v), Tail[int16](word))
		require.Equal(t, int8(v), Tail[int8](word))
	}
}

func TestPadLeft(t *testing.T) {
	require.Equal(t, []byte{0, 0, 0, 1, 2}, PadLeft([]byte{1, 2}, 5))
	require.Equal(t, []byte{1, 2}, PadLeft([]byte{1, 2}, 2))
	require.Equal(t, []byte{0, 0, 0}, PadLeft(nil, 3))
	require.Equal(t, []byte{}, PadLeft(nil, 0))
	require.Panics(t, func() { PadLeft([]byte{1, 2, 3}, 2) })
	require.Panics(t, func() { PadLeft([]byte{1}, 0) })
}

func TestPadRight(t *testing.T) {
	require.Equal(t, []byte{1, 2, 0, 0, 0}, PadRight([]byte{1, 2}, 5))
	require.Equal(t, []byte{1, 2}, PadRight([]byte{1, 2}, 2))
	require.Equal(t, []byte{0, 0, 0}, PadRight(nil, 3))
	require.Equal(t, []byte{}, PadRight(nil, 0))
	require.Panics(t, func() { PadRight([]byte{1, 2, 3}, 2) })
	require.Panics(t, func() { PadRight([]byte{1}, 0) })
}

func TestPadDoesNotAliasInput(t *testing.T) {
	b := []byte{1, 2, 3}
	left := PadLeft(b, 3)
	right := PadRight(b, 3)
	b[0] = 0xff
	require.Equal(t, []byte{1, 2, 3}, left)
	require.Equal(t, []byte{1, 2, 3}, right)
}

func TestPadEveryLength(t *testing.T) {
	for n := 0; n <= 64; n++ {
		for l := 0; l <= n; l++ {
			b := make([]byte, l)
			for i := range b {
				b[i] = byte(i + 1)
			}
			left := PadLeft(b, n)
			right := PadRight(b, n)
			require.Len(t, left, n)
			require.Len(t, right, n)
			require.Equal(t, b, left[n-l:])
			require.Equal(t, b, right[:l])
			require.Equal(t, make([]byte, n-l), left[:n-l])
			require.Equal(t, make([]byte, n-l), right[l:])
		}
	}
}

func TestBytesZeroAllocs(t *testing.T) {
	word := make([]byte, 32)
	word[31] = 0x7f
	long := make([]byte, 1024)
	for name, f := range map[string]func(){
		"Uint64FromBytes": func() { _, _ = Uint64FromBytes(word) },
		"IntFromBytes":    func() { _, _ = IntFromBytes(word, 1<<20) },
		"AllBytesEqual":   func() { _ = AllBytesEqual(long, 0) },
		"Tail[uint8]":     func() { _ = Tail[uint8](word) },
		"Tail[int16]":     func() { _ = Tail[int16](word) },
		"Tail[uint32]":    func() { _ = Tail[uint32](word) },
		"Tail[int64]":     func() { _ = Tail[int64](word) },
		"PutTail[uint16]": func() { PutTail(word, uint16(0x7f)) },
		"PutTail[int32]":  func() { PutTail(word, int32(0x7f)) },
		"PutTail[uint64]": func() { PutTail(word, uint64(0x7f)) },
		"Append[uint16]":  func() { _ = Append(word[:0], uint16(0x7f)) },
		"Append[int64]":   func() { _ = Append(word[:0], int64(-1)) },
	} {
		require.Zero(t, testing.AllocsPerRun(100, f), name)
	}
}

func TestAppend(t *testing.T) {
	require.Equal(t, []byte{0x12, 0x34}, Append(nil, uint16(0x1234)))
	require.Equal(t, []byte{0xaa, 0x12, 0x34}, Append([]byte{0xaa}, uint16(0x1234)))
	require.Equal(t, []byte{0xff}, Append(nil, int8(-1)))
	require.Equal(t, []byte{0x80, 0x00}, Append(nil, int16(-1<<15)))
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, Append(nil, uint32(0xdeadbeef)))
	require.Equal(t, []byte{0xff, 0xff, 0xff, 0xfe}, Append(nil, int32(-2)))
	require.Equal(t, []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}, Append(nil, uint64(0x0102030405060708)))
	require.Equal(t, []byte{0x80, 0, 0, 0, 0, 0, 0, 0}, Append(nil, int64(-1<<63)))

	b := make([]byte, 2, 16)
	b[0], b[1] = 0xaa, 0xbb
	r := Append(b, uint32(1))
	require.Equal(t, []byte{0xaa, 0xbb, 0, 0, 0, 1}, r)
	require.Equal(t, []byte{0xaa, 0xbb}, b)
}

func TestAppendMatchesBinary(t *testing.T) {
	for _, v := range []uint64{0, 1, 0xff, 0x100, 0xffff, 0x10000, 0xffffffff, 0x100000000, ^uint64(0), uint64(1) << 63} {
		require.Equal(t, binary.BigEndian.AppendUint16(nil, uint16(v)), Append(nil, uint16(v)), "%#x", v)
		require.Equal(t, binary.BigEndian.AppendUint32(nil, uint32(v)), Append(nil, uint32(v)), "%#x", v)
		require.Equal(t, binary.BigEndian.AppendUint64(nil, v), Append(nil, v), "%#x", v)
		require.Equal(t, binary.BigEndian.AppendUint64(nil, v), Append(nil, int64(v)), "%#x", v)
		require.Equal(t, []byte{byte(v)}, Append(nil, uint8(v)), "%#x", v)
	}
}

func TestAppendRoundTripsTail(t *testing.T) {
	for v := range 1 << 16 {
		require.Equal(t, uint16(v), Tail[uint16](Append([]byte{0x99}, uint16(v))))
		require.Equal(t, int16(v), Tail[int16](Append(nil, int16(v))))
	}
}

func TestTailPanicsOnShortInput(t *testing.T) {
	require.Panics(t, func() { Tail[uint32]([]byte{1, 2, 3}) })
	require.Panics(t, func() { PutTail[uint64](make([]byte, 7), 1) })
	require.NotPanics(t, func() { Tail[uint32]([]byte{1, 2, 3, 4}) })

	b := []byte{0xaa, 0, 0}
	PutTail[int16](b, -1)
	require.Equal(t, []byte{0xaa, 0xff, 0xff}, b)
}
