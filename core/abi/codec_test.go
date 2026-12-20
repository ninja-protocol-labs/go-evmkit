package abi

import (
	"bytes"
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestEncodeBool(t *testing.T) {
	b, err := encodeValue(Bool, true)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	require.Equal(t, want, b)

	b, err = encodeValue(Bool, false)
	require.NoError(t, err)
	require.Equal(t, make([]byte, 32), b)

	_, err = encodeValue(Bool, "true")
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeAddress(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)

	b, err := encodeValue(Address, addr)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("000000000000000000000000833e1d0b8bc979d49d57b65dcf18364694b16d52")
	require.NoError(t, err)
	require.Equal(t, want, b)

	_, err = encodeValue(Address, "0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeAddressNilRejected(t *testing.T) {
	var addr *types.Address
	_, err := encodeValue(Address, addr)
	require.ErrorIs(t, err, ErrNilAddress)
}

func TestEncodeUintNative(t *testing.T) {
	tests := []struct {
		typ  Type
		v    any
		want string
	}{
		{Uint8, uint8(255), "00000000000000000000000000000000000000000000000000000000000000ff"},
		{Uint16, uint16(0x1234), "0000000000000000000000000000000000000000000000000000000000001234"},
		{Uint32, uint32(0xdeadbeef), "00000000000000000000000000000000000000000000000000000000deadbeef"},
		{Uint64, uint64(0x0123456789abcdef), "0000000000000000000000000000000000000000000000000123456789abcdef"},
	}
	for _, tt := range tests {
		got, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		want, err := encoding.Hex.Decode(tt.want)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}

func TestEncodeUint256BigInt(t *testing.T) {
	n, ok := new(big.Int).SetString("1000000000000000000", 10)
	require.True(t, ok)

	got, err := encodeValue(Uint256, n)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("0000000000000000000000000000000000000000000000000de0b6b3a7640000")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeUintRejectsWrongGoType(t *testing.T) {
	_, err := encodeValue(Uint8, uint16(1))
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeUintRejectsNilBigInt(t *testing.T) {
	var x *big.Int
	_, err := encodeValue(Uint256, x)
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeIntRejectsNilBigInt(t *testing.T) {
	var x *big.Int
	_, err := encodeValue(Int256, x)
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeUintBigIntNegativeRejected(t *testing.T) {
	_, err := encodeValue(Uint256, big.NewInt(-1))
	require.ErrorIs(t, err, ErrIntegerOutOfRange)
}

func TestEncodeUintBigIntOverflowRejected(t *testing.T) {
	overflow := new(big.Int).Lsh(big.NewInt(1), 128)
	_, err := encodeValue(Uint128, overflow)
	require.ErrorIs(t, err, ErrIntegerOutOfRange)

	maxValid := new(big.Int).Sub(overflow, big.NewInt(1))
	_, err = encodeValue(Uint128, maxValid)
	require.NoError(t, err)
}

func TestEncodeIntNativePositive(t *testing.T) {
	got, err := encodeValue(Int32, int32(42))
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("000000000000000000000000000000000000000000000000000000000000002a")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeIntNativeNegativeOne(t *testing.T) {
	got, err := encodeValue(Int8, int8(-1))
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeIntNegativeTwo(t *testing.T) {
	got, err := encodeValue(Int64, int64(-2))
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffe")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeInt256BigIntNegative(t *testing.T) {
	n := big.NewInt(-1000000000000000000)
	got, err := encodeValue(Int256, n)
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("fffffffffffffffffffffffffffffffffffffffffffffffff21f494c589c0000")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeIntBigIntRangeRejected(t *testing.T) {
	half := new(big.Int).Lsh(big.NewInt(1), 127)
	_, err := encodeValue(Int128, half)
	require.ErrorIs(t, err, ErrIntegerOutOfRange)

	maxValid := new(big.Int).Sub(half, big.NewInt(1))
	_, err = encodeValue(Int128, maxValid)
	require.NoError(t, err)

	minValid := new(big.Int).Neg(half)
	_, err = encodeValue(Int128, minValid)
	require.NoError(t, err)

	belowMin := new(big.Int).Sub(minValid, big.NewInt(1))
	_, err = encodeValue(Int128, belowMin)
	require.ErrorIs(t, err, ErrIntegerOutOfRange)
}

func TestEncodeFixedBytes(t *testing.T) {
	got, err := encodeValue(Bytes4, []byte{0xde, 0xad, 0xbe, 0xef})
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("deadbeef00000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	require.Equal(t, want, got)

	full := make([]byte, 32)
	for i := range full {
		full[i] = byte(i + 1)
	}
	got, err = encodeValue(Bytes32, full)
	require.NoError(t, err)
	require.Equal(t, full, got)
}

func TestEncodeFixedBytesWrongLength(t *testing.T) {
	_, err := encodeValue(Bytes4, []byte{0x01, 0x02})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEncodeFunction(t *testing.T) {
	fn := make([]byte, 24)
	for i := range fn {
		fn[i] = byte(i + 1)
	}
	got, err := encodeValue(FunctionType, fn)
	require.NoError(t, err)
	require.Equal(t, fn, got[:24])
	require.Equal(t, make([]byte, 8), got[24:])
}

func TestEncodeFunctionWrongLength(t *testing.T) {
	_, err := encodeValue(FunctionType, make([]byte, 20))
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEncodeValueRejectsDynamicKind(t *testing.T) {
	_, err := encodeValue(String, "hi")
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestEncodeUintOutOfRangeSizeRejected(t *testing.T) {
	_, err := encodeValue(Type{Kind: KindUint, Size: 264}, big.NewInt(1))
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestEncodeIntOutOfRangeSizeRejected(t *testing.T) {
	_, err := encodeValue(Type{Kind: KindInt, Size: 264}, big.NewInt(1))
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestBigIntWidthsOutsideRangeRejected(t *testing.T) {
	for _, size := range []int{0, 257, -8} {
		_, err := encodeUint(size, big.NewInt(1))
		require.ErrorIs(t, err, ErrUnsupportedKind, "size %d", size)
		_, err = encodeInt(size, big.NewInt(1))
		require.ErrorIs(t, err, ErrUnsupportedKind, "size %d", size)
		_, err = decodeUint(size, make([]byte, 32))
		require.ErrorIs(t, err, ErrUnsupportedKind, "size %d", size)
		_, err = decodeInt(size, make([]byte, 32))
		require.ErrorIs(t, err, ErrUnsupportedKind, "size %d", size)
	}
}

func TestBigIntSubWidthsEncode(t *testing.T) {
	for _, size := range []int{24, 40, 48, 56} {
		top := new(big.Int).Lsh(big.NewInt(1), uint(size))
		_, err := encodeUint(size, new(big.Int).Sub(top, big.NewInt(1)))
		require.NoError(t, err, "size %d", size)
		_, err = encodeUint(size, top)
		require.ErrorIs(t, err, ErrIntegerOutOfRange, "size %d", size)

		half := new(big.Int).Lsh(big.NewInt(1), uint(size-1))
		_, err = encodeInt(size, new(big.Int).Neg(half))
		require.NoError(t, err, "size %d", size)
		_, err = encodeInt(size, half)
		require.ErrorIs(t, err, ErrIntegerOutOfRange, "size %d", size)
	}
}

func TestEncodeUintNativeBoundaries(t *testing.T) {
	tests := []struct {
		typ Type
		v   any
	}{
		{Uint8, uint8(0)},
		{Uint8, uint8(math.MaxUint8)},
		{Uint16, uint16(0)},
		{Uint16, uint16(math.MaxUint16)},
		{Uint32, uint32(0)},
		{Uint32, uint32(math.MaxUint32)},
		{Uint64, uint64(0)},
		{Uint64, ^uint64(0)},
	}
	for _, tt := range tests {
		got, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		require.Len(t, got, 32)
	}
}

func TestEncodeIntNativeBoundaries(t *testing.T) {
	tests := []struct {
		typ  Type
		v    any
		want string
	}{
		{Int8, int8(0), "0000000000000000000000000000000000000000000000000000000000000000"},
		{Int8, int8(math.MaxInt8), "000000000000000000000000000000000000000000000000000000000000007f"},
		{Int8, int8(math.MinInt8), "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff80"},
		{Int16, int16(math.MaxInt16), "0000000000000000000000000000000000000000000000000000000000007fff"},
		{Int16, int16(math.MinInt16), "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8000"},
		{Int32, int32(math.MaxInt32), "000000000000000000000000000000000000000000000000000000007fffffff"},
		{Int32, int32(math.MinInt32), "ffffffffffffffffffffffffffffffffffffffffffffffffffffffff80000000"},
		{Int64, int64(math.MaxInt64), "0000000000000000000000000000000000000000000000007fffffffffffffff"},
		{Int64, int64(math.MinInt64), "ffffffffffffffffffffffffffffffffffffffffffffffff8000000000000000"},
	}
	for _, tt := range tests {
		got, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		want, err := encoding.Hex.Decode(tt.want)
		require.NoError(t, err)
		require.Equal(t, want, got)
	}
}

func TestEncodeUintBigIntBoundaries(t *testing.T) {
	for _, size := range []int{65, 72, 128, 255, 256} {
		uintMax := new(big.Int).Lsh(big.NewInt(1), uint(size))

		got, err := encodeValue(Type{Kind: KindUint, Size: size}, big.NewInt(0))
		require.NoError(t, err)
		require.Len(t, got, 32)

		maxValid := new(big.Int).Sub(uintMax, big.NewInt(1))
		got, err = encodeValue(Type{Kind: KindUint, Size: size}, maxValid)
		require.NoError(t, err)
		require.Len(t, got, 32)

		_, err = encodeValue(Type{Kind: KindUint, Size: size}, uintMax)
		require.ErrorIs(t, err, ErrIntegerOutOfRange)

		overMax := new(big.Int).Add(uintMax, big.NewInt(1))
		_, err = encodeValue(Type{Kind: KindUint, Size: size}, overMax)
		require.ErrorIs(t, err, ErrIntegerOutOfRange)
	}
}

func TestEncodeIntBigIntBoundaries(t *testing.T) {
	for _, size := range []int{65, 72, 128, 255, 256} {
		half := new(big.Int).Lsh(big.NewInt(1), uint(size-1))
		intMin := new(big.Int).Neg(half)
		intMax := new(big.Int).Sub(half, big.NewInt(1))

		got, err := encodeValue(Type{Kind: KindInt, Size: size}, big.NewInt(0))
		require.NoError(t, err)
		require.Len(t, got, 32)

		got, err = encodeValue(Type{Kind: KindInt, Size: size}, intMax)
		require.NoError(t, err)
		require.Len(t, got, 32)

		got, err = encodeValue(Type{Kind: KindInt, Size: size}, intMin)
		require.NoError(t, err)
		require.Len(t, got, 32)

		overMax := new(big.Int).Add(intMax, big.NewInt(1))
		_, err = encodeValue(Type{Kind: KindInt, Size: size}, overMax)
		require.ErrorIs(t, err, ErrIntegerOutOfRange)

		underMin := new(big.Int).Sub(intMin, big.NewInt(1))
		_, err = encodeValue(Type{Kind: KindInt, Size: size}, underMin)
		require.ErrorIs(t, err, ErrIntegerOutOfRange)
	}
}

func TestEncodeUintSize64RejectsBigInt(t *testing.T) {
	_, err := encodeValue(Uint64, big.NewInt(1))
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeIntSize64RejectsBigInt(t *testing.T) {
	_, err := encodeValue(Int64, big.NewInt(1))
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeUintSize72RejectsNativeUint64(t *testing.T) {
	_, err := encodeValue(Type{Kind: KindUint, Size: 72}, uint64(1))
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeAddressZeroValue(t *testing.T) {
	addr := types.NewAddressFromBytes(nil)
	got, err := encodeValue(Address, addr)
	require.NoError(t, err)
	require.Equal(t, make([]byte, 32), got)
}

func TestEncodeFixedBytesEmptyRejected(t *testing.T) {
	_, err := encodeValue(Bytes1, []byte{})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEncodeFixedBytesSingleByte(t *testing.T) {
	got, err := encodeValue(Bytes1, []byte{0xff})
	require.NoError(t, err)
	want, err := encoding.Hex.Decode("ff00000000000000000000000000000000000000000000000000000000000000")
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeFunctionEmptyRejected(t *testing.T) {
	_, err := encodeValue(FunctionType, []byte{})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestEncodeBoolWrongGoTypeVariants(t *testing.T) {
	for _, v := range []any{1, uint8(1), nil, []byte{1}} {
		_, err := encodeValue(Bool, v)
		require.ErrorIs(t, err, ErrInvalidGoType)
	}
}

func TestEncodeDynamicBytesEmpty(t *testing.T) {
	got, err := encodeDynamicBytes(Bytes, []byte{})
	require.NoError(t, err)
	require.Equal(t, make([]byte, 32), got)
}

func TestEncodeDynamicBytesExactBlock(t *testing.T) {
	data := make([]byte, 32)
	for i := range data {
		data[i] = byte(i + 1)
	}
	got, err := encodeDynamicBytes(Bytes, data)
	require.NoError(t, err)
	require.Len(t, got, 64)
	require.Equal(t, encodeUint64Word(32), got[:32])
	require.Equal(t, data, got[32:64])
}

func TestEncodeDynamicBytesPartialBlock(t *testing.T) {
	data := []byte{0xde, 0xad, 0xbe, 0xef}
	got, err := encodeDynamicBytes(Bytes, data)
	require.NoError(t, err)
	require.Len(t, got, 64)
	require.Equal(t, encodeUint64Word(4), got[:32])
	require.Equal(t, data, got[32:36])
	require.Equal(t, make([]byte, 28), got[36:64])
}

func TestEncodeDynamicBytesSpansTwoBlocks(t *testing.T) {
	data := make([]byte, 33)
	got, err := encodeDynamicBytes(Bytes, data)
	require.NoError(t, err)
	require.Len(t, got, 32+64)
	require.Equal(t, encodeUint64Word(33), got[:32])
}

func TestEncodeDynamicStringMatchesBytesEncoding(t *testing.T) {
	gotBytes, err := encodeDynamicBytes(Bytes, []byte("hello"))
	require.NoError(t, err)
	gotString, err := encodeDynamicBytes(String, "hello")
	require.NoError(t, err)
	require.Equal(t, gotBytes, gotString)
}

func TestEncodeDynamicBytesWrongGoType(t *testing.T) {
	_, err := encodeDynamicBytes(Bytes, "hello")
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeDynamicStringWrongGoType(t *testing.T) {
	_, err := encodeDynamicBytes(String, []byte("hello"))
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeDynamicBytesRejectsStaticKind(t *testing.T) {
	_, err := encodeDynamicBytes(Bool, true)
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestPackTupleAllStatic(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	got, err := packTuple(NewTypes(Address, Uint256), []any{addr, amount})
	require.NoError(t, err)

	wantAddr, err := encodeValue(Address, addr)
	require.NoError(t, err)
	wantAmount, err := encodeValue(Uint256, amount)
	require.NoError(t, err)
	want := append(append([]byte{}, wantAddr...), wantAmount...)
	require.Equal(t, want, got)
}

func TestPackTupleDynamicOffset(t *testing.T) {
	got, err := packTuple(NewTypes(Uint256, String), []any{big.NewInt(5), "hi"})
	require.NoError(t, err)
	require.Len(t, got, 128)

	wantHead0, err := encodeValue(Uint256, big.NewInt(5))
	require.NoError(t, err)
	wantTail, err := encodeDynamicBytes(String, "hi")
	require.NoError(t, err)
	wantHead1 := encodeUint64Word(64)

	want := append(append([]byte{}, wantHead0...), wantHead1...)
	want = append(want, wantTail...)
	require.Equal(t, want, got)
}

func TestPackTupleMultipleDynamicOffsets(t *testing.T) {
	got, err := packTuple(NewTypes(String, String), []any{"ab", "cdef"})
	require.NoError(t, err)

	tail0, err := encodeDynamicBytes(String, "ab")
	require.NoError(t, err)
	tail1, err := encodeDynamicBytes(String, "cdef")
	require.NoError(t, err)

	wantHead0 := encodeUint64Word(64)
	wantHead1 := encodeUint64Word(uint64(64 + len(tail0)))
	want := append(append([]byte{}, wantHead0...), wantHead1...)
	want = append(want, tail0...)
	want = append(want, tail1...)
	require.Equal(t, want, got)
}

func TestPackTupleArgCountMismatch(t *testing.T) {
	_, err := packTuple(NewTypes(Bool), []any{})
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestEncodeSliceStaticElements(t *testing.T) {
	got, err := encodeArg(Slice(Uint8), []uint8{1, 2, 3})
	require.NoError(t, err)

	w1, err := encodeValue(Uint8, uint8(1))
	require.NoError(t, err)
	w2, err := encodeValue(Uint8, uint8(2))
	require.NoError(t, err)
	w3, err := encodeValue(Uint8, uint8(3))
	require.NoError(t, err)

	want := append(append([]byte{}, encodeUint64Word(3)...), w1...)
	want = append(want, w2...)
	want = append(want, w3...)
	require.Equal(t, want, got)
}

func TestEncodeSliceOfBigInt(t *testing.T) {
	got, err := encodeArg(Slice(Uint256), []*big.Int{big.NewInt(1), big.NewInt(2)})
	require.NoError(t, err)
	require.Len(t, got, 32+64)
	require.Equal(t, encodeUint64Word(2), got[:32])
}

func TestEncodeSliceEmpty(t *testing.T) {
	got, err := encodeArg(Slice(Uint8), []uint8{})
	require.NoError(t, err)
	require.Equal(t, encodeUint64Word(0), got)
}

func TestEncodeSliceWrongGoType(t *testing.T) {
	_, err := encodeArg(Slice(Uint8), 5)
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeArrayFixed(t *testing.T) {
	typ, err := Array(Uint8, 3)
	require.NoError(t, err)

	got, err := encodeArg(typ, []uint8{1, 2, 3})
	require.NoError(t, err)

	w1, err := encodeValue(Uint8, uint8(1))
	require.NoError(t, err)
	w2, err := encodeValue(Uint8, uint8(2))
	require.NoError(t, err)
	w3, err := encodeValue(Uint8, uint8(3))
	require.NoError(t, err)
	want := append(append(append([]byte{}, w1...), w2...), w3...)
	require.Equal(t, want, got)
}

func TestEncodeArrayAcceptsNativeGoArray(t *testing.T) {
	typ, err := Array(Uint8, 3)
	require.NoError(t, err)

	got, err := encodeArg(typ, [3]uint8{1, 2, 3})
	require.NoError(t, err)
	require.Len(t, got, 96)
}

func TestEncodeArrayLengthMismatch(t *testing.T) {
	typ, err := Array(Uint8, 3)
	require.NoError(t, err)

	_, err = encodeArg(typ, []uint8{1, 2})
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestEncodeArrayWrongGoType(t *testing.T) {
	typ, err := Array(Uint8, 3)
	require.NoError(t, err)

	_, err = encodeArg(typ, 5)
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeArrayOfDynamicElements(t *testing.T) {
	typ, err := Array(String, 2)
	require.NoError(t, err)

	got, err := encodeArg(typ, []string{"a", "bb"})
	require.NoError(t, err)

	want, err := packTuple(NewTypes(String, String), []any{"a", "bb"})
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeTupleValue(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	typ := Tuple(Address, Uint256)
	got, err := encodeArg(typ, []any{addr, amount})
	require.NoError(t, err)

	want, err := packTuple(typ.Components, []any{addr, amount})
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeTupleValueWrongGoType(t *testing.T) {
	_, err := encodeArg(Tuple(Bool), 5)
	require.ErrorIs(t, err, ErrInvalidGoType)
}

func TestEncodeNestedDynamicTuple(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)

	inner := Tuple(Uint8, String)
	outer := Tuple(Address, Slice(inner))

	got, err := encodeArg(outer, []any{addr, []any{
		[]any{uint8(1), "hi"},
		[]any{uint8(2), "yo"},
	}})
	require.NoError(t, err)
	require.True(t, len(got)%32 == 0)

	wantAddr, err := encodeValue(Address, addr)
	require.NoError(t, err)
	require.Equal(t, wantAddr, got[:32])
}

func TestEncodeTupleDirectlyInsideTupleStatic(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)

	inner := Tuple(Uint8, Uint16)
	outer := Tuple(Address, inner)
	require.False(t, inner.IsDynamic())
	require.False(t, outer.IsDynamic())

	got, err := encodeArg(outer, []any{addr, []any{uint8(1), uint16(2)}})
	require.NoError(t, err)

	wantAddr, err := encodeValue(Address, addr)
	require.NoError(t, err)
	wantInner, err := packTuple(inner.Components, []any{uint8(1), uint16(2)})
	require.NoError(t, err)
	want := append(append([]byte{}, wantAddr...), wantInner...)
	require.Equal(t, want, got)
}

func TestEncodeTupleDirectlyInsideTupleDynamic(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)

	inner := Tuple(Address, String)
	outer := Tuple(Uint8, inner)
	require.True(t, inner.IsDynamic())
	require.True(t, outer.IsDynamic())

	got, err := encodeArg(outer, []any{uint8(5), []any{addr, "hi"}})
	require.NoError(t, err)

	wantHead0, err := encodeValue(Uint8, uint8(5))
	require.NoError(t, err)
	wantTail, err := packTuple(inner.Components, []any{addr, "hi"})
	require.NoError(t, err)
	wantHead1 := encodeUint64Word(64)

	want := append(append([]byte{}, wantHead0...), wantHead1...)
	want = append(want, wantTail...)
	require.Equal(t, want, got)
}

func TestEncodeTripleNestedTuple(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)

	innermost := Tuple(Address, String)
	middle := Tuple(Uint8, innermost)
	top := Tuple(Bool, middle)
	require.True(t, top.IsDynamic())

	got, err := encodeArg(top, []any{true, []any{uint8(5), []any{addr, "hi"}}})
	require.NoError(t, err)
	require.True(t, len(got)%32 == 0)

	wantBool, err := encodeValue(Bool, true)
	require.NoError(t, err)
	require.Equal(t, wantBool, got[:32])
}

func TestEncodeArrayOfArrayStatic(t *testing.T) {
	inner, err := Array(Uint8, 2)
	require.NoError(t, err)
	outer, err := Array(inner, 3)
	require.NoError(t, err)
	require.False(t, outer.IsDynamic())

	val := [][]uint8{{1, 2}, {3, 4}, {5, 6}}
	got, err := encodeArg(outer, val)
	require.NoError(t, err)

	var want []byte
	for _, row := range val {
		for _, b := range row {
			w, err := encodeValue(Uint8, b)
			require.NoError(t, err)
			want = append(want, w...)
		}
	}
	require.Equal(t, want, got)
	require.Len(t, got, 192)
}

func TestEncodeArrayOfArrayLengthMismatch(t *testing.T) {
	inner, err := Array(Uint8, 2)
	require.NoError(t, err)
	outer, err := Array(inner, 3)
	require.NoError(t, err)

	_, err = encodeArg(outer, [][]uint8{{1, 2}, {3, 4}})
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestEncodeArrayOfArrayInnerLengthMismatch(t *testing.T) {
	inner, err := Array(Uint8, 2)
	require.NoError(t, err)
	outer, err := Array(inner, 2)
	require.NoError(t, err)

	_, err = encodeArg(outer, [][]uint8{{1, 2, 3}, {4, 5}})
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestEncodeSliceOfSliceDynamic(t *testing.T) {
	inner := Slice(Uint8)
	outer := Slice(inner)
	require.True(t, outer.IsDynamic())

	val := [][]uint8{{1, 2, 3}, {4, 5}}
	got, err := encodeArg(outer, val)
	require.NoError(t, err)

	wantBody, err := packTuple(NewTypes(inner, inner), []any{val[0], val[1]})
	require.NoError(t, err)
	want := append(append([]byte{}, encodeUint64Word(2)...), wantBody...)
	require.Equal(t, want, got)
}

func TestEncodeSliceOfSliceEmptyOuter(t *testing.T) {
	outer := Slice(Slice(Uint8))
	got, err := encodeArg(outer, [][]uint8{})
	require.NoError(t, err)
	require.Equal(t, encodeUint64Word(0), got)
}

func TestEncodeSliceOfArray(t *testing.T) {
	elem, err := Array(Uint8, 2)
	require.NoError(t, err)
	require.False(t, elem.IsDynamic())
	outer := Slice(elem)

	val := [][]uint8{{1, 2}, {3, 4}, {5, 6}}
	got, err := encodeArg(outer, val)
	require.NoError(t, err)

	wantBody, err := packTuple(NewTypes(elem, elem, elem), []any{val[0], val[1], val[2]})
	require.NoError(t, err)
	want := append(append([]byte{}, encodeUint64Word(3)...), wantBody...)
	require.Equal(t, want, got)
}

func TestEncodeSliceOfArrayElementLengthMismatch(t *testing.T) {
	elem, err := Array(Uint8, 2)
	require.NoError(t, err)
	outer := Slice(elem)

	_, err = encodeArg(outer, [][]uint8{{1, 2}, {3}})
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestEncodeArrayOfSlice(t *testing.T) {
	elem := Slice(Uint8)
	require.True(t, elem.IsDynamic())
	outer, err := Array(elem, 2)
	require.NoError(t, err)
	require.True(t, outer.IsDynamic())

	val := [][]uint8{{1, 2, 3}, {4, 5}}
	got, err := encodeArg(outer, val)
	require.NoError(t, err)

	want, err := packTuple(NewTypes(elem, elem), []any{val[0], val[1]})
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestEncodeArrayOfSliceLengthMismatch(t *testing.T) {
	elem := Slice(Uint8)
	outer, err := Array(elem, 2)
	require.NoError(t, err)

	_, err = encodeArg(outer, [][]uint8{{1, 2, 3}})
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestEncodeSliceOfTupleOfSlice(t *testing.T) {
	inner := Tuple(Uint8, Slice(String))
	outer := Slice(inner)
	require.True(t, outer.IsDynamic())

	val := []any{
		[]any{uint8(1), []any{"a", "bb"}},
		[]any{uint8(2), []any{"ccc"}},
	}
	got, err := encodeArg(outer, val)
	require.NoError(t, err)

	want, err := packTuple(NewTypes(inner, inner), val)
	require.NoError(t, err)
	wantFull := append(append([]byte{}, encodeUint64Word(2)...), want...)
	require.Equal(t, wantFull, got)
}

func TestPackMatchesPackTuple(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	got, err := Pack(NewTypes(Address, Uint256), addr, amount)
	require.NoError(t, err)

	want, err := packTuple(NewTypes(Address, Uint256), []any{addr, amount})
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestPackNoArgs(t *testing.T) {
	got, err := Pack(NewTypes())
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestPackArgCountMismatch(t *testing.T) {
	_, err := Pack(NewTypes(Bool, Bool), true)
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestPackDynamicArgs(t *testing.T) {
	got, err := Pack(NewTypes(Uint256, String), big.NewInt(5), "hi")
	require.NoError(t, err)

	want, err := packTuple(NewTypes(Uint256, String), []any{big.NewInt(5), "hi"})
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestDecodeBool(t *testing.T) {
	word, err := encodeValue(Bool, true)
	require.NoError(t, err)
	got, err := decodeValue(Bool, word)
	require.NoError(t, err)
	require.Equal(t, true, got)

	word, err = encodeValue(Bool, false)
	require.NoError(t, err)
	got, err = decodeValue(Bool, word)
	require.NoError(t, err)
	require.Equal(t, false, got)
}

func TestDecodeAddress(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	word, err := encodeValue(Address, addr)
	require.NoError(t, err)

	got, err := decodeValue(Address, word)
	require.NoError(t, err)
	require.Equal(t, addr, got)
}

func TestDecodeFixedBytes(t *testing.T) {
	data := []byte{0xde, 0xad, 0xbe, 0xef}
	word, err := encodeValue(Bytes4, data)
	require.NoError(t, err)

	got, err := decodeValue(Bytes4, word)
	require.NoError(t, err)
	require.Equal(t, data, got)
}

func TestDecodeFunction(t *testing.T) {
	fnSel := make([]byte, 24)
	for i := range fnSel {
		fnSel[i] = byte(i + 1)
	}
	word, err := encodeValue(FunctionType, fnSel)
	require.NoError(t, err)

	got, err := decodeValue(FunctionType, word)
	require.NoError(t, err)
	require.Equal(t, fnSel, got)
}

func TestDecodeUintNativeRoundTrip(t *testing.T) {
	tests := []struct {
		typ Type
		v   any
	}{
		{Uint8, uint8(255)},
		{Uint16, uint16(0x1234)},
		{Uint32, uint32(0xdeadbeef)},
		{Uint64, uint64(0x0123456789abcdef)},
	}
	for _, tt := range tests {
		word, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		got, err := decodeValue(tt.typ, word)
		require.NoError(t, err)
		require.Equal(t, tt.v, got)
	}
}

func TestDecodeUintBigIntRoundTrip(t *testing.T) {
	n, ok := new(big.Int).SetString("1000000000000000000", 10)
	require.True(t, ok)
	word, err := encodeValue(Uint256, n)
	require.NoError(t, err)

	got, err := decodeValue(Uint256, word)
	require.NoError(t, err)
	require.Equal(t, 0, n.Cmp(got.(*big.Int)))
}

func TestDecodeIntNativeRoundTrip(t *testing.T) {
	tests := []struct {
		typ Type
		v   any
	}{
		{Int8, int8(-1)},
		{Int8, int8(math.MinInt8)},
		{Int16, int16(math.MinInt16)},
		{Int32, int32(math.MinInt32)},
		{Int64, int64(math.MinInt64)},
		{Int64, int64(math.MaxInt64)},
	}
	for _, tt := range tests {
		word, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		got, err := decodeValue(tt.typ, word)
		require.NoError(t, err)
		require.Equal(t, tt.v, got)
	}
}

func TestDecodeIntBigIntRoundTrip(t *testing.T) {
	n := big.NewInt(-1000000000000000000)
	word, err := encodeValue(Int256, n)
	require.NoError(t, err)

	got, err := decodeValue(Int256, word)
	require.NoError(t, err)
	require.Equal(t, 0, n.Cmp(got.(*big.Int)))
}

func TestDecodeIntBigIntPositiveRoundTrip(t *testing.T) {
	n := new(big.Int).Lsh(big.NewInt(1), 100)
	word, err := encodeValue(Uint128, n)
	require.NoError(t, err)

	got, err := decodeValue(Uint128, word)
	require.NoError(t, err)
	require.Equal(t, 0, n.Cmp(got.(*big.Int)))
}

func TestDecodeValueRejectsWrongWordLength(t *testing.T) {
	_, err := decodeValue(Bool, []byte{0x01})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestDecodeValueRejectsDynamicKind(t *testing.T) {
	word := make([]byte, 32)
	_, err := decodeValue(String, word)
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestDecodeUintBigIntOverflowRejected(t *testing.T) {
	word := make([]byte, 32)
	for i := range word {
		word[i] = 0xff
	}
	_, err := decodeValue(Uint128, word)
	require.ErrorIs(t, err, ErrIntegerOutOfRange)
}

func TestDecodeUintOutOfRangeSizeRejected(t *testing.T) {
	word := make([]byte, 32)
	_, err := decodeValue(Type{Kind: KindUint, Size: 264}, word)
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestDecodeIntOutOfRangeSizeRejected(t *testing.T) {
	word := make([]byte, 32)
	_, err := decodeValue(Type{Kind: KindInt, Size: 264}, word)
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func rawUintWord(n *big.Int) []byte {
	word := make([]byte, 32)
	b := n.Bytes()
	copy(word[32-len(b):], b)
	return word
}

func rawIntWord(n *big.Int) []byte {
	if n.Sign() >= 0 {
		return rawUintWord(n)
	}
	twos := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 256), n)
	word := make([]byte, 32)
	b := twos.Bytes()
	copy(word[32-len(b):], b)
	for i := 0; i < 32-len(b); i++ {
		word[i] = 0xff
	}
	return word
}

func TestDecodeUintNativeBoundaries(t *testing.T) {
	tests := []struct {
		typ Type
		v   any
	}{
		{Uint8, uint8(0)},
		{Uint8, uint8(math.MaxUint8)},
		{Uint16, uint16(0)},
		{Uint16, uint16(math.MaxUint16)},
		{Uint32, uint32(0)},
		{Uint32, uint32(math.MaxUint32)},
		{Uint64, uint64(0)},
		{Uint64, ^uint64(0)},
	}
	for _, tt := range tests {
		word, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		got, err := decodeValue(tt.typ, word)
		require.NoError(t, err)
		require.Equal(t, tt.v, got)
	}
}

func TestDecodeIntNativeBoundaries(t *testing.T) {
	tests := []struct {
		typ Type
		v   any
	}{
		{Int8, int8(0)},
		{Int8, int8(math.MaxInt8)},
		{Int8, int8(math.MinInt8)},
		{Int16, int16(math.MaxInt16)},
		{Int16, int16(math.MinInt16)},
		{Int32, int32(math.MaxInt32)},
		{Int32, int32(math.MinInt32)},
		{Int64, int64(math.MaxInt64)},
		{Int64, int64(math.MinInt64)},
	}
	for _, tt := range tests {
		word, err := encodeValue(tt.typ, tt.v)
		require.NoError(t, err)
		got, err := decodeValue(tt.typ, word)
		require.NoError(t, err)
		require.Equal(t, tt.v, got)
	}
}

func TestDecodeUintBigIntBoundaries(t *testing.T) {
	for _, size := range []int{65, 72, 128, 255, 256} {
		uintMax := new(big.Int).Lsh(big.NewInt(1), uint(size))

		got, err := decodeUint(size, rawUintWord(big.NewInt(0)))
		require.NoError(t, err)
		require.Zero(t, big.NewInt(0).Cmp(got.(*big.Int)))

		maxValid := new(big.Int).Sub(uintMax, big.NewInt(1))
		got, err = decodeUint(size, rawUintWord(maxValid))
		require.NoError(t, err)
		require.Zero(t, maxValid.Cmp(got.(*big.Int)))

		if size == 256 {
			continue
		}

		_, err = decodeUint(size, rawUintWord(uintMax))
		require.ErrorIs(t, err, ErrIntegerOutOfRange)

		overMax := new(big.Int).Add(uintMax, big.NewInt(1))
		_, err = decodeUint(size, rawUintWord(overMax))
		require.ErrorIs(t, err, ErrIntegerOutOfRange)
	}
}

func TestDecodeIntBigIntBoundaries(t *testing.T) {
	for _, size := range []int{65, 72, 128, 255, 256} {
		half := new(big.Int).Lsh(big.NewInt(1), uint(size-1))
		intMin := new(big.Int).Neg(half)
		intMax := new(big.Int).Sub(half, big.NewInt(1))

		got, err := decodeInt(size, rawIntWord(big.NewInt(0)))
		require.NoError(t, err)
		require.Zero(t, big.NewInt(0).Cmp(got.(*big.Int)))

		got, err = decodeInt(size, rawIntWord(intMax))
		require.NoError(t, err)
		require.Zero(t, intMax.Cmp(got.(*big.Int)))

		got, err = decodeInt(size, rawIntWord(intMin))
		require.NoError(t, err)
		require.Zero(t, intMin.Cmp(got.(*big.Int)))

		if size == 256 {
			continue
		}

		overMax := new(big.Int).Add(intMax, big.NewInt(1))
		_, err = decodeInt(size, rawIntWord(overMax))
		require.ErrorIs(t, err, ErrIntegerOutOfRange)

		underMin := new(big.Int).Sub(intMin, big.NewInt(1))
		_, err = decodeInt(size, rawIntWord(underMin))
		require.ErrorIs(t, err, ErrIntegerOutOfRange)
	}
}

func TestDecodeDynamicBytesRoundTrip(t *testing.T) {
	tests := [][]byte{
		{},
		{0x01},
		[]byte("hello"),
		make([]byte, 32),
		make([]byte, 33),
		make([]byte, 64),
	}
	for _, data := range tests {
		encoded, err := encodeDynamicBytes(Bytes, data)
		require.NoError(t, err)
		got, err := decodeDynamicBytes(Bytes, encoded)
		require.NoError(t, err)
		require.Equal(t, data, got)
	}
}

func TestDecodeDynamicStringRoundTrip(t *testing.T) {
	tests := []string{"", "hello", "the quick brown fox jumps over the lazy dog"}
	for _, s := range tests {
		encoded, err := encodeDynamicBytes(String, s)
		require.NoError(t, err)
		got, err := decodeDynamicBytes(String, encoded)
		require.NoError(t, err)
		require.Equal(t, s, got)
	}
}

func TestDecodeDynamicBytesRejectsStaticKind(t *testing.T) {
	encoded, err := encodeDynamicBytes(Bytes, []byte("x"))
	require.NoError(t, err)
	_, err = decodeDynamicBytes(Bool, encoded)
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestUnpackBytesTooShortRejected(t *testing.T) {
	_, err := unpackBytes(make([]byte, 16))
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestUnpackBytesEmptyRejected(t *testing.T) {
	_, err := unpackBytes(nil)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestUnpackBytesLengthExceedsAvailableDataRejected(t *testing.T) {
	data := make([]byte, 64)
	copy(data[:32], encodeUint64Word(1000))
	_, err := unpackBytes(data)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestUnpackBytesHugeLengthDoesNotPanic(t *testing.T) {
	data := make([]byte, 32)
	for i := range data {
		data[i] = 0xff
	}
	_, err := unpackBytes(data)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestUnpackBytesExactLength(t *testing.T) {
	data := make([]byte, 32+32)
	copy(data[:32], encodeUint64Word(32))
	for i := 32; i < 64; i++ {
		data[i] = byte(i)
	}
	got, err := unpackBytes(data)
	require.NoError(t, err)
	require.Equal(t, data[32:64], got)
}

func TestUnpackTupleAllStatic(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	data, err := packTuple(NewTypes(Address, Uint256), []any{addr, amount})
	require.NoError(t, err)

	got, err := unpackTuple(NewTypes(Address, Uint256), data)
	require.NoError(t, err)
	require.Equal(t, addr, got[0])
	require.Zero(t, amount.Cmp(got[1].(*big.Int)))
}

func TestUnpackTupleDynamicOffset(t *testing.T) {
	data, err := packTuple(NewTypes(Uint256, String), []any{big.NewInt(5), "hi"})
	require.NoError(t, err)

	got, err := unpackTuple(NewTypes(Uint256, String), data)
	require.NoError(t, err)
	require.Zero(t, big.NewInt(5).Cmp(got[0].(*big.Int)))
	require.Equal(t, "hi", got[1])
}

func TestUnpackTupleMultipleDynamicOffsets(t *testing.T) {
	data, err := packTuple(NewTypes(String, String), []any{"ab", "cdef"})
	require.NoError(t, err)

	got, err := unpackTuple(NewTypes(String, String), data)
	require.NoError(t, err)
	require.Equal(t, "ab", got[0])
	require.Equal(t, "cdef", got[1])
}

func TestUnpackSliceStaticElements(t *testing.T) {
	data, err := encodeArg(Slice(Uint8), []uint8{1, 2, 3})
	require.NoError(t, err)

	got, err := decodeDynamicValue(Slice(Uint8), data)
	require.NoError(t, err)
	require.Equal(t, []any{uint8(1), uint8(2), uint8(3)}, got)
}

func TestUnpackSliceOfBigInt(t *testing.T) {
	vals := []*big.Int{big.NewInt(1), big.NewInt(2)}
	data, err := encodeArg(Slice(Uint256), vals)
	require.NoError(t, err)

	got, err := decodeDynamicValue(Slice(Uint256), data)
	require.NoError(t, err)
	elems := got.([]any)
	require.Len(t, elems, 2)
	require.Zero(t, vals[0].Cmp(elems[0].(*big.Int)))
	require.Zero(t, vals[1].Cmp(elems[1].(*big.Int)))
}

func TestUnpackSliceEmpty(t *testing.T) {
	data, err := encodeArg(Slice(Uint8), []uint8{})
	require.NoError(t, err)

	got, err := decodeDynamicValue(Slice(Uint8), data)
	require.NoError(t, err)
	require.Equal(t, []any{}, got)
}

func TestUnpackArrayFixed(t *testing.T) {
	typ, err := Array(Uint8, 3)
	require.NoError(t, err)
	data, err := encodeArg(typ, []uint8{1, 2, 3})
	require.NoError(t, err)

	val, pos, err := decodeArg(typ, data, 0)
	require.NoError(t, err)
	require.Equal(t, len(data), pos)
	require.Equal(t, []any{uint8(1), uint8(2), uint8(3)}, val)
}

func TestUnpackArrayOfDynamicElements(t *testing.T) {
	typ, err := Array(String, 2)
	require.NoError(t, err)
	data, err := encodeArg(typ, []string{"a", "bb"})
	require.NoError(t, err)

	got, err := decodeDynamicValue(typ, data)
	require.NoError(t, err)
	require.Equal(t, []any{"a", "bb"}, got)
}

func TestUnpackTupleValue(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	typ := Tuple(Address, Uint256)
	data, err := encodeArg(typ, []any{addr, amount})
	require.NoError(t, err)

	got, err := decodeDynamicValue(typ, data)
	require.NoError(t, err)
	elems := got.([]any)
	require.Equal(t, addr, elems[0])
	require.Zero(t, amount.Cmp(elems[1].(*big.Int)))
}

func TestUnpackNestedDynamicTuple(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)

	inner := Tuple(Uint8, String)
	outer := Tuple(Address, Slice(inner))

	data, err := encodeArg(outer, []any{addr, []any{
		[]any{uint8(1), "hi"},
		[]any{uint8(2), "yo"},
	}})
	require.NoError(t, err)

	got, err := decodeDynamicValue(outer, data)
	require.NoError(t, err)
	elems := got.([]any)
	require.Equal(t, addr, elems[0])

	innerSlice := elems[1].([]any)
	require.Len(t, innerSlice, 2)
	require.Equal(t, []any{uint8(1), "hi"}, innerSlice[0])
	require.Equal(t, []any{uint8(2), "yo"}, innerSlice[1])
}

func TestUnpackArrayOfArray(t *testing.T) {
	inner, err := Array(Uint8, 2)
	require.NoError(t, err)
	outer, err := Array(inner, 3)
	require.NoError(t, err)

	val := [][]uint8{{1, 2}, {3, 4}, {5, 6}}
	data, err := encodeArg(outer, val)
	require.NoError(t, err)

	got, _, err := decodeArg(outer, data, 0)
	require.NoError(t, err)
	require.Equal(t, []any{
		[]any{uint8(1), uint8(2)},
		[]any{uint8(3), uint8(4)},
		[]any{uint8(5), uint8(6)},
	}, got)
}

func TestUnpackSliceOfSlice(t *testing.T) {
	inner := Slice(Uint8)
	outer := Slice(inner)

	val := [][]uint8{{1, 2, 3}, {4, 5}}
	data, err := encodeArg(outer, val)
	require.NoError(t, err)

	got, err := decodeDynamicValue(outer, data)
	require.NoError(t, err)
	require.Equal(t, []any{
		[]any{uint8(1), uint8(2), uint8(3)},
		[]any{uint8(4), uint8(5)},
	}, got)
}

func TestDecodeArgRejectsTruncatedStaticData(t *testing.T) {
	_, _, err := decodeArg(Uint256, make([]byte, 16), 0)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestDecodeArgRejectsTruncatedOffsetSlot(t *testing.T) {
	_, _, err := decodeArg(String, make([]byte, 16), 0)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestDecodeArgRejectsOffsetBeyondData(t *testing.T) {
	data := make([]byte, 32)
	for i := range data {
		data[i] = 0xff
	}
	_, _, err := decodeArg(String, data, 0)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestDecodeDynamicValueRejectsHugeSliceCount(t *testing.T) {
	tail := make([]byte, 64)
	for i := range 32 {
		tail[i] = 0xff
	}
	_, err := decodeDynamicValue(Slice(Uint8), tail)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestDecodeDynamicValueRejectsUnsupportedKind(t *testing.T) {
	_, err := decodeDynamicValue(Bool, make([]byte, 32))
	require.ErrorIs(t, err, ErrUnsupportedKind)
}

func TestUnpackMatchesUnpackTuple(t *testing.T) {
	addr, err := types.NewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	require.NoError(t, err)
	amount := big.NewInt(1000000000000000000)

	data, err := Pack(NewTypes(Address, Uint256), addr, amount)
	require.NoError(t, err)

	got, err := Unpack(NewTypes(Address, Uint256), data)
	require.NoError(t, err)

	want, err := unpackTuple(NewTypes(Address, Uint256), data)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestUnpackNoArgs(t *testing.T) {
	got, err := Unpack(NewTypes(), nil)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestUnpackDynamicArgs(t *testing.T) {
	data, err := Pack(NewTypes(Uint256, String), big.NewInt(5), "hi")
	require.NoError(t, err)

	got, err := Unpack(NewTypes(Uint256, String), data)
	require.NoError(t, err)
	require.Zero(t, big.NewInt(5).Cmp(got[0].(*big.Int)))
	require.Equal(t, "hi", got[1])
}

func TestDecodeValueRejectsDirtyPadding(t *testing.T) {
	cases := []struct {
		name  string
		typ   Type
		dirty int
		value byte
		want  error
	}{
		{"boolTwo", Bool, 31, 0x02, ErrDirtyPadding},
		{"boolHighByte", Bool, 0, 0x01, ErrDirtyPadding},
		{"addressFirstByte", Address, 0, 0x01, ErrDirtyPadding},
		{"addressLastPaddingByte", Address, 11, 0x80, ErrDirtyPadding},
		{"bytes1SecondByte", Bytes1, 1, 0x01, ErrDirtyPadding},
		{"bytes4FifthByte", Bytes4, 4, 0xff, ErrDirtyPadding},
		{"bytes4LastByte", Bytes4, 31, 0x01, ErrDirtyPadding},
		{"bytes31LastByte", Bytes31, 31, 0x01, ErrDirtyPadding},
		{"functionByte24", FunctionType, 24, 0x01, ErrDirtyPadding},
		{"functionLastByte", FunctionType, 31, 0x01, ErrDirtyPadding},
		{"uint8HighByte", Uint8, 30, 0x01, ErrIntegerOutOfRange},
		{"uint16FirstByte", Uint16, 0, 0x01, ErrIntegerOutOfRange},
		{"uint32HighByte", Uint32, 27, 0x01, ErrIntegerOutOfRange},
		{"uint64HighByte", Uint64, 23, 0x01, ErrIntegerOutOfRange},
		{"int8PositiveHighByte", Int8, 30, 0x01, ErrIntegerOutOfRange},
		{"int16PositiveFirstByte", Int16, 0, 0x80, ErrIntegerOutOfRange},
		{"int32PositiveHighByte", Int32, 27, 0xff, ErrIntegerOutOfRange},
		{"int64PositiveHighByte", Int64, 23, 0x01, ErrIntegerOutOfRange},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			word := make([]byte, 32)
			word[c.dirty] = c.value
			_, err := decodeValue(c.typ, word)
			require.ErrorIs(t, err, c.want)
		})
	}
}

func TestDecodeIntRejectsBrokenSignExtension(t *testing.T) {
	cases := []struct {
		name string
		typ  Type
		word []byte
	}{
		{"int8NegativeValueZeroExtended", Int8, append(make([]byte, 31), 0xff)},
		{"int16NegativeValueZeroExtended", Int16, append(make([]byte, 30), 0x80, 0x00)},
		{"int32NegativeValueZeroExtended", Int32, append(make([]byte, 28), 0x80, 0x00, 0x00, 0x00)},
		{"int64NegativeValueZeroExtended", Int64, append(make([]byte, 24), 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff)},
		{"int8PositiveValueOneExtended", Int8, append(bytes.Repeat([]byte{0xff}, 31), 0x7f)},
		{"int64PositiveValueOneExtended", Int64, append(bytes.Repeat([]byte{0xff}, 24), 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01)},
		{"int16NegativeExtensionWithHole", Int16, append(append(bytes.Repeat([]byte{0xff}, 15), 0xfe), append(bytes.Repeat([]byte{0xff}, 14), 0x80, 0x00)...)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Len(t, c.word, 32)
			_, err := decodeValue(c.typ, c.word)
			require.ErrorIs(t, err, ErrIntegerOutOfRange)
		})
	}
}

func TestDecodeValueAcceptsCanonicalEdgeWords(t *testing.T) {
	allFF := bytes.Repeat([]byte{0xff}, 32)

	got, err := decodeValue(Int8, allFF)
	require.NoError(t, err)
	require.Equal(t, int8(-1), got)

	got, err = decodeValue(Int64, allFF)
	require.NoError(t, err)
	require.Equal(t, int64(-1), got)

	got, err = decodeValue(Int16, append(bytes.Repeat([]byte{0xff}, 30), 0x80, 0x00))
	require.NoError(t, err)
	require.Equal(t, int16(math.MinInt16), got)

	got, err = decodeValue(Bool, append(make([]byte, 31), 0x01))
	require.NoError(t, err)
	require.Equal(t, true, got)

	got, err = decodeValue(Bytes32, allFF)
	require.NoError(t, err)
	require.Equal(t, allFF, got)

	got, err = decodeValue(Address, append(make([]byte, 12), bytes.Repeat([]byte{0xff}, 20)...))
	require.NoError(t, err)
	require.Equal(t, "0xFFfFfFffFFfffFFfFFfFFFFFffFFFffffFfFFFfF", got.(*types.Address).String())

	got, err = decodeValue(Bytes4, append([]byte{0xde, 0xad, 0xbe, 0xef}, make([]byte, 28)...))
	require.NoError(t, err)
	require.Equal(t, []byte{0xde, 0xad, 0xbe, 0xef}, got)
}

func TestUnpackRejectsDirtyPaddingInsideCompositeTypes(t *testing.T) {
	dirtyAddress := append([]byte{0x01}, make([]byte, 31)...)

	_, err := Unpack(NewTypes(Uint256, Address), append(make([]byte, 32), dirtyAddress...))
	require.ErrorIs(t, err, ErrDirtyPadding)

	_, err = Unpack(NewTypes(Tuple(Address, Bool)), append(dirtyAddress, make([]byte, 32)...))
	require.ErrorIs(t, err, ErrDirtyPadding)

	sliceData := append(append(append([]byte{}, make([]byte, 31)...), 0x20), append(make([]byte, 31), 0x01)...)
	sliceData = append(sliceData, dirtyAddress...)
	_, err = Unpack(NewTypes(Slice(Address)), sliceData)
	require.ErrorIs(t, err, ErrDirtyPadding)

	boolPair, err := Array(Bool, 2)
	require.NoError(t, err)
	_, err = Unpack(NewTypes(boolPair), append(append(make([]byte, 31), 0x01), append(make([]byte, 31), 0x02)...))
	require.ErrorIs(t, err, ErrDirtyPadding)
}
