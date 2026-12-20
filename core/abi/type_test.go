package abi

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsDynamicStaticScalars(t *testing.T) {
	tests := []Type{
		Bool, Address, FunctionType,
		Uint8, Uint16, Uint32, Uint64, Uint128, Uint256,
		Int8, Int16, Int32, Int64, Int128, Int256,
		Bytes1, Bytes20, Bytes32,
	}
	for _, typ := range tests {
		require.False(t, typ.IsDynamic(), "kind %v should be static", typ.Kind)
	}
}

func TestIsDynamicDynamicScalars(t *testing.T) {
	tests := []Type{String, Bytes}
	for _, typ := range tests {
		require.True(t, typ.IsDynamic(), "kind %v should be dynamic", typ.Kind)
	}
}

func TestIsDynamicSlice(t *testing.T) {
	uintSlice := Slice(Uint256)
	require.True(t, uintSlice.IsDynamic())
	boolSlice := Slice(Bool)
	require.True(t, boolSlice.IsDynamic())
}

func TestIsDynamicArray(t *testing.T) {
	staticArr, err := Array(Uint256, 3)
	require.NoError(t, err)
	require.False(t, staticArr.IsDynamic())

	dynamicArr, err := Array(Bytes, 3)
	require.NoError(t, err)
	require.True(t, dynamicArr.IsDynamic())

	nestedArr, err := Array(Slice(Uint256), 2)
	require.NoError(t, err)
	require.True(t, nestedArr.IsDynamic())
}

func TestIsDynamicTuple(t *testing.T) {
	staticTuple := Tuple(Address, Uint256, Bool)
	require.False(t, staticTuple.IsDynamic())

	dynamicTuple := Tuple(Address, String)
	require.True(t, dynamicTuple.IsDynamic())

	nestedDynamicTuple := Tuple(Address, Tuple(Bytes))
	require.True(t, nestedDynamicTuple.IsDynamic())

	arr, err := Array(Uint256, 2)
	require.NoError(t, err)
	tupleWithStaticArray := Tuple(Address, arr)
	require.False(t, tupleWithStaticArray.IsDynamic())

	sliceInTuple := Tuple(Address, Slice(Uint256))
	require.True(t, sliceInTuple.IsDynamic())
}

func TestArrayRejectsNegativeSize(t *testing.T) {
	_, err := Array(Uint256, -1)
	require.ErrorIs(t, err, ErrInvalidArraySize)
}

func TestArrayAllowsZeroSize(t *testing.T) {
	zeroArr, err := Array(Uint256, 0)
	require.NoError(t, err)
	require.Equal(t, 0, zeroArr.Size)
}

func TestNamedTupleLengthMismatch(t *testing.T) {
	_, err := NamedTuple([]string{"a"}, Address, Uint256)
	require.ErrorIs(t, err, ErrTupleNameMismatch)
}

func TestNamedTupleMatchingLength(t *testing.T) {
	typ, err := NamedTuple([]string{"to", "amount"}, Address, Uint256)
	require.NoError(t, err)
	require.Equal(t, []string{"to", "amount"}, typ.Names)
	require.Len(t, typ.Components, 2)
}

func TestNewTypes(t *testing.T) {
	types := NewTypes(Address, Uint256, Bool)
	require.Len(t, types, 3)
	require.Equal(t, KindAddress, types[0].Kind)
	require.Equal(t, KindUint, types[1].Kind)
	require.Equal(t, KindBool, types[2].Kind)
}

func TestCanonicalUintSizes(t *testing.T) {
	tests := []struct {
		typ  Type
		size int
	}{
		{Uint8, 8}, {Uint16, 16}, {Uint32, 32}, {Uint64, 64}, {Uint128, 128}, {Uint256, 256},
	}
	for _, tt := range tests {
		require.Equal(t, KindUint, tt.typ.Kind)
		require.Equal(t, tt.size, tt.typ.Size)
	}
}

func TestCanonicalIntSizes(t *testing.T) {
	tests := []struct {
		typ  Type
		size int
	}{
		{Int8, 8}, {Int16, 16}, {Int32, 32}, {Int64, 64}, {Int128, 128}, {Int256, 256},
	}
	for _, tt := range tests {
		require.Equal(t, KindInt, tt.typ.Kind)
		require.Equal(t, tt.size, tt.typ.Size)
	}
}

func TestCanonicalFixedBytesSizes(t *testing.T) {
	tests := []struct {
		typ  Type
		size int
	}{
		{Bytes1, 1}, {Bytes4, 4}, {Bytes16, 16}, {Bytes20, 20}, {Bytes32, 32},
	}
	for _, tt := range tests {
		require.Equal(t, KindFixedBytes, tt.typ.Kind)
		require.Equal(t, tt.size, tt.typ.Size)
	}
}

func TestSliceElem(t *testing.T) {
	s := Slice(Address)
	require.Equal(t, KindSlice, s.Kind)
	require.NotNil(t, s.Elem)
	require.Equal(t, KindAddress, s.Elem.Kind)
}

