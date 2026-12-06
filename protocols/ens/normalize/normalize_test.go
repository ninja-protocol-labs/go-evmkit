package normalize

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEmbeddedDataIsTheENSIP15Release(t *testing.T) {
	specReader, err := gzip.NewReader(bytes.NewReader(specGzip))
	require.NoError(t, err)
	spec, err := io.ReadAll(specReader)
	require.NoError(t, err)
	specHash := sha256.Sum256(spec)
	require.Equal(t, "4febc8f5d285cbf80d2320fb0c1777ac25e378eb72910c34ec963d0a4e319c84", hex.EncodeToString(specHash[:]))

	nfReader, err := gzip.NewReader(bytes.NewReader(nfData))
	require.NoError(t, err)
	nf, err := io.ReadAll(nfReader)
	require.NoError(t, err)
	nfHash := sha256.Sum256(nf)
	require.Equal(t, "9a9818b74d3698f97a8920b156cd672cec218b477dc6d5c342e74f4ca16ac225", hex.EncodeToString(nfHash[:]))

	var versions struct {
		Unicode string `json:"unicode"`
	}
	require.NoError(t, json.Unmarshal(spec, &versions))
	require.True(t, strings.HasPrefix(versions.Unicode, UnicodeVersion+" "), versions.Unicode)
	require.NoError(t, json.Unmarshal(nf, &versions))
	require.True(t, strings.HasPrefix(versions.Unicode, UnicodeVersion+" "), versions.Unicode)
}

func TestOfficialValidationVectors(t *testing.T) {
	file, err := os.Open("testdata/tests.json.gz")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, file.Close()) })
	reader, err := gzip.NewReader(file)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	var vectors []struct {
		Name     string  `json:"name"`
		Norm     *string `json:"norm"`
		Error    bool    `json:"error"`
		Comment  string  `json:"comment"`
		SpecHash string  `json:"spec_hash"`
		Unicode  string  `json:"unicode"`
	}
	require.NoError(t, json.NewDecoder(reader).Decode(&vectors))
	require.Len(t, vectors, 38614)
	require.Equal(t, "version", vectors[0].Name)
	require.Equal(t, "4febc8f5d285cbf80d2320fb0c1777ac25e378eb72910c34ec963d0a4e319c84", vectors[0].SpecHash)
	require.True(t, strings.HasPrefix(vectors[0].Unicode, UnicodeVersion+" "))

	failures, rejected, normalized := 0, 0, 0
	for i, v := range vectors[1:] {
		got, err := Normalize(v.Name)
		if v.Error {
			rejected++
			var want []error
			switch {
			case strings.HasPrefix(v.Comment, "disallowed character"):
				want = []error{ErrDisallowedCharacter}
			case strings.HasPrefix(v.Comment, "illegal mixture"):
				want = []error{ErrIllegalMixture}
			case strings.HasPrefix(v.Comment, "illegal placement: leading combining mark"), strings.HasPrefix(v.Comment, "illegal placement: emoji + combining mark"):
				want = []error{ErrCombiningMarkPlacement}
			case strings.HasPrefix(v.Comment, "illegal placement"):
				want = []error{ErrFencedPlacement}
			case strings.HasPrefix(v.Comment, "underscore allowed only at start"):
				want = []error{ErrUnderscorePlacement}
			case strings.HasPrefix(v.Comment, "whole-script confusable"):
				want = []error{ErrWholeConfusable}
			case strings.HasPrefix(v.Comment, "invalid label extension"):
				want = []error{ErrLabelExtension}
			case strings.HasPrefix(v.Comment, "duplicate non-spacing marks"):
				want = []error{ErrDuplicateNSM}
			case strings.HasPrefix(v.Comment, "NSM: too many"):
				want = []error{ErrExcessiveNSM}
			case strings.HasPrefix(v.Comment, "empty label"), strings.HasPrefix(v.Comment, "Null"):
				want = []error{ErrEmptyLabel}
			}
			matched := len(want) == 0
			for _, w := range want {
				matched = matched || errors.Is(err, w)
			}
			if err == nil || !matched {
				failures++
				t.Errorf("vector %d %q (%s): got %q, %v; want one of %v", i, v.Name, v.Comment, got, err, want)
			}
			if _, beautifyErr := Beautify(v.Name); beautifyErr == nil {
				failures++
				t.Errorf("vector %d %q: beautify accepted a name normalize rejects", i, v.Name)
			}
			labels, splitErr := Split(v.Name)
			if splitErr == nil && !slices.ContainsFunc(labels, func(l Label) bool { return l.Err != nil }) {
				failures++
				t.Errorf("vector %d %q: split reports no failing label", i, v.Name)
			}
			if failures > 20 {
				t.FailNow()
			}
			continue
		}
		want := v.Name
		if v.Norm != nil {
			want = *v.Norm
			normalized++
		}
		if err != nil || got != want {
			failures++
			t.Errorf("vector %d %q (%s): got %q, %v; want %q", i, v.Name, v.Comment, got, err, want)
			continue
		}
		again, err := Normalize(got)
		if err != nil || again != got {
			failures++
			t.Errorf("vector %d %q: normalizing %q again gave %q, %v", i, v.Name, got, again, err)
		}
		labels, err := Split(v.Name)
		outputs := make([]string, len(labels))
		for j, l := range labels {
			outputs[j] = l.Output
			if l.Err != nil || l.Type == "" {
				failures++
				t.Errorf("vector %d %q: label %d has error %v and type %q", i, v.Name, j, l.Err, l.Type)
			}
		}
		if err != nil || strings.Join(outputs, ".") != got {
			failures++
			t.Errorf("vector %d %q: split joins to %q, %v; want %q", i, v.Name, strings.Join(outputs, "."), err, got)
		}
		beautified, err := Beautify(v.Name)
		fromBeautified, againErr := Normalize(beautified)
		if err != nil || againErr != nil || fromBeautified != got {
			failures++
			t.Errorf("vector %d %q: beautify gave %q, %v, normalizing back %q, %v", i, v.Name, beautified, err, fromBeautified, againErr)
		}
		if failures > 20 {
			t.FailNow()
		}
	}
	require.Equal(t, 17147, rejected)
	require.Equal(t, 12496, normalized)
	require.Zero(t, failures)
}

