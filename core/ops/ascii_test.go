package ops

import (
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
	}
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
}
