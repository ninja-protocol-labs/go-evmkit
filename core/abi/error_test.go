package abi

import (
	"bytes"
	"math/big"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/stretchr/testify/require"
)

func mustDecodeHexRevert(t *testing.T, s string) []byte {
	t.Helper()
	b, err := encoding.Hex.Decode(s)
	require.NoError(t, err)
	return b
}

func TestDecodeRevertErrorString(t *testing.T) {
	data := mustDecodeHexRevert(t, "08c379a0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000174d756c746963616c6c333a2063616c6c206661696c6564000000000000000000")

	reason, err := DecodeRevert(data)
	require.NoError(t, err)
	require.Equal(t, "Multicall3: call failed", reason)
}

func TestDecodeRevertValueMismatch(t *testing.T) {
	data := mustDecodeHexRevert(t, "08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001a4d756c746963616c6c333a2076616c7565206d69736d61746368000000000000")

	reason, err := DecodeRevert(data)
	require.NoError(t, err)
	require.Equal(t, "Multicall3: value mismatch", reason)
}

func TestDecodeRevertPanic(t *testing.T) {
	data := mustDecodeHexRevert(t, "4e487b710000000000000000000000000000000000000000000000000000000000000011")

	reason, err := DecodeRevert(data)
	require.NoError(t, err)
	require.Equal(t, "panic code 0x11", reason)
}

func TestDecodeRevertRejectsUnknownSelector(t *testing.T) {
	_, err := DecodeRevert([]byte{0xde, 0xad, 0xbe, 0xef})
	require.ErrorIs(t, err, ErrSelectorMismatch)
}

func TestDecodeRevertRejectsShortData(t *testing.T) {
	_, err := DecodeRevert([]byte{0x01, 0x02})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestTruncateRevertData(t *testing.T) {
	require.Equal(t, "0x", TruncateRevertData(nil))
	require.Equal(t, "0xdeadbeef", TruncateRevertData([]byte{0xde, 0xad, 0xbe, 0xef}))

	exact := bytes.Repeat([]byte{0xab}, 256)
	require.Equal(t, "0x"+strings.Repeat("ab", 256), TruncateRevertData(exact))

	long := bytes.Repeat([]byte{0xcd}, 4097)
	got := TruncateRevertData(long)
	require.Equal(t, "0x"+strings.Repeat("cd", 256)+"... (4097 bytes)", got)
	require.Len(t, long, 4097)
}

func TestTruncateRevertReason(t *testing.T) {
	require.Empty(t, TruncateRevertReason(""))
	require.Equal(t, "!UNKNOWN_TOKEN!", TruncateRevertReason("!UNKNOWN_TOKEN!"))

	exact := strings.Repeat("a", 256)
	require.Equal(t, exact, TruncateRevertReason(exact))

	long := strings.Repeat("b", 4096)
	require.Equal(t, strings.Repeat("b", 256)+"... (4096 bytes)", TruncateRevertReason(long))

	multi := strings.Repeat("a", 255) + "한글"
	got := TruncateRevertReason(multi)
	require.Equal(t, strings.Repeat("a", 255)+"... (261 bytes)", got)
	require.True(t, utf8.ValidString(got))

	boundary := strings.Repeat("a", 254) + "한" + strings.Repeat("c", 10)
	got = TruncateRevertReason(boundary)
	require.Equal(t, strings.Repeat("a", 254)+"... (267 bytes)", got)
	require.True(t, utf8.ValidString(got))
}

func TestParseErrorAndDecode(t *testing.T) {
	e, err := ParseError("InsufficientBalance(uint256 available, uint256 required)")
	require.NoError(t, err)
	require.Equal(t, "InsufficientBalance(uint256,uint256)", e.Signature())

	data, err := Pack(e.Inputs(), big.NewInt(1), big.NewInt(100))
	require.NoError(t, err)
	sel := e.Selector()
	revertData := append(sel[:], data...)

	vals, err := e.Decode(revertData)
	require.NoError(t, err)
	require.Equal(t, 0, vals[0].(*big.Int).Cmp(big.NewInt(1)))
	require.Equal(t, 0, vals[1].(*big.Int).Cmp(big.NewInt(100)))
}

func TestParseErrorWithKeyword(t *testing.T) {
	e, err := ParseError("error InsufficientBalance(uint256 available, uint256 required)")
	require.NoError(t, err)
	require.Equal(t, "InsufficientBalance", e.Name())
	require.Equal(t, "InsufficientBalance(uint256,uint256)", e.Signature())
}

func TestParseErrorWithKeywordAndExtraSpace(t *testing.T) {
	e, err := ParseError("  error   Foo(uint256)  ")
	require.NoError(t, err)
	require.Equal(t, "Foo", e.Name())
}

func TestParseErrorNameStartingWithErrorIsNotStripped(t *testing.T) {
	e, err := ParseError("errorCode(uint256)")
	require.NoError(t, err)
	require.Equal(t, "errorCode", e.Name())
}

func TestParseErrorNameExactlyErrorIsNotStripped(t *testing.T) {
	e, err := ParseError("error()")
	require.NoError(t, err)
	require.Equal(t, "error", e.Name())
	require.Equal(t, "error()", e.Signature())

	e2, err := ParseError(e.Signature())
	require.NoError(t, err)
	require.Equal(t, e.Name(), e2.Name())
	require.Equal(t, e.Selector(), e2.Selector())
}

func TestParseErrorNameExactlyErrorWithArgsIsNotStripped(t *testing.T) {
	e, err := ParseError("error(uint256)")
	require.NoError(t, err)
	require.Equal(t, "error", e.Name())
	require.Equal(t, "error(uint256)", e.Signature())
}

func TestParseErrorNoArgs(t *testing.T) {
	e, err := ParseError("Paused()")
	require.NoError(t, err)
	require.Equal(t, "Paused()", e.Signature())
	require.Empty(t, e.Inputs())
}

func TestParseErrorTupleAndArrayArgs(t *testing.T) {
	e, err := ParseError("BatchFailed((address,uint256)[] memory items)")
	require.NoError(t, err)
	require.Equal(t, "BatchFailed((address,uint256)[])", e.Signature())
}

func TestParseErrorRejectsMissingName(t *testing.T) {
	_, err := ParseError("(uint256)")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseErrorRejectsMissingParen(t *testing.T) {
	_, err := ParseError("Foo")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseErrorRejectsTrailingGarbage(t *testing.T) {
	_, err := ParseError("Foo(uint256) extra")
	require.ErrorIs(t, err, ErrInvalidTypeString)
}

func TestParseErrorRejectsMalformedParamList(t *testing.T) {
	tests := []string{"Foo(uint256", "Foo(uint256,)", "Foo(,uint256)", "Foo(uint256 a uint256 b)"}
	for _, sig := range tests {
		_, err := ParseError(sig)
		require.Error(t, err, sig)
	}
}

func TestErrorDecodeRejectsWrongSelector(t *testing.T) {
	e, err := ParseError("Foo(uint256)")
	require.NoError(t, err)

	_, err = e.Decode([]byte{0xde, 0xad, 0xbe, 0xef, 0x00})
	require.ErrorIs(t, err, ErrSelectorMismatch)
}

func TestErrorDecodeRejectsShortData(t *testing.T) {
	e, err := ParseError("Foo(uint256)")
	require.NoError(t, err)

	_, err = e.Decode([]byte{0x01, 0x02})
	require.ErrorIs(t, err, ErrByteLengthMismatch)
}

func TestErrorDecodeRejectsMalformedArgs(t *testing.T) {
	e, err := ParseError("Foo(uint256)")
	require.NoError(t, err)

	sel := e.Selector()
	_, err = e.Decode(sel[:])
	require.Error(t, err)
}

func TestErrorDecodeNoArgs(t *testing.T) {
	e, err := ParseError("Paused()")
	require.NoError(t, err)

	sel := e.Selector()
	vals, err := e.Decode(sel[:])
	require.NoError(t, err)
	require.Empty(t, vals)
}

func TestNewErrorAndParseErrorAgree(t *testing.T) {
	byHand := NewError("InsufficientBalance", NewTypes(Uint256, Uint256))
	parsed, err := ParseError("InsufficientBalance(uint256,uint256)")
	require.NoError(t, err)

	require.Equal(t, byHand.Signature(), parsed.Signature())
	require.Equal(t, byHand.Selector(), parsed.Selector())
}

func TestErrorSelectorConcurrent(t *testing.T) {
	e := NewError("InsufficientBalance", NewTypes(Uint256, Uint256))

	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			require.Equal(t, e.Selector(), e.Selector())
		})
	}
	wg.Wait()
}