func TestNormalizeRejectsEachRule(t *testing.T) {
	for _, tc := range []struct {
		name string
		want error
	}{
		{"\xff", ErrInvalidUTF8},
		{".", ErrEmptyLabel},
		{"a..b", ErrEmptyLabel},
		{"eth.", ErrEmptyLabel},
		{"\ufe0f", ErrEmptyLabel},
		{"\u200d", ErrDisallowedCharacter},
		{"\u03b1\u03be", ErrWholeConfusable},
		{"xn--ab", ErrLabelExtension},
		{"----", ErrLabelExtension},
		{"a_b", ErrUnderscorePlacement},
		{"abc__", ErrUnderscorePlacement},
		{"\u2019" + "85", ErrFencedPlacement},
		{"joneses\u2019", ErrFencedPlacement},
		{"a\u30fb\u30fba", ErrFencedPlacement},
		{"\u0300a", ErrCombiningMarkPlacement},
		{"\U0001F4A9\u0300", ErrCombiningMarkPlacement},
		{"n\u0131\u0307ck", ErrDisallowedCharacter},
		{"a\u3002b", ErrDisallowedCharacter},
		{"a\u05d0", ErrIllegalMixture},
		{"x\u0300\u0300", ErrIllegalMixture},
		{"\u0622\u064d\u064d", ErrDuplicateNSM},
		{"\u0625\u0610\u0611\u0612\u0613\u0614", ErrExcessiveNSM},
		{"0\u0445", ErrWholeConfusable},
	} {
		got, err := Normalize(tc.name)
		require.ErrorIs(t, err, tc.want, "%q", tc.name)
		require.Empty(t, got)
	}
}

