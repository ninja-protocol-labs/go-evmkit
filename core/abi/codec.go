package abi

import (
	"fmt"
	"math/big"
	"reflect"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// allFF is a 32-byte source buffer for sign-extension fills.
var allFF = [32]byte{
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
}

// encodeValue encodes a static scalar value as a single 32-byte ABI word.
func encodeValue(t Type, v any) ([]byte, error) {
	switch t.Kind {
	case KindBool:
		return encodeBool(v)
	case KindAddress:
		return encodeAddress(v)
	case KindFixedBytes:
		return encodeFixedBytes(t.Size, v)
	case KindFunction:
		return encodeFunction(v)
	case KindUint:
		return encodeUint(t.Size, v)
	case KindInt:
		return encodeInt(t.Size, v)
	default:
		return nil, fmt.Errorf("%w: %v is not a static scalar type", ErrUnsupportedKind, t.Kind)
	}
}

func encodeBool(v any) ([]byte, error) {
	b, ok := v.(bool)
	if !ok {
		return nil, fmt.Errorf("%w: expected bool, got %T", ErrInvalidGoType, v)
	}
	word := make([]byte, 32)
	if b {
		word[31] = 1
	}
	return word, nil
}

func encodeAddress(v any) ([]byte, error) {
	switch addr := v.(type) {
	case *types.Address:
		if addr == nil {
			return nil, ErrNilAddress
		}
		return ops.PadLeft(addr.Bytes(), 32), nil
	case types.Address:
		return ops.PadLeft(addr.Bytes(), 32), nil
	}
	return nil, fmt.Errorf("%w: expected *types.Address or types.Address, got %T", ErrInvalidGoType, v)
}

// encodeFixedBytes right-pads b into a 32-byte word, unlike the other static types.
func encodeFixedBytes(size int, v any) ([]byte, error) {
	b, ok := v.([]byte)
	if !ok {
		return nil, fmt.Errorf("%w: expected []byte, got %T", ErrInvalidGoType, v)
	}
	if len(b) != size {
		return nil, fmt.Errorf("%w: bytes%d expects %d bytes, got %d", ErrByteLengthMismatch, size, size, len(b))
	}
	return ops.PadRight(b, 32), nil
}

// encodeFunction encodes a 20-byte address + 4-byte selector, right-padded like bytes24.
func encodeFunction(v any) ([]byte, error) {
	b, ok := v.([]byte)
	if !ok {
		return nil, fmt.Errorf("%w: expected []byte, got %T", ErrInvalidGoType, v)
	}
	if len(b) != 24 {
		return nil, fmt.Errorf("%w: function type expects 24 bytes, got %d", ErrByteLengthMismatch, len(b))
	}
	return ops.PadRight(b, 32), nil
}

// encodeUint encodes an unsigned integer as a big-endian 32-byte word.
// size<=64 takes the matching native Go type; size>64 takes a *big.Int.
func encodeUint(size int, v any) ([]byte, error) {
	switch size {
	case 8:
		x, ok := v.(uint8)
		if !ok {
			return nil, fmt.Errorf("%w: expected uint8, got %T", ErrInvalidGoType, v)
		}
		return encodeUint64Word(uint64(x)), nil
	case 16:
		x, ok := v.(uint16)
		if !ok {
			return nil, fmt.Errorf("%w: expected uint16, got %T", ErrInvalidGoType, v)
		}
		return encodeUint64Word(uint64(x)), nil
	case 32:
		x, ok := v.(uint32)
		if !ok {
			return nil, fmt.Errorf("%w: expected uint32, got %T", ErrInvalidGoType, v)
		}
		return encodeUint64Word(uint64(x)), nil
	case 64:
		x, ok := v.(uint64)
		if !ok {
			return nil, fmt.Errorf("%w: expected uint64, got %T", ErrInvalidGoType, v)
		}
		return encodeUint64Word(x), nil
	default:
		x, ok := v.(*big.Int)
		if !ok || x == nil {
			return nil, fmt.Errorf("%w: expected non-nil *big.Int, got %T", ErrInvalidGoType, v)
		}
		if x.Sign() < 0 {
			return nil, fmt.Errorf("%w: uint%d cannot be negative: %s", ErrIntegerOutOfRange, size, x)
		}
		if size < 1 || size > 256 {
			return nil, fmt.Errorf("%w: uint%d is not a standard ABI width", ErrUnsupportedKind, size)
		}
		if !ops.IsUint(x, uint(size)) {
			return nil, fmt.Errorf("%w: uint%d overflow: %s", ErrIntegerOutOfRange, size, x)
		}
		return x.FillBytes(make([]byte, 32)), nil
	}
}

// encodeInt encodes a signed integer as a 32-byte two's complement word.
// size<=64 takes the matching native Go type; size>64 takes a *big.Int.
func encodeInt(size int, v any) ([]byte, error) {
	switch size {
	case 8:
		x, ok := v.(int8)
		if !ok {
			return nil, fmt.Errorf("%w: expected int8, got %T", ErrInvalidGoType, v)
		}
		return encodeInt64Word(int64(x)), nil
	case 16:
		x, ok := v.(int16)
		if !ok {
			return nil, fmt.Errorf("%w: expected int16, got %T", ErrInvalidGoType, v)
		}
		return encodeInt64Word(int64(x)), nil
	case 32:
		x, ok := v.(int32)
		if !ok {
			return nil, fmt.Errorf("%w: expected int32, got %T", ErrInvalidGoType, v)
		}
		return encodeInt64Word(int64(x)), nil
	case 64:
		x, ok := v.(int64)
		if !ok {
			return nil, fmt.Errorf("%w: expected int64, got %T", ErrInvalidGoType, v)
		}
		return encodeInt64Word(x), nil
	default:
		x, ok := v.(*big.Int)
		if !ok || x == nil {
			return nil, fmt.Errorf("%w: expected non-nil *big.Int, got %T", ErrInvalidGoType, v)
		}
		if size < 1 || size > 256 {
			return nil, fmt.Errorf("%w: int%d is not a standard ABI width", ErrUnsupportedKind, size)
		}
		if !ops.IsInt(x, uint(size)) {
			return nil, fmt.Errorf("%w: int%d overflow: %s", ErrIntegerOutOfRange, size, x)
		}
		return ops.SignedToBytes(x, 32), nil
	}
}

// encodeDynamicBytes encodes a dynamic bytes or string value as its own
// self-contained tail block: enc(len) ++ pad_right(data).
func encodeDynamicBytes(t Type, v any) ([]byte, error) {
	switch t.Kind {
	case KindBytes:
		b, ok := v.([]byte)
		if !ok {
			return nil, fmt.Errorf("%w: expected []byte, got %T", ErrInvalidGoType, v)
		}
		return packBytes(b), nil
	case KindString:
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%w: expected string, got %T", ErrInvalidGoType, v)
		}
		return packBytes([]byte(s)), nil
	default:
		return nil, fmt.Errorf("%w: %v is not a dynamic leaf type", ErrUnsupportedKind, t.Kind)
	}
}