func TestErrorSelectorKnownValue(t *testing.T) {
	e := NewError("Foo", NewTypes(Uint256))
	fn := NewFunction("Foo", NewTypes(Uint256), nil)
	require.Equal(t, fn.Selector(), e.Selector())
}

func TestNewErrorCopiesTypes(t *testing.T) {
	inputs := NewTypes(Uint256, Tuple(Address, Slice(Uint8)))
	e := NewError("E", inputs)
	sel := e.Selector()

	inputs[0] = Bool
	inputs[1].Components[1].Elem.Size = 256
	require.Equal(t, "E(uint256,(address,uint8[]))", e.Signature())
	require.Equal(t, sel, e.Selector())
}

func TestErrorEncodeRoundTrip(t *testing.T) {
	e := NewError("InsufficientBalance", NewTypes(Uint256, Uint256))
	data, err := e.Encode(big.NewInt(1), big.NewInt(100))
	require.NoError(t, err)
	sel := e.Selector()
	require.Equal(t, sel[:], data[:4])

	vals, err := e.Decode(data)
	require.NoError(t, err)
	require.Zero(t, big.NewInt(1).Cmp(vals[0].(*big.Int)))
	require.Zero(t, big.NewInt(100).Cmp(vals[1].(*big.Int)))

	_, err = e.Encode(big.NewInt(1))
	require.ErrorIs(t, err, ErrArgCountMismatch)
}

func TestErrorAccessorsReturnCopies(t *testing.T) {
	e := NewError("Failed", NewTypes(Tuple(Uint256, Slice(Address))))
	sel := e.Selector()
	require.Equal(t, "Failed", e.Name())

	in := e.Inputs()
	in[0].Components[1].Elem.Kind = KindBool
	in[0].Components[0] = Uint8

	require.Equal(t, "Failed((uint256,address[]))", e.Signature())
	require.Equal(t, sel, e.Selector())
	require.Equal(t, NewTypes(Tuple(Uint256, Slice(Address))), e.Inputs())
}