func TestArrayElemAndSize(t *testing.T) {
	a, err := Array(Bytes32, 4)
	require.NoError(t, err)
	require.Equal(t, KindArray, a.Kind)
	require.Equal(t, 4, a.Size)
	require.NotNil(t, a.Elem)
	require.Equal(t, KindFixedBytes, a.Elem.Kind)
	require.Equal(t, 32, a.Elem.Size)
}

func TestTypeStringScalars(t *testing.T) {
	tests := []struct {
		typ  Type
		want string
	}{
		{Bool, "bool"},
		{Address, "address"},
		{String, "string"},
		{Bytes, "bytes"},
		{FunctionType, "function"},
		{Uint8, "uint8"},
		{Uint256, "uint256"},
		{Int8, "int8"},
		{Int256, "int256"},
		{Bytes1, "bytes1"},
		{Bytes32, "bytes32"},
	}
	for _, tt := range tests {
		typ := tt.typ
		require.Equal(t, tt.want, typ.String())
	}
}

func TestTypeStringSlice(t *testing.T) {
	typ := Slice(Uint256)
	require.Equal(t, "uint256[]", typ.String())
}

func TestTypeStringArray(t *testing.T) {
	typ, err := Array(Address, 3)
	require.NoError(t, err)
	require.Equal(t, "address[3]", typ.String())
}

func TestTypeStringTuple(t *testing.T) {
	typ := Tuple(Address, Uint256)
	require.Equal(t, "(address,uint256)", typ.String())
}

func TestTypeStringTupleIgnoresNames(t *testing.T) {
	typ, err := NamedTuple([]string{"to", "amount"}, Address, Uint256)
	require.NoError(t, err)
	require.Equal(t, "(address,uint256)", typ.String())
}

func TestTypeStringEmptyTuple(t *testing.T) {
	typ := Tuple()
	require.Equal(t, "()", typ.String())
}

func TestTypeStringNestedSliceOfTuple(t *testing.T) {
	inner := Tuple(Address, Slice(Uint256))
	typ := Slice(inner)
	require.Equal(t, "(address,uint256[])[]", typ.String())
}

func TestTypeStringArrayOfArray(t *testing.T) {
	inner, err := Array(Uint8, 2)
	require.NoError(t, err)
	outer, err := Array(inner, 3)
	require.NoError(t, err)
	require.Equal(t, "uint8[2][3]", outer.String())
}

func TestTypeCloneSharesNothing(t *testing.T) {
	inner := Tuple(Address, Slice(Uint256))
	inner.Names = []string{"to", "amounts"}
	orig := Slice(inner)
	c := orig.Clone()
	require.Equal(t, orig, c)

	c.Elem.Components[0] = Bool
	c.Elem.Components[1].Elem.Size = 8
	c.Elem.Names[0] = "x"
	require.Equal(t, "(address,uint256[])[]", orig.String())
	require.Equal(t, "to", orig.Elem.Names[0])
	require.Equal(t, "(bool,uint8[])[]", c.String())

	require.Nil(t, Types(nil).Clone())
	require.Equal(t, Types{}, Types{}.Clone())
	require.Nil(t, Uint256.Clone().Names)
	require.Nil(t, Uint256.Clone().Components)
}

func TestParseSelector(t *testing.T) {
	sel, err := ParseSelector([]byte{0xa9, 0x05, 0x9c, 0xbb})
	require.NoError(t, err)
	require.Equal(t, Selector{0xa9, 0x05, 0x9c, 0xbb}, sel)

	sel, err = ParseSelector([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
	require.NoError(t, err)
	require.Equal(t, Selector{0x01, 0x02, 0x03, 0x04}, sel)

	for n := range 4 {
		sel, err = ParseSelector(make([]byte, n))
		require.ErrorIs(t, err, ErrByteLengthMismatch)
		require.Zero(t, sel)
	}
	sel, err = ParseSelector(nil)
	require.ErrorIs(t, err, ErrByteLengthMismatch)
	require.Zero(t, sel)
}

func TestParseSelectorDoesNotAliasInput(t *testing.T) {
	b := []byte{0x01, 0x02, 0x03, 0x04}
	sel, err := ParseSelector(b)
	require.NoError(t, err)
	b[0] = 0xff
	require.Equal(t, Selector{0x01, 0x02, 0x03, 0x04}, sel)
}

func TestMustParseSelector(t *testing.T) {
	require.Equal(t, Selector{0x01, 0x02, 0x03, 0x04}, MustParseSelector([]byte{0x01, 0x02, 0x03, 0x04, 0x05}))
	for n := range 4 {
		require.Panics(t, func() { MustParseSelector(make([]byte, n)) })
	}
	require.Panics(t, func() { MustParseSelector(nil) })
}

func TestSelectorEqual(t *testing.T) {
	require.True(t, Selector{0xa9, 0x05, 0x9c, 0xbb}.Equal(Selector{0xa9, 0x05, 0x9c, 0xbb}))
	require.True(t, Selector{}.Equal(Selector{}))
	for i := range 4 {
		s := Selector{0xa9, 0x05, 0x9c, 0xbb}
		s[i] ^= 0x01
		require.False(t, s.Equal(Selector{0xa9, 0x05, 0x9c, 0xbb}))
		require.False(t, Selector{0xa9, 0x05, 0x9c, 0xbb}.Equal(s))
	}
}