func TestNormalizeAcceptsTheSpecExamples(t *testing.T) {
	for _, tc := range []struct {
		name string
		want string
	}{
		{"", ""},
		{"vitalik.eth", "vitalik.eth"},
		{"bRAnTlY.eTh", "brantly.eth"},
		{"_$A", "_$a"},
		{"___a", "___a"},
		{"---a", "---a"},
		{"E\ufe0e\u0303", "\u1ebd"},
		{"\U0001318F\U0001F438", "\U0001318F\U0001F438"},
		{"a\u2122\ufe0f", "atm"},
		{"xyz\U0001F468\U0001F3FB", "xyz\U0001F468\U0001F3FB"},
		{"A\U0001F4A9\ufe0e\ufe0eb", "a\U0001F4A9b"},
		{"\u2010\u039e1\ufe0f\u20e3", "-\u03be1\u20e3"},
		{"a\u2019s", "a\u2019s"},
		{"\u0442\u04d5", "\u0442\u04d5"},
		{"\U0001F468\u200d\u2764\ufe0f\u200d\U0001F468", "\U0001F468\u200d\u2764\u200d\U0001F468"},
		{"\U0001F468\u200d\u2764\u200d\U0001F468", "\U0001F468\u200d\u2764\u200d\U0001F468"},
	} {
		got, err := Normalize(tc.name)
		require.NoError(t, err, "%q", tc.name)
		require.Equal(t, tc.want, got, "%q", tc.name)
	}
}

func TestBeautify(t *testing.T) {
	got, err := Beautify("-\u03be1\u20e3")
	require.NoError(t, err)
	require.Equal(t, "-\u039e1\ufe0f\u20e3", got)
	normalized, err := Normalize(got)
	require.NoError(t, err)
	require.Equal(t, "-\u03be1\u20e3", normalized)

	got, err = Beautify("\u03be.\u03bb\u03be")
	require.NoError(t, err)
	require.Equal(t, "\u039e.\u03bb\u03be", got, "only a Greek label keeps the small xi")

	got, err = Beautify("\U0001F4A9\U0001F4A9.eth")
	require.NoError(t, err)
	require.Equal(t, "\U0001F4A9\ufe0f\U0001F4A9\ufe0f.eth", got)

	_, err = Beautify("a_b")
	require.ErrorIs(t, err, ErrUnderscorePlacement)
}

func TestSplitReportsEachLabel(t *testing.T) {
	labels, err := Split("Vitalik.\U0001F4A9.\u00e0.\U0001318F\U0001F438.a..xn--x")
	require.NoError(t, err)
	require.Len(t, labels, 7)
	require.Equal(t, Label{Input: "Vitalik", Output: "vitalik", Type: "ASCII"}, labels[0])
	require.Equal(t, Label{Input: "\U0001F4A9", Output: "\U0001F4A9", Type: "Emoji", Emoji: true}, labels[1])
	require.Equal(t, Label{Input: "\u00e0", Output: "\u00e0", Type: "Latin"}, labels[2])
	require.Equal(t, "Egyp", labels[3].Type)
	require.True(t, labels[3].Restricted)
	require.True(t, labels[3].Emoji)
	require.Equal(t, Label{Input: "a", Output: "a", Type: "ASCII"}, labels[4])
	require.ErrorIs(t, labels[5].Err, ErrEmptyLabel)
	require.Empty(t, labels[5].Output)
	require.ErrorIs(t, labels[6].Err, ErrLabelExtension)

	labels, err = Split("")
	require.NoError(t, err)
	require.Empty(t, labels)
	_, err = Split("\xff.eth")
	require.ErrorIs(t, err, ErrInvalidUTF8)

	_, err = Normalize("ok.a_b")
	require.ErrorContains(t, err, `label 1 "a_b"`)
	_, err = Normalize("ok." + strings.Repeat("a", 1<<20) + "_")
	require.ErrorIs(t, err, ErrUnderscorePlacement)
	require.ErrorContains(t, err, `label 1 "`+strings.Repeat("a", 31)+"…"+strings.Repeat("a", 30)+`_"`)
	require.Less(t, len(err.Error()), 200)
}