// encodeInt64Word sign-extends x into a 32-byte two's complement word.
func encodeInt64Word(x int64) []byte {
	word := make([]byte, 32)
	if x < 0 {
		copy(word[:24], allFF[:24])
	}
	ops.PutTail(word, x)
	return word
}

// encodeUint64Word left-pads x into a 32-byte big-endian word.
func encodeUint64Word(x uint64) []byte {
	word := make([]byte, 32)
	ops.PutTail(word, x)
	return word
}

// packBytes encodes b as enc(len) ++ pad_right(b), padded to a multiple of 32 bytes.
func packBytes(b []byte) []byte {
	return slices.Concat(encodeUint64Word(uint64(len(b))), ops.PadRight(b, (len(b)+31)&^31))
}

// decodeDynamicBytes decodes a dynamic bytes or string tail block
// (enc(len) ++ pad_right(data)) back into the same Go type
// encodeDynamicBytes expects for t.
func decodeDynamicBytes(t Type, data []byte) (any, error) {
	b, err := unpackBytes(data)
	if err != nil {
		return nil, err
	}
	switch t.Kind {
	case KindBytes:
		return b, nil
	case KindString:
		return string(b), nil
	default:
		return nil, fmt.Errorf("%w: %v is not a dynamic leaf type", ErrUnsupportedKind, t.Kind)
	}
}

// unpackBytes decodes enc(len) ++ pad_right(b) back into b, bounds-checking
// the length against the data actually available rather than trusting it
// blindly (data often comes from untrusted contract output).
func unpackBytes(data []byte) ([]byte, error) {
	if len(data) < 32 {
		return nil, fmt.Errorf("%w: dynamic data must be at least 32 bytes, got %d", ErrByteLengthMismatch, len(data))
	}
	n, ok := ops.IntFromBytes(data[:32], len(data)-32)
	if !ok {
		return nil, fmt.Errorf("%w: dynamic length %s exceeds available data", ErrByteLengthMismatch, new(big.Int).SetBytes(data[:32]))
	}
	return slices.Clone(data[32 : 32+n]), nil
}

