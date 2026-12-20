package normalize

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sync"
)

// specGzip is ENSIP-15 spec.json (Unicode 17.0.0) from adraffy/ens-normalize.js derive/output, gzip-compressed.
//
//go:embed data/spec.json.gz
var specGzip []byte

const fe0f = 0xFE0F

type group struct {
	name          string
	restricted    bool
	primary       map[rune]struct{}
	secondary     map[rune]struct{}
	cmWhitelisted bool
}

func (g *group) has(cp rune) bool {
	if _, ok := g.primary[cp]; ok {
		return true
	}
	_, ok := g.secondary[cp]
	return ok
}

type emojiNode struct {
	children map[rune]*emojiNode
	sequence []rune
}

type tables struct {
	mapped    map[rune][]rune
	ignored   map[rune]struct{}
	valid     map[rune]struct{}
	cm        map[rune]struct{}
	nsm       map[rune]struct{}
	nsmMax    int
	fenced    map[rune]string
	groups    []*group
	unique    map[rune]struct{}
	confused  map[rune][]*group
	emojiRoot *emojiNode
}

type codepointMapping struct {
	from rune
	to   []rune
}

// UnmarshalJSON reads the spec pair [from, to].
func (m *codepointMapping) UnmarshalJSON(b []byte) error {
	var pair [2]json.RawMessage
	if err := json.Unmarshal(b, &pair); err != nil {
		return err
	}
	if err := json.Unmarshal(pair[0], &m.from); err != nil {
		return err
	}
	return json.Unmarshal(pair[1], &m.to)
}

type fencedEntry struct {
	cp   rune
	name string
}

// UnmarshalJSON reads the spec pair [codepoint, name].
func (f *fencedEntry) UnmarshalJSON(b []byte) error {
	var pair [2]json.RawMessage
	if err := json.Unmarshal(b, &pair); err != nil {
		return err
	}
	if err := json.Unmarshal(pair[0], &f.cp); err != nil {
		return err
	}
	return json.Unmarshal(pair[1], &f.name)
}

type specJSON struct {
	Emoji   [][]rune           `json:"emoji"`
	Ignored []rune             `json:"ignored"`
	Mapped  []codepointMapping `json:"mapped"`
	Fenced  []fencedEntry      `json:"fenced"`
	CM      []rune             `json:"cm"`
	NSM     []rune             `json:"nsm"`
	NSMMax  int                `json:"nsm_max"`
	Groups  []struct {
		Name       string          `json:"name"`
		Restricted bool            `json:"restricted"`
		Primary    []rune          `json:"primary"`
		Secondary  []rune          `json:"secondary"`
		CM         json.RawMessage `json:"cm"`
	} `json:"groups"`
	Wholes []struct {
		Valid    []rune `json:"valid"`
		Confused []rune `json:"confused"`
	} `json:"wholes"`
}

func setOf(cps []rune) map[rune]struct{} {
	set := make(map[rune]struct{}, len(cps))
	for _, cp := range cps {
		set[cp] = struct{}{}
	}
	return set
}

var loadTables = sync.OnceValue(func() *tables {
	zr, err := gzip.NewReader(bytes.NewReader(specGzip))
	if err != nil {
		panic(fmt.Sprintf("normalize: embedded spec.json: %v", err))
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		panic(fmt.Sprintf("normalize: embedded spec.json: %v", err))
	}
	var spec specJSON
	if err := json.Unmarshal(raw, &spec); err != nil {
		panic(fmt.Sprintf("normalize: embedded spec.json: %v", err))
	}

	t := &tables{
		mapped:  make(map[rune][]rune, len(spec.Mapped)),
		ignored: setOf(spec.Ignored),
		cm:      setOf(spec.CM),
		nsm:     setOf(spec.NSM),
		nsmMax:  spec.NSMMax,
		fenced:  make(map[rune]string, len(spec.Fenced)),
	}
	for _, m := range spec.Mapped {
		t.mapped[m.from] = m.to
	}
	for _, f := range spec.Fenced {
		t.fenced[f.cp] = f.name
	}

	membership := map[rune]int{}
	for _, g := range spec.Groups {
		grp := &group{
			name:          g.Name,
			restricted:    g.Restricted,
			primary:       setOf(g.Primary),
			secondary:     setOf(g.Secondary),
			cmWhitelisted: g.CM != nil,
		}
		t.groups = append(t.groups, grp)
		for cp := range grp.primary {
			membership[cp]++
		}
		for cp := range grp.secondary {
			membership[cp]++
		}
	}

	t.confused = map[rune][]*group{}
	for _, w := range spec.Wholes {
		type extent struct {
			groups map[*group]struct{}
			order  []*group
			cps    []rune
		}
		var extents []*extent
		for _, cp := range append(append([]rune{}, w.Valid...), w.Confused...) {
			var holders []*group
			for _, g := range t.groups {
				if g.has(cp) {
					holders = append(holders, g)
				}
			}
			var match *extent
			for _, e := range extents {
				if slices.ContainsFunc(holders, func(g *group) bool { _, ok := e.groups[g]; return ok }) {
					match = e
					break
				}
			}
			if match == nil {
				match = &extent{groups: map[*group]struct{}{}}
				extents = append(extents, match)
			}
			match.cps = append(match.cps, cp)
			for _, g := range holders {
				if _, ok := match.groups[g]; !ok {
					match.groups[g] = struct{}{}
					match.order = append(match.order, g)
				}
			}
		}
		confusedSet := setOf(w.Confused)
		for _, e := range extents {
			var complement []*group
			for _, other := range extents {
				for _, g := range other.order {
					if _, ok := e.groups[g]; !ok && !slices.Contains(complement, g) {
						complement = append(complement, g)
					}
				}
			}
			for _, cp := range e.cps {
				if _, ok := confusedSet[cp]; ok {
					t.confused[cp] = complement
				}
			}
		}
	}

	t.valid = make(map[rune]struct{}, len(membership))
	t.unique = map[rune]struct{}{}
	for cp, n := range membership {
		t.valid[cp] = struct{}{}
		if _, ok := t.confused[cp]; !ok && n == 1 {
			t.unique[cp] = struct{}{}
		}
	}
	for cp := range membership {
		for _, part := range nfd([]rune{cp}) {
			t.valid[part] = struct{}{}
		}
	}

	t.emojiRoot = &emojiNode{}
	for _, sequence := range spec.Emoji {
		frontier := []*emojiNode{t.emojiRoot}
		for _, cp := range sequence {
			next := make([]*emojiNode, 0, len(frontier))
			for _, node := range frontier {
				if node.children == nil {
					node.children = map[rune]*emojiNode{}
				}
				child := node.children[cp]
				if child == nil {
					child = &emojiNode{}
					node.children[cp] = child
				}
				next = append(next, child)
			}
			if cp == fe0f {
				frontier = append(frontier, next...)
			} else {
				frontier = next
			}
		}
		for _, node := range frontier {
			node.sequence = sequence
		}
	}
	return t
})
