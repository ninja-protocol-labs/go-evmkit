// Package normalize implements ENSIP-15 ENS name normalization (Unicode 17.0.0) over the official spec.json and nf.json data.
package normalize

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// UnicodeVersion is the Unicode version of the embedded ENSIP-15 data.
const UnicodeVersion = "17.0.0"

const (
	labelTypeASCII = "ASCII"
	labelTypeEmoji = "Emoji"
	labelTypeGreek = "Greek"
)

// Label is one dot-separated label of a name after normalization.
type Label struct {
	// Input is the label as given.
	Input string
	// Output is the normalized label, empty when Err is set.
	Output string
	// Type is "ASCII", "Emoji", or the name of the group the text belongs to, empty when Err is set.
	Type string
	// Restricted reports whether the group is an excluded or limited-use script.
	Restricted bool
	// Emoji reports whether the label contains an emoji.
	Emoji bool
	// Err is why the label cannot be normalized, nil when it can.
	Err error
}

type token struct {
	emoji bool
	cps   []rune
}

// Normalize returns the ENSIP-15 normalized form of name, the form namehash must be computed over.
func Normalize(name string) (string, error) {
	labels, err := split(name, false)
	if err != nil {
		return "", err
	}
	return join(labels)
}

// Beautify normalizes name but keeps emoji presentation (FE0F) and writes ξ as Ξ outside Greek labels, for display only.
func Beautify(name string) (string, error) {
	labels, err := split(name, true)
	if err != nil {
		return "", err
	}
	for i := range labels {
		if labels[i].Err == nil && labels[i].Type != labelTypeGreek {
			labels[i].Output = strings.ReplaceAll(labels[i].Output, "ξ", "Ξ")
		}
	}
	return join(labels)
}

// Split normalizes every label of name independently, reporting each label's type or error, and an empty name has no labels.
func Split(name string) ([]Label, error) {
	return split(name, false)
}

func join(labels []Label) (string, error) {
	outputs := make([]string, len(labels))
	for i, l := range labels {
		if l.Err != nil {
			if len(labels) == 1 {
				return "", fmt.Errorf("normalize: %w", l.Err)
			}
			input := []rune(l.Input)
			if len(input) > 63 {
				input = slices.Concat(input[:31], []rune{'…'}, input[len(input)-31:])
			}
			return "", fmt.Errorf("normalize: label %d %q: %w", i, string(input), l.Err)
		}
		outputs[i] = l.Output
	}
	return strings.Join(outputs, "."), nil
}

func split(name string, keepFE0F bool) ([]Label, error) {
	if !utf8.ValidString(name) {
		return nil, fmt.Errorf("normalize: %w", ErrInvalidUTF8)
	}
	if name == "" {
		return []Label{}, nil
	}
	t := loadTables()
	inputs := strings.Split(name, ".")
	labels := make([]Label, len(inputs))
	for i, input := range inputs {
		labels[i] = t.label(input, keepFE0F)
	}
	return labels, nil
}

