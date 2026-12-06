package normalize

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzNormalizeIsIdempotent$' -fuzztime=10s ./protocols/ens/normalize
func FuzzNormalizeIsIdempotent(f *testing.F) {
	f.Add("vitalik.eth")
	f.Add("bRAnTlY.eTh")
	f.Add("‐Ξ1️⃣")
	f.Add("\U0001F468‍❤️‍\U0001F468.à")
	f.Add("E︎̃.λξ")
	f.Add("각가")
	f.Add("a..b")
	f.Add("\xff")

	f.Fuzz(func(t *testing.T, name string) {
		labels, err := Split(name)
		if !utf8.ValidString(name) {
			require.ErrorIs(t, err, ErrInvalidUTF8)
			return
		}
		require.NoError(t, err)
		if name != "" {
			require.Len(t, labels, strings.Count(name, ".")+1)
		}

		normalized, err := Normalize(name)
		if err != nil {
			require.Empty(t, normalized)
			require.True(t, slices.ContainsFunc(labels, func(l Label) bool { return l.Err != nil }))
			_, err := Beautify(name)
			require.Error(t, err)
			return
		}
		again, err := Normalize(normalized)
		require.NoError(t, err)
		require.Equal(t, normalized, again)

		beautified, err := Beautify(name)
		require.NoError(t, err)
		fromBeautified, err := Normalize(beautified)
		require.NoError(t, err)
		require.Equal(t, normalized, fromBeautified)
	})
}

// go test -run '^$' -fuzz '^FuzzNormalizationFormsAreConsistent$' -fuzztime=10s ./protocols/ens/normalize
func FuzzNormalizationFormsAreConsistent(f *testing.F) {
	f.Add("Ḍ̇")
	f.Add("à֮̀̕b")
	f.Add("각각")
	f.Add("क़ΩÅ")

	f.Fuzz(func(t *testing.T, s string) {
		cps := []rune(s)
		composed := nfc(cps)
		decomposed := nfd(cps)
		require.Equal(t, composed, nfc(composed))
		require.Equal(t, decomposed, nfd(decomposed))
		require.Equal(t, decomposed, nfd(composed))
		require.Equal(t, composed, nfc(decomposed))
		require.LessOrEqual(t, len(composed), len(decomposed))
	})
}
