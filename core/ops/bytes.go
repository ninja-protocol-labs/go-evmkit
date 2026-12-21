package ops

import (
	"encoding/binary"
	"math/big"
	"unsafe"
)

// Uint64FromBytes reads b as a big-endian unsigned integer and reports whether it fits in uint64.
func Uint64FromBytes(b []byte) (uint64, bool) {
	for len(b) > 8 {
		if b[0] != 0 {
			return 0, false
		}
		b = b[1:]
	}
	var v uint64
	for _, c := range b {
		v = v<<8 | uint64(c)
	}
	return v, true
}

// IntFromBytes reads b as a big-endian unsigned integer and reports whether it is at most max.
func IntFromBytes(b []byte, max int) (int, bool) {
	v, ok := Uint64FromBytes(b)
	if !ok || max < 0 || v > uint64(max) {
		return 0, false
	}
	return int(v), true
}

// SignedFromBytes reads b as a big-endian two's complement integer,
// v - 2^(8*len(b)) when the top bit is set and v otherwise.
func SignedFromBytes(b []byte) *big.Int {
	x := new(big.Int).SetBytes(b)
	if len(b) > 0 && b[0]&0x80 != 0 {
		x.Sub(x, Pow2(uint(len(b))*8))
	}
	return x
}

// SignedToBytes writes x as n big-endian bytes, 2^(8n) + x when x is negative,
// or returns nil when x is outside the signed 8n-bit range.
func SignedToBytes(x *big.Int, n int) []byte {
	if x == nil || n <= 0 || !IsInt(x, uint(n)*8) {
		return nil
	}
	if x.Sign() >= 0 {
		return x.FillBytes(make([]byte, n))
	}
	return new(big.Int).Add(Pow2(uint(n)*8), x).FillBytes(make([]byte, n))
}

// AllBytesEqual reports whether every byte of b is v,
// comparing 8 bytes at a time against v repeated in a uint64.
func AllBytesEqual(b []byte, v byte) bool {
	p := uint64(v) * 0x0101010101010101
	for len(b) >= 8 {
		if binary.LittleEndian.Uint64(b) != p {
			return false
		}
		b = b[8:]
	}
	for _, x := range b {
		if x != v {
			return false
		}
	}
	return true
}

// FixedInt is the fixed-width integer types Tail, PutTail, Append and IsPow2 handle.
type FixedInt interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// Tail reads the last sizeof(T) bytes of b as a big-endian T, so Tail[int16] of a 32-byte word is its low 2 bytes.
// It panics when len(b) < sizeof(T), and does not check that the dropped high bytes are zero or a sign extension.
func Tail[T FixedInt](b []byte) T {
	var v uint64
	for _, c := range b[len(b)-int(unsafe.Sizeof(T(0))):] {
		v = v<<8 | uint64(c)
	}
	return T(v)
}

// PutTail writes v big-endian into the last sizeof(T) bytes of b and leaves the rest of b unchanged.
// It panics when len(b) < sizeof(T), and does not sign-extend a negative v into the rest of b.
func PutTail[T FixedInt](b []byte, v T) {
	u := uint64(v)
	for i := len(b) - 1; i >= len(b)-int(unsafe.Sizeof(v)); i-- {
		b[i] = byte(u)
		u >>= 8
	}
}

// Append appends v big-endian in sizeof(T) bytes to b.
func Append[T FixedInt](b []byte, v T) []byte {
	u := uint64(v)
	for i := int(unsafe.Sizeof(v)) - 1; i >= 0; i-- {
		b = append(b, byte(u>>(8*i)))
	}
	return b
}

// PadLeft returns a new n-byte slice with b right-aligned after zeros.
// It panics if b is longer than n.
func PadLeft(b []byte, n int) []byte {
	if len(b) > n {
		panic("ops: PadLeft input longer than n")
	}
	out := make([]byte, n)
	copy(out[n-len(b):], b)
	return out
}

// PadRight returns a new n-byte slice with b left-aligned before zeros.
// It panics if b is longer than n.
func PadRight(b []byte, n int) []byte {
	if len(b) > n {
		panic("ops: PadRight input longer than n")
	}
	out := make([]byte, n)
	copy(out, b)
	return out
}