func (t *tables) label(input string, keepFE0F bool) Label {
	l := Label{Input: input}

	cps := []rune(input)
	var tokens []token
	var chars []rune
	for i := 0; i < len(cps); {
		var sequence []rune
		end := i
		node := t.emojiRoot
		for j := i; j < len(cps); j++ {
			node = node.children[cps[j]]
			if node == nil {
				break
			}
			if node.sequence != nil {
				sequence, end = node.sequence, j+1
			}
		}
		if sequence != nil {
			if len(chars) > 0 {
				tokens = append(tokens, token{cps: nfc(chars)})
				chars = nil
			}
			out := slices.Clone(sequence)
			if !keepFE0F {
				out = slices.DeleteFunc(out, func(cp rune) bool { return cp == fe0f })
			}
			tokens = append(tokens, token{emoji: true, cps: out})
			i = end
			continue
		}
		cp := cps[i]
		i++
		if _, ok := t.valid[cp]; ok {
			chars = append(chars, cp)
		} else if mapped, ok := t.mapped[cp]; ok {
			chars = append(chars, mapped...)
		} else if _, ok := t.ignored[cp]; !ok {
			l.Err = fmt.Errorf("%w: U+%04X", ErrDisallowedCharacter, cp)
			return l
		}
	}
	if len(chars) > 0 {
		tokens = append(tokens, token{cps: nfc(chars)})
	}
	if len(tokens) == 0 {
		l.Err = ErrEmptyLabel
		return l
	}

	var norm, text []rune
	for _, tok := range tokens {
		norm = append(norm, tok.cps...)
		if tok.emoji {
			l.Emoji = true
		} else {
			text = append(text, tok.cps...)
		}
	}
	last := -1
	for i, cp := range norm {
		if cp == '_' {
			last = i
		}
	}
	if last > 0 && slices.ContainsFunc(norm[:last], func(cp rune) bool { return cp != '_' }) {
		l.Err = ErrUnderscorePlacement
		return l
	}

	if !l.Emoji && !slices.ContainsFunc(norm, func(cp rune) bool { return cp >= 0x80 }) {
		if len(norm) >= 4 && norm[2] == '-' && norm[3] == '-' {
			l.Err = fmt.Errorf("%w: %q", ErrLabelExtension, string(norm[:4]))
			return l
		}
		l.Type, l.Output = labelTypeASCII, string(norm)
		return l
	}
	if len(text) == 0 {
		l.Type, l.Output = labelTypeEmoji, string(norm)
		return l
	}

	if _, ok := t.cm[norm[0]]; ok {
		l.Err = fmt.Errorf("%w: leading U+%04X", ErrCombiningMarkPlacement, norm[0])
		return l
	}
	for _, tok := range tokens[1:] {
		if tok.emoji {
			continue
		}
		if _, ok := t.cm[tok.cps[0]]; ok {
			l.Err = fmt.Errorf("%w: emoji + U+%04X", ErrCombiningMarkPlacement, tok.cps[0])
			return l
		}
	}

	if name, ok := t.fenced[norm[0]]; ok {
		l.Err = fmt.Errorf("%w: leading %s", ErrFencedPlacement, name)
		return l
	}
	fencedEnd, prevFenced := -1, ""
	for i := 1; i < len(norm); i++ {
		name, ok := t.fenced[norm[i]]
		if !ok {
			continue
		}
		if fencedEnd == i {
			l.Err = fmt.Errorf("%w: %s + %s", ErrFencedPlacement, prevFenced, name)
			return l
		}
		fencedEnd, prevFenced = i+1, name
	}
	if fencedEnd == len(norm) {
		l.Err = fmt.Errorf("%w: trailing %s", ErrFencedPlacement, prevFenced)
		return l
	}

	unique := make([]rune, 0, len(text))
	seen := map[rune]struct{}{}
	for _, cp := range text {
		if _, ok := seen[cp]; !ok {
			seen[cp] = struct{}{}
			unique = append(unique, cp)
		}
	}

	groups := t.groups
	for _, cp := range unique {
		var holders []*group
		for _, g := range groups {
			if g.has(cp) {
				holders = append(holders, g)
			}
		}
		if len(holders) == 0 {
			if !slices.ContainsFunc(t.groups, func(g *group) bool { return g.has(cp) }) {
				l.Err = fmt.Errorf("%w: U+%04X", ErrDisallowedCharacter, cp)
			} else if owner := slices.IndexFunc(t.groups, func(o *group) bool { _, ok := o.primary[cp]; return ok }); owner >= 0 {
				l.Err = fmt.Errorf("%w: %s + %s U+%04X", ErrIllegalMixture, groups[0].name, t.groups[owner].name, cp)
			} else {
				l.Err = fmt.Errorf("%w: %s + U+%04X", ErrIllegalMixture, groups[0].name, cp)
			}
			return l
		}
		groups = holders
		if len(groups) == 1 {
			break
		}
	}
	g := groups[0]

	for _, cp := range text {
		if g.has(cp) {
			continue
		}
		if owner := slices.IndexFunc(t.groups, func(o *group) bool { _, ok := o.primary[cp]; return ok }); owner >= 0 {
			l.Err = fmt.Errorf("%w: %s + %s U+%04X", ErrIllegalMixture, g.name, t.groups[owner].name, cp)
		} else {
			l.Err = fmt.Errorf("%w: %s + U+%04X", ErrIllegalMixture, g.name, cp)
		}
		return l
	}
	if !g.cmWhitelisted {
		decomposed := nfd(text)
		for i := 1; i < len(decomposed); i++ {
			if _, ok := t.nsm[decomposed[i]]; !ok {
				continue
			}
			j := i + 1
			for ; j < len(decomposed); j++ {
				cp := decomposed[j]
				if _, ok := t.nsm[cp]; !ok {
					break
				}
				if slices.Contains(decomposed[i:j], cp) {
					l.Err = fmt.Errorf("%w: U+%04X", ErrDuplicateNSM, cp)
					return l
				}
			}
			if j-i > t.nsmMax {
				l.Err = fmt.Errorf("%w: %q (%d/%d)", ErrExcessiveNSM, string(decomposed[i-1:j]), j-i, t.nsmMax)
				return l
			}
			i = j
		}
	}

	var maker []*group
	var shared []rune
	started, confusable := false, true
	for _, cp := range unique {
		if _, ok := t.unique[cp]; ok {
			confusable = false
			break
		}
		complement, ok := t.confused[cp]
		if !ok {
			shared = append(shared, cp)
			continue
		}
		if !started {
			maker, started = slices.Clone(complement), true
		} else {
			maker = slices.DeleteFunc(maker, func(other *group) bool { return !slices.Contains(complement, other) })
		}
		if len(maker) == 0 {
			confusable = false
			break
		}
	}
	if confusable {
		for _, other := range maker {
			if !slices.ContainsFunc(shared, func(cp rune) bool { return !other.has(cp) }) {
				l.Err = fmt.Errorf("%w: %s/%s", ErrWholeConfusable, g.name, other.name)
				return l
			}
		}
	}

	l.Type, l.Restricted, l.Output = g.name, g.restricted, string(norm)
	return l
}