// encodeArg encodes a single value of type t, dispatching to the matching
// encoder for scalars, dynamic leaves, or composite types (which recurse
// into packTuple).
func encodeArg(t Type, v any) ([]byte, error) {
	switch t.Kind {
	case KindBytes, KindString:
		return encodeDynamicBytes(t, v)
	case KindSlice:
		return encodeSlice(t, v)
	case KindArray:
		return encodeArray(t, v)
	case KindTuple:
		return encodeTupleValue(t, v)
	default:
		return encodeValue(t, v)
	}
}

// Pack encodes args according to types using the standard ABI head/tail
// layout, e.g. for a function call's arguments.
func Pack(types Types, args ...any) ([]byte, error) {
	return packTuple(types, args)
}

// Unpack decodes data according to types using the standard ABI head/tail
// layout, e.g. for a function call's return values.
func Unpack(types Types, data []byte) ([]any, error) {
	return unpackTuple(types, data)
}

// packTuple encodes a sequence of typed values using the ABI head/tail
// layout: static values encode in place in the head, dynamic values leave
// a 32-byte offset in the head and their encoding in the tail. It backs
// Tuple, Array, and Slice encoding alike, since all three are "a typed
// sequence of values" at the wire level.
func packTuple(types Types, args []any) ([]byte, error) {
	if len(types) != len(args) {
		return nil, fmt.Errorf("%w: %d types but %d args", ErrArgCountMismatch, len(types), len(args))
	}

	heads := make([][]byte, len(types))
	tails := make([][]byte, len(types))
	headSize := 0

	for i, t := range types {
		if t.IsDynamic() {
			tail, err := encodeArg(t, args[i])
			if err != nil {
				return nil, err
			}
			tails[i] = tail
			headSize += 32
			continue
		}
		head, err := encodeArg(t, args[i])
		if err != nil {
			return nil, err
		}
		heads[i] = head
		headSize += len(head)
	}

	offset := headSize
	for i, t := range types {
		if !t.IsDynamic() {
			continue
		}
		heads[i] = encodeUint64Word(uint64(offset))
		offset += len(tails[i])
	}

	return slices.Concat(append(heads, tails...)...), nil
}

// encodeSlice encodes a T[] value as enc(count) ++ packTuple(Elem repeated
// count times, elements), accepting any Go slice via reflect.
func encodeSlice(t Type, v any) ([]byte, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return nil, fmt.Errorf("%w: expected a slice, got %T", ErrInvalidGoType, v)
	}

	n := rv.Len()
	elemTypes := make(Types, n)
	elemArgs := make([]any, n)
	for i := range n {
		elemTypes[i] = *t.Elem
		elemArgs[i] = rv.Index(i).Interface()
	}

	body, err := packTuple(elemTypes, elemArgs)
	if err != nil {
		return nil, err
	}
	return slices.Concat(encodeUint64Word(uint64(n)), body), nil
}

// encodeArray encodes a T[k] value as packTuple(Elem repeated k times,
// elements): a fixed array is a tuple with no length prefix. Accepts any
// Go slice or array via reflect.
func encodeArray(t Type, v any) ([]byte, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, fmt.Errorf("%w: expected a slice or array, got %T", ErrInvalidGoType, v)
	}
	if n := rv.Len(); n != t.Size {
		return nil, fmt.Errorf("%w: array expects %d elements, got %d", ErrArgCountMismatch, t.Size, n)
	}

	elemTypes := make(Types, t.Size)
	elemArgs := make([]any, t.Size)
	for i := 0; i < t.Size; i++ {
		elemTypes[i] = *t.Elem
		elemArgs[i] = rv.Index(i).Interface()
	}
	return packTuple(elemTypes, elemArgs)
}

// encodeTupleValue encodes a tuple value, given positionally as []any
// matching t.Components in order.
func encodeTupleValue(t Type, v any) ([]byte, error) {
	args, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: expected []any, got %T", ErrInvalidGoType, v)
	}
	return packTuple(t.Components, args)
}

