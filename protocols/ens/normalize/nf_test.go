package normalize

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnicodeNormalizationFixtures(t *testing.T) {
	file, err := os.Open("testdata/nf-tests.json.gz")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, file.Close()) })
	reader, err := gzip.NewReader(file)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })

	var sections map[string][][]string
	require.NoError(t, json.NewDecoder(reader).Decode(&sections))
	require.NotEmpty(t, sections)
	for name, entries := range sections {
		t.Run(name, func(t *testing.T) {
			require.NotEmpty(t, entries)
			for i, entry := range entries {
				require.Len(t, entry, 3, "entry %d", i)
				input := []rune(entry[0])
				require.Equal(t, entry[1], string(nfd(input)), "entry %d NFD for %q", i, entry[0])
				require.Equal(t, entry[2], string(nfc(input)), "entry %d NFC for %q", i, entry[0])
			}
		})
	}
}

func TestUnicodeNormalizationDoesNotMutateInput(t *testing.T) {
	for _, input := range []string{"Ḋ각", "a\u0315\u0300", "plain ASCII"} {
		cps := []rune(input)
		original := slices.Clone(cps)
		nfd(cps)
		require.Equal(t, original, cps, "NFD input %q", input)
		nfc(cps)
		require.Equal(t, original, cps, "NFC input %q", input)
	}
}

func TestEveryHangulSyllableRoundTrips(t *testing.T) {
	for s := rune(0xAC00); s <= 0xD7A3; s++ {
		index := s - 0xAC00
		want := []rune{0x1100 + index/588, 0x1161 + index%588/28}
		if index%28 != 0 {
			want = append(want, 0x11A7+index%28)
		}
		require.Equal(t, want, nfd([]rune{s}), "%U", s)
		require.Equal(t, []rune{s}, nfc(want), "%U", s)
		require.Equal(t, []rune{s}, nfc([]rune{s}), "%U", s)
	}
	require.Equal(t, []rune{0x1100, 0x1100, 0x1161}, nfd([]rune{0x1100, 0x1100, 0x1161}))
	require.Equal(t, []rune{0x1100, 0xAC00}, nfc([]rune{0x1100, 0x1100, 0x1161}))
	require.Equal(t, []rune{0xAC00, 0x11A7}, nfc([]rune{0x1100, 0x1161, 0x11A7}))
	require.Equal(t, []rune{0xAC01}, nfc([]rune{0xAC00, 0x11A8}))
	require.Equal(t, []rune{0xAC01, 0x11A8}, nfc([]rune{0xAC01, 0x11A8}))
}