func TestWholeConfusablesFollowTheReferenceExtents(t *testing.T) {
	_, err := Normalize("\u101d\u1042")
	require.ErrorIs(t, err, ErrWholeConfusable)
	_, err = Normalize("\u2cab")
	require.ErrorIs(t, err, ErrWholeConfusable)
	require.ErrorContains(t, err, "Copt/Greek")
	_, err = Normalize("\u03bb\u1173")
	require.ErrorIs(t, err, ErrIllegalMixture)
	_, err = Normalize("\u1173\u03bb")
	require.ErrorIs(t, err, ErrDisallowedCharacter)
}

func TestEveryEmojiSequenceRoundTrips(t *testing.T) {
	zr, err := gzip.NewReader(bytes.NewReader(specGzip))
	require.NoError(t, err)
	raw, err := io.ReadAll(zr)
	require.NoError(t, err)
	var spec struct {
		Emoji [][]rune `json:"emoji"`
	}
	require.NoError(t, json.Unmarshal(raw, &spec))
	require.Len(t, spec.Emoji, 3926)

	for _, sequence := range spec.Emoji {
		qualified := string(sequence)
		bare := string(slices.DeleteFunc(slices.Clone(sequence), func(cp rune) bool { return cp == 0xFE0F }))

		normalized, err := Normalize(qualified)
		require.NoError(t, err, "%+q", qualified)
		require.Equal(t, bare, normalized, "%+q", qualified)
		normalized, err = Normalize(bare)
		require.NoError(t, err, "%+q", bare)
		require.Equal(t, bare, normalized, "%+q", bare)
		beautified, err := Beautify(bare)
		require.NoError(t, err, "%+q", bare)
		require.Equal(t, qualified, beautified, "%+q", bare)

		labels, err := Split("a" + bare)
		require.NoError(t, err)
		require.True(t, labels[0].Emoji, "%+q", bare)
	}
}

func TestEveryIgnoredCharacterDisappears(t *testing.T) {
	tbl := loadTables()
	require.Len(t, tbl.ignored, 269)
	for cp := range tbl.ignored {
		got, err := Normalize("a" + string(cp) + "b")
		require.NoError(t, err, "%U", cp)
		require.Equal(t, "ab", got, "%U", cp)
		_, err = Normalize(string(cp))
		require.ErrorIs(t, err, ErrEmptyLabel, "%U", cp)
	}
}

func TestEveryFencedCharacterIsFenced(t *testing.T) {
	tbl := loadTables()
	require.Len(t, tbl.fenced, 3)
	for cp, name := range tbl.fenced {
		_, err := Normalize(string(cp) + "a")
		require.ErrorIs(t, err, ErrFencedPlacement, "%U", cp)
		require.ErrorContains(t, err, "leading "+name)
		_, err = Normalize("a" + string(cp))
		require.ErrorIs(t, err, ErrFencedPlacement, "%U", cp)
		require.ErrorContains(t, err, "trailing "+name)
		_, err = Normalize("a" + string(cp) + string(cp) + "a")
		require.ErrorIs(t, err, ErrFencedPlacement, "%U", cp)
		require.ErrorContains(t, err, name+" + "+name)
	}
}

func TestDataTablesAreClosed(t *testing.T) {
	tbl := loadTables()
	require.Len(t, tbl.mapped, 5067)
	for from, to := range tbl.mapped {
		require.NotEmpty(t, to, "%U", from)
		_, valid := tbl.valid[from]
		require.False(t, valid, "%U is both valid and mapped", from)
		for _, cp := range to {
			_, ok := tbl.valid[cp]
			require.True(t, ok, "%U maps to %U, which is not valid", from, cp)
		}
	}
	for cp := range tbl.valid {
		for _, part := range nfd([]rune{cp}) {
			_, ok := tbl.valid[part]
			require.True(t, ok, "%U decomposes to invalid %U", cp, part)
		}
		_, ignored := tbl.ignored[cp]
		require.False(t, ignored, "%U is both valid and ignored", cp)
	}
	for cp := range tbl.unique {
		holders := 0
		for _, g := range tbl.groups {
			if g.has(cp) {
				holders++
			}
		}
		require.Equal(t, 1, holders, "%U", cp)
		_, confused := tbl.confused[cp]
		require.False(t, confused, "%U", cp)
	}
	for cp := range tbl.nsm {
		_, ok := tbl.cm[cp]
		require.True(t, ok, "NSM %U is not a combining mark", cp)
	}
	require.Len(t, tbl.groups, 167)
	require.Equal(t, "Latin", tbl.groups[0].name)
	require.Equal(t, 4, tbl.nsmMax)
}