// decodeValue decodes a single static 32-byte ABI word into the same Go
// type encodeValue expects for t. It only handles Kinds that are always
// static and fit in one word: Bool, Uint, Int, Address, FixedBytes,
// FunctionType. Like Solidity's ABI decoder, it rejects words whose unused
// bits are not the canonical padding (zero, or the sign extension for int).
func decodeValue(t Type, word []byte) (any, error) {
	if len(word) != 32 {
		return nil, fmt.Errorf("%w: word must be 32 bytes, got %d", ErrByteLengthMismatch, len(word))
	}
	switch t.Kind {
	case KindBool:
		return decodeBool(word)
	case KindAddress:
		return decodeAddress(word)
	case KindFixedBytes:
		return decodeFixedBytes(t.Size, word)
	case KindFunction:
		return decodeFunction(word)
	case KindUint:
		return decodeUint(t.Size, word)
	case KindInt:
		return decodeInt(t.Size, word)
	default:
		return nil, fmt.Errorf("%w: %v is not a static scalar type", ErrUnsupportedKind, t.Kind)
	}
}

func decodeBool(word []byte) (bool, error) {
	if !ops.AllBytesEqual(word[:31], 0x00) || word[31] > 1 {
		return false, fmt.Errorf("%w: bool word must be 0 or 1", ErrDirtyPadding)
	}
	return word[31] == 1, nil
}

func decodeAddress(word []byte) (*types.Address, error) {
	if !ops.AllBytesEqual(word[:32-types.AddressLength], 0x00) {
		return nil, fmt.Errorf("%w: address word has non-zero high bytes", ErrDirtyPadding)
	}
	return types.NewAddressFromBytes(word[32-types.AddressLength:]), nil
}

func decodeFixedBytes(size int, word []byte) ([]byte, error) {
	if size < 1 || size > 32 {
		return nil, fmt.Errorf("%w: bytes%d is not a standard ABI width", ErrUnsupportedKind, size)
	}
	if !ops.AllBytesEqual(word[size:], 0x00) {
		return nil, fmt.Errorf("%w: bytes%d word has non-zero low bytes", ErrDirtyPadding, size)
	}
	return slices.Clone(word[:size]), nil
}

func decodeFunction(word []byte) ([]byte, error) {
	if !ops.AllBytesEqual(word[24:], 0x00) {
		return nil, fmt.Errorf("%w: function word has non-zero low bytes", ErrDirtyPadding)
	}
	return slices.Clone(word[:24]), nil
}

// decodeUint decodes a 32-byte word into an unsigned integer, using the
// same size<=64-native/size>64-*big.Int split as encodeUint. For native
// sizes the bytes above the value must be zero.
func decodeUint(size int, word []byte) (any, error) {
	if size <= 64 && size%8 == 0 && size > 0 && !ops.AllBytesEqual(word[:32-size/8], 0x00) {
		return nil, fmt.Errorf("%w: uint%d overflow: high bytes are non-zero", ErrIntegerOutOfRange, size)
	}
	switch size {
	case 8:
		return ops.Tail[uint8](word), nil
	case 16:
		return ops.Tail[uint16](word), nil
	case 32:
		return ops.Tail[uint32](word), nil
	case 64:
		return ops.Tail[uint64](word), nil
	default:
		if size < 1 || size > 256 {
			return nil, fmt.Errorf("%w: uint%d is not a standard ABI width", ErrUnsupportedKind, size)
		}
		n := new(big.Int).SetBytes(word)
		if !ops.IsUint(n, uint(size)) {
			return nil, fmt.Errorf("%w: uint%d overflow: %s", ErrIntegerOutOfRange, size, n)
		}
		return n, nil
	}
}

// decodeInt decodes a 32-byte two's complement word into a signed integer,
// using the same size<=64-native/size>64-*big.Int split as encodeInt. An
// int64's bit pattern is already two's complement, so the low 8 bytes can
// be reinterpreted directly regardless of sign. For native sizes the bytes
// above the value must be its sign extension.
func decodeInt(size int, word []byte) (any, error) {
	if size <= 64 && size%8 == 0 && size > 0 {
		valueStart := 32 - size/8
		var ext byte
		if word[valueStart]&0x80 != 0 {
			ext = 0xff
		}
		if !ops.AllBytesEqual(word[:valueStart], ext) {
			return nil, fmt.Errorf("%w: int%d overflow: high bytes are not a sign extension", ErrIntegerOutOfRange, size)
		}
	}
	switch size {
	case 8:
		return ops.Tail[int8](word), nil
	case 16:
		return ops.Tail[int16](word), nil
	case 32:
		return ops.Tail[int32](word), nil
	case 64:
		return ops.Tail[int64](word), nil
	default:
		if size < 1 || size > 256 {
			return nil, fmt.Errorf("%w: int%d is not a standard ABI width", ErrUnsupportedKind, size)
		}
		n := ops.SignedFromBytes(word)
		if !ops.IsInt(n, uint(size)) {
			return nil, fmt.Errorf("%w: int%d overflow: %s", ErrIntegerOutOfRange, size, n)
		}
		return n, nil
	}
}

