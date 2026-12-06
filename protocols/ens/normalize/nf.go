package normalize

import (
	"bytes"
	"cmp"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sync"
)

const (
	hangulSBase = 0xAC00
	hangulLBase = 0x1100
	hangulVBase = 0x1161
	hangulTBase = 0x11A7

	hangulLCount = 19
	hangulVCount = 21
	hangulTCount = 28
	hangulNCount = hangulVCount * hangulTCount
	hangulSCount = hangulLCount * hangulNCount
)

//go:embed data/nf.json.gz
var nfData []byte

type nfTables struct {
	rank          map[rune]int
	decomposition map[rune][]rune
	composition   map[[2]rune]rune
}

var getNFTables = sync.OnceValue(func() *nfTables {
	zr, err := gzip.NewReader(bytes.NewReader(nfData))
	if err != nil {
		panic(fmt.Sprintf("normalize: embedded nf.json: %v", err))
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		panic(fmt.Sprintf("normalize: embedded nf.json: %v", err))
	}
	var spec struct {
		Ranks      [][]rune           `json:"ranks"`
		Exclusions []rune             `json:"exclusions"`
		Decomp     []codepointMapping `json:"decomp"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		panic(fmt.Sprintf("normalize: embedded nf.json: %v", err))
	}

	nt := &nfTables{
		rank:          map[rune]int{},
		decomposition: make(map[rune][]rune, len(spec.Decomp)),
		composition:   map[[2]rune]rune{},
	}
	for i, ranked := range spec.Ranks {
		for _, cp := range ranked {
			nt.rank[cp] = i + 1
		}
	}
	exclusions := setOf(spec.Exclusions)
	for _, d := range spec.Decomp {
		nt.decomposition[d.from] = d.to
		if _, excluded := exclusions[d.from]; !excluded && len(d.to) == 2 {
			nt.composition[[2]rune{d.to[0], d.to[1]}] = d.from
		}
	}
	return nt
})

func nfd(cps []rune) []rune {
	if len(cps) == 0 {
		return cps
	}
	nt := getNFTables()
	result := make([]rune, 0, len(cps))
	for _, cp := range cps {
		result = nt.appendDecomposed(result, cp)
	}

	// Sort only unordered runs and preserve ties.
	compareRank := func(a, b rune) int { return cmp.Compare(nt.rank[a], nt.rank[b]) }
	start, previousRank := 0, 0
	outOfOrder := false
	for i, cp := range result {
		rank := nt.rank[cp]
		if rank == 0 {
			if outOfOrder {
				slices.SortStableFunc(result[start:i], compareRank)
				outOfOrder = false
			}
			start = i + 1
		} else if rank < previousRank {
			outOfOrder = true
		}
		previousRank = rank
	}
	if outOfOrder {
		slices.SortStableFunc(result[start:], compareRank)
	}
	return result
}

func (nt *nfTables) appendDecomposed(dst []rune, cp rune) []rune {
	if cp >= hangulSBase && cp < hangulSBase+hangulSCount {
		index := cp - hangulSBase
		dst = append(dst, hangulLBase+index/hangulNCount, hangulVBase+index%hangulNCount/hangulTCount)
		if trailing := index % hangulTCount; trailing != 0 {
			dst = append(dst, hangulTBase+trailing)
		}
		return dst
	}
	parts := nt.decomposition[cp]
	if len(parts) == 0 {
		return append(dst, cp)
	}
	for _, part := range parts {
		dst = nt.appendDecomposed(dst, part)
	}
	return dst
}

func nfc(cps []rune) []rune {
	decomposed := nfd(cps)
	if len(decomposed) < 2 {
		return decomposed
	}
	nt := getNFTables()
	result := decomposed[:0]
	starter, previousRank := -1, 0
	for _, cp := range decomposed {
		rank := nt.rank[cp]
		// An intervening equal or higher rank blocks composition.
		if starter >= 0 && (previousRank == 0 || previousRank < rank) {
			if composite, ok := nt.composePair(result[starter], cp); ok {
				result[starter] = composite
				continue
			}
		}
		if rank == 0 {
			starter = len(result)
		}
		result = append(result, cp)
		previousRank = rank
	}
	return result
}

func (nt *nfTables) composePair(a, b rune) (rune, bool) {
	if a >= hangulLBase && a < hangulLBase+hangulLCount && b >= hangulVBase && b < hangulVBase+hangulVCount {
		return hangulSBase + (a-hangulLBase)*hangulNCount + (b-hangulVBase)*hangulTCount, true
	}
	if a >= hangulSBase && a < hangulSBase+hangulSCount && (a-hangulSBase)%hangulTCount == 0 &&
		b > hangulTBase && b < hangulTBase+hangulTCount {
		return a + (b - hangulTBase), true
	}
	composite, ok := nt.composition[[2]rune{a, b}]
	return composite, ok
}
