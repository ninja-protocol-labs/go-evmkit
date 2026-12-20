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