// unpackTuple decodes a sequence of typed values from the ABI head/tail
// layout: the inverse of packTuple. Slice, Array, and Tuple decoding all
// reuse it, since all three are "a typed sequence of values" at the wire
// level.
func unpackTuple(types Types, data []byte) ([]any, error) {
	results := make([]any, len(types))
	pos := 0
	for i, t := range types {
		val, newPos, err := decodeArg(t, data, pos)
		if err != nil {
			return nil, err
		}
		results[i] = val
		pos = newPos
	}
	return results, nil
}

// decodeArg decodes the value of type t living at data[pos:] in the head,
// returning the decoded value and the position just past it in the head:
// past the static value itself, or past the 32-byte offset slot for a
// dynamic type (whose actual bytes live at that offset, not at pos).
func decodeArg(t Type, data []byte, pos int) (any, int, error) {
	if t.IsDynamic() {
		if pos+32 > len(data) {
			return nil, pos, fmt.Errorf("%w: offset slot at %d exceeds data length %d", ErrByteLengthMismatch, pos, len(data))
		}
		offset, ok := ops.IntFromBytes(data[pos:pos+32], len(data))
		if !ok {
			return nil, pos, fmt.Errorf("%w: offset %s exceeds available data (%d)", ErrByteLengthMismatch, new(big.Int).SetBytes(data[pos:pos+32]), len(data))
		}
		val, err := decodeDynamicValue(t, data[offset:])
		if err != nil {
			return nil, pos, err
		}
		return val, pos + 32, nil
	}

	switch t.Kind {
	case KindArray:
		elems := make([]any, t.Size)
		p := pos
		for i := 0; i < t.Size; i++ {
			var val any
			var err error
			val, p, err = decodeArg(*t.Elem, data, p)
			if err != nil {
				return nil, pos, err
			}
			elems[i] = val
		}
		return elems, p, nil
	case KindTuple:
		elems := make([]any, len(t.Components))
		p := pos
		for i, ct := range t.Components {
			var val any
			var err error
			val, p, err = decodeArg(ct, data, p)
			if err != nil {
				return nil, pos, err
			}
			elems[i] = val
		}
		return elems, p, nil
	default:
		if pos+32 > len(data) {
			return nil, pos, fmt.Errorf("%w: value at %d exceeds data length %d", ErrByteLengthMismatch, pos, len(data))
		}
		val, err := decodeValue(t, data[pos:pos+32])
		if err != nil {
			return nil, pos, err
		}
		return val, pos + 32, nil
	}
}

// decodeDynamicValue decodes a dynamic value's own self-contained blob,
// given tail (the data starting at its offset, running to the end of the
// enclosing buffer — only as much of it as the value's own encoding needs
// gets consumed, since each shape is self-delimiting).
func decodeDynamicValue(t Type, tail []byte) (any, error) {
	switch t.Kind {
	case KindBytes, KindString:
		return decodeDynamicBytes(t, tail)
	case KindSlice:
		if len(tail) < 32 {
			return nil, fmt.Errorf("%w: slice length word exceeds data length %d", ErrByteLengthMismatch, len(tail))
		}
		// Every element needs at least one 32-byte head word, so count is at most the remaining words.
		n, ok := ops.IntFromBytes(tail[:32], (len(tail)-32)/32)
		if !ok {
			return nil, fmt.Errorf("%w: slice count %s exceeds available data", ErrByteLengthMismatch, new(big.Int).SetBytes(tail[:32]))
		}

		elemTypes := make(Types, n)
		for i := range elemTypes {
			elemTypes[i] = *t.Elem
		}
		return unpackTuple(elemTypes, tail[32:])
	case KindArray:
		elemTypes := make(Types, t.Size)
		for i := range elemTypes {
			elemTypes[i] = *t.Elem
		}
		return unpackTuple(elemTypes, tail)
	case KindTuple:
		return unpackTuple(t.Components, tail)
	default:
		return nil, fmt.Errorf("%w: %v is not a dynamic type", ErrUnsupportedKind, t.Kind)
	}
}
