package ops

import (
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"
)

func TestASCIIClassesExhaustive(t *testing.T) {
	for v := range 256 {
		c := byte(v)
		r := rune(c)
		ascii := c < 0x80
		require.Equal(t, ascii && unicode.IsDigit(r), IsDigit(c), "%q", c)
		require.Equal(t, ascii && unicode.IsLower(r), IsLower(c), "%q", c)
		require.Equal(t, ascii && unicode.IsLetter(r), IsAlpha(c), "%q", c)
		require.Equal(t, strings.IndexByte("0123456789abcdefABCDEF", c) >= 0, IsHexDigit(c), "%q", c)
		require.Equal(t, ascii && unicode.IsUpper(r), IsUpper(c), "%q", c)
		require.Equal(t, ascii && (unicode.IsLetter(r) || unicode.IsDigit(r)), IsAlnum(c), "%q", c)
		require.Equal(t, IsDigit(c), IsDigits(string([]byte{c})), "%q", c)
		require.False(t, HasMixedCase(string([]byte{c})), "%q", c)
	}
	require.True(t, IsHexDigit('a'))
	require.True(t, IsHexDigit('F'))
	require.False(t, IsHexDigit('g'))
	require.False(t, IsHexDigit('G'))
	require.False(t, IsHexDigit('`'))
	require.False(t, IsHexDigit('@'))
	require.False(t, IsHexDigit(0xe1))
	require.False(t, IsHexDigit(0xc1))
	require.True(t, IsDigit('0'))
	require.True(t, IsDigit('9'))
	require.False(t, IsDigit('/'))
	require.False(t, IsDigit(':'))
	require.True(t, IsAlpha('A'))
	require.True(t, IsAlpha('z'))
	require.False(t, IsAlpha('@'))
	require.False(t, IsAlpha('['))
	require.False(t, IsAlpha('`'))
	require.False(t, IsAlpha('{'))
	require.False(t, IsLower('A'))
}

func TestASCIIZeroAllocs(t *testing.T) {
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsDigit('7') }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsLower('q') }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsAlpha('Q') }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsHexDigit('e') }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsUpper('E') }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsAlnum('_') }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = IsDigits("1234567890") }))
	require.Zero(t, testing.AllocsPerRun(100, func() { _ = HasMixedCase("d8dA6BF26964aF9D7eEd9e03E53415D37aA96045") }))
}

func TestIsDigits(t *testing.T) {
	for _, s := range []string{"0", "9", "123", "0000", "18446744073709551616"} {
		require.True(t, IsDigits(s), s)
	}
	for _, s := range []string{"", " ", "1 ", " 1", "1a", "a1", "-1", "+1", "1.0", "١", "0x1", "12/"} {
		require.False(t, IsDigits(s), s)
	}
}

func TestHasMixedCase(t *testing.T) {
	for _, s := range []string{"aB", "Ab", "d8dA6BF26964aF9D7eEd9e03E53415D37aA96045", "xY1", "1a2B3"} {
		require.True(t, HasMixedCase(s), s)
	}
	for _, s := range []string{"", "abc", "ABC", "123", "d8da6bf26964af9d7eed9e03e53415d37aa96045", "D8DA6BF26964AF9D7EED9E03E53415D37AA96045", "éÉ", "a-1", "Z_9"} {
		require.False(t, HasMixedCase(s), s)
	}
}

func TestIsHexUint(t *testing.T) {
	type height uint32
	for _, s := range []string{"0x0", "0x00", "0x1b4", "0xABCdef", "0xffffffffffffffff", "0x0000ffffffffffffffff", "0x01"} {
		require.True(t, IsHexUint[uint64](s), s)
	}
	for _, s := range []string{"", "0", "0x", "0X1", "1b4", "x1", "0x1g", "0x 1", "0x-1", "-0x1", "+0x1", "0x+1", "0x_1", "0x10000000000000000", "0x1ffffffffffffffff", " 0x1", "0x1 "} {
		require.False(t, IsHexUint[uint64](s), s)
	}
	require.True(t, IsHexUint[uint8]("0xff"))
	require.True(t, IsHexUint[uint8]("0x00ff"))
	require.False(t, IsHexUint[uint8]("0x100"))
	require.True(t, IsHexUint[uint16]("0xffff"))
	require.False(t, IsHexUint[uint16]("0x10000"))
	require.True(t, IsHexUint[height]("0xffffffff"))
	require.False(t, IsHexUint[height]("0x100000000"))
	require.True(t, IsHexUint[uint]("0xffffffffffffffff"))
	require.True(t, IsHexUint[uintptr]("0x1"))
}

func TestIsHexInt(t *testing.T) {
	type delta int16
	for _, s := range []string{"0x0", "-0x0", "0x7f", "-0x80", "0x007f", "-0x0080"} {
		require.True(t, IsHexInt[int8](s), s)
	}
	for _, s := range []string{"0x80", "-0x81", "0xff", "--0x1", "-", "-0x", "0x-1", "+0x1", "- 0x1", "-0X1", "-1"} {
		require.False(t, IsHexInt[int8](s), s)
	}
	require.True(t, IsHexInt[delta]("0x7fff"))
	require.True(t, IsHexInt[delta]("-0x8000"))
	require.False(t, IsHexInt[delta]("0x8000"))
	require.False(t, IsHexInt[delta]("-0x8001"))
	require.True(t, IsHexInt[int32]("-0x80000000"))
	require.False(t, IsHexInt[int32]("0x80000000"))
	require.True(t, IsHexInt[int64]("0x7fffffffffffffff"))
	require.True(t, IsHexInt[int64]("-0x8000000000000000"))
	require.False(t, IsHexInt[int64]("0x8000000000000000"))
	require.False(t, IsHexInt[int64]("-0x8000000000000001"))
	require.False(t, IsHexInt[int64]("0x10000000000000000"))
	require.True(t, IsHexInt[int]("-0x1"))
}

func TestIsHexString(t *testing.T) {
	for _, s := range []string{"0x0", "0x00", "0xdeadBEEF", "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"} {
		require.True(t, IsHexString(s), s)
	}
	for _, s := range []string{"", "0", "0x", "0X1", "x1", "1b4", "0x1g", "0x 1", "-0x1", "0x-1", " 0x1", "0x1 "} {
		require.False(t, IsHexString(s), s)
	}
}

func TestIsHexBytes(t *testing.T) {
	hash := "0x88e96d4537bea4d9c05d12549907b32561d3bf31f45aae734cdc119f13406cb6"
	address := "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"
	require.True(t, IsHexBytes(hash, 32))
	require.True(t, IsHexBytes(address, 20))
	require.True(t, IsHexBytes("0x00", 1))
	require.True(t, IsHexBytes("0xFF", 1))
	require.False(t, IsHexBytes(hash, 20))
	require.False(t, IsHexBytes(address, 32))
	require.False(t, IsHexBytes(hash[:65], 32))
	require.False(t, IsHexBytes(hash+"0", 32))
	require.False(t, IsHexBytes(hash[:65]+"z", 32))
	require.False(t, IsHexBytes("0X"+hash[2:], 32))
	require.False(t, IsHexBytes(hash[2:]+"00", 32))
	require.False(t, IsHexBytes("0x0", 1))
	require.False(t, IsHexBytes("0x", 0))
	require.False(t, IsHexBytes("", 0))
	require.False(t, IsHexBytes("0x00", -1))
}