func TestConcurrentUseIsSafe(t *testing.T) {
	names := []string{"vitalik.eth", "bRAnTlY.eTh", "\u2010\u039e1\ufe0f\u20e3", "a_b", "0\u0445", "\u00e0.\U0001F4A9"}
	want := make([]string, len(names))
	for i, name := range names {
		want[i], _ = Beautify(name)
	}
	var wg sync.WaitGroup
	results := make([][]string, 32)
	for w := range results {
		wg.Go(func() {
			for _, name := range names {
				got, _ := Beautify(name)
				results[w] = append(results[w], got)
			}
		})
	}
	wg.Wait()
	for _, got := range results {
		require.Equal(t, want, got)
	}
}

func TestMatchesTheReferenceImplementation(t *testing.T) {
	file, err := os.Open("testdata/reference.json.gz")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, file.Close()) })
	reader, err := gzip.NewReader(file)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	var golden struct {
		Version    string            `json:"version"`
		Disallowed int               `json:"disallowed"`
		Singles    []json.RawMessage `json:"singles"`
		Mixed      [][3]string       `json:"mixed"`
	}
	require.NoError(t, json.NewDecoder(reader).Decode(&golden))
	require.Equal(t, "1.11.1", golden.Version)
	sentinels := map[string]error{
		"!disallowed":    ErrDisallowedCharacter,
		"!mixture":       ErrIllegalMixture,
		"!cm":            ErrCombiningMarkPlacement,
		"!fenced":        ErrFencedPlacement,
		"!underscore":    ErrUnderscorePlacement,
		"!extension":     ErrLabelExtension,
		"!confusable":    ErrWholeConfusable,
		"!nsm-duplicate": ErrDuplicateNSM,
		"!nsm-excessive": ErrExcessiveNSM,
		"!empty":         ErrEmptyLabel,
	}

	expected := make(map[rune]string, len(golden.Singles))
	for _, raw := range golden.Singles {
		var pair [2]json.RawMessage
		require.NoError(t, json.Unmarshal(raw, &pair))
		var cp rune
		var want string
		require.NoError(t, json.Unmarshal(pair[0], &cp))
		require.NoError(t, json.Unmarshal(pair[1], &want))
		expected[cp] = want
	}
	failures, disallowed := 0, 0
	for cp := rune(0); cp <= 0x10FFFF; cp++ {
		if cp >= 0xD800 && cp <= 0xDFFF {
			continue
		}
		want, ok := expected[cp]
		if !ok {
			want = "!disallowed"
			disallowed++
		}
		got, err := Normalize(string(cp))
		if strings.HasPrefix(want, "!") {
			if !errors.Is(err, sentinels[want]) {
				failures++
				t.Errorf("%U: got %+q, %v; want %s", cp, got, err, want)
			}
		} else if err != nil || got != want {
			failures++
			t.Errorf("%U: got %+q, %v; want %+q", cp, got, err, want)
		}
		if failures > 20 {
			t.FailNow()
		}
	}
	require.Equal(t, golden.Disallowed, disallowed)

	require.Len(t, golden.Mixed, 40000)
	for _, v := range golden.Mixed {
		for i, fn := range []func(string) (string, error){Normalize, Beautify} {
			want := v[1+i]
			got, err := fn(v[0])
			if strings.HasPrefix(want, "!") {
				if !errors.Is(err, sentinels[want]) {
					failures++
					t.Errorf("%+q (fn %d): got %+q, %v; want %s", v[0], i, got, err, want)
				}
			} else if err != nil || got != want {
				failures++
				t.Errorf("%+q (fn %d): got %+q, %v; want %+q", v[0], i, got, err, want)
			}
			if failures > 20 {
				t.FailNow()
			}
		}
	}
	require.Zero(t, failures)
}
