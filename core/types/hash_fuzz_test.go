package types

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

// go test -run '^$' -fuzz '^FuzzHashSetBytes$' -fuzztime=10s ./core/types
func FuzzHashSetBytes(f *testing.F) {
	f.Add(bytes.Repeat([]byte{0xff}, HashLength), []byte{0x01})
	f.Add(bytes.Repeat([]byte{0xff}, HashLength), []byte{})
	f.Add([]byte{0x01}, bytes.Repeat([]byte{0xee}, HashLength))
	f.Add(bytes.Repeat([]byte{0xaa}, 64), bytes.Repeat([]byte{0xbb}, 45))
	f.Add([]byte{}, []byte{})
	f.Fuzz(func(t *testing.T, prev, next []byte) {
		h := NewHashFromBytes(prev)
		before := h.String()
		snapshot := h.Copy()

		h.SetBytes(next)

		want := make([]byte, HashLength)
		if len(next) >= HashLength {
			copy(want, next[len(next)-HashLength:])
		} else {
			copy(want[HashLength-len(next):], next)
		}
		if !bytes.Equal(h.Bytes(), want) {
			t.Fatalf("Bytes() = %x, want %x", h.Bytes(), want)
		}
		fresh := NewHashFromBytes(next)
		if !h.Equal(fresh) || !fresh.Equal(h) {
			t.Fatalf("SetBytes result %s differs from fresh %s", h, fresh)
		}
		if h.String() != "0x"+hex.EncodeToString(want) {
			t.Fatalf("String() = %s, want 0x%x", h.String(), want)
		}
		if h.Copy().String() != h.String() {
			t.Fatalf("Copy().String() = %s, want %s", h.Copy().String(), h.String())
		}
		if h.Big().Cmp(new(big.Int).SetBytes(want)) != 0 {
			t.Fatalf("Big() = %s, want %x", h.Big(), want)
		}
		if h.IsZero() != bytes.Equal(want, make([]byte, HashLength)) {
			t.Fatalf("IsZero() = %v for %x", h.IsZero(), want)
		}
		if snapshot.String() != before {
			t.Fatalf("Copy taken before SetBytes changed to %s, want %s", snapshot.String(), before)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzNewHashFromHex$' -fuzztime=10s ./core/types
func FuzzNewHashFromHex(f *testing.F) {
	f.Add("0x" + strings.Repeat("ab", HashLength))
	f.Add(strings.Repeat("AB", HashLength))
	f.Add("0x" + strings.Repeat("ab", HashLength-1))
	f.Add("0x" + strings.Repeat("ab", HashLength) + "0")
	f.Add("0x" + strings.Repeat("zz", HashLength))
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		h, err := NewHashFromHex(s)
		if err != nil {
			if h != nil {
				t.Fatalf("NewHashFromHex(%q) returned %s with error %v", s, h, err)
			}
			return
		}
		trimmed := s
		if len(trimmed) >= 2 && (trimmed[:2] == "0x" || trimmed[:2] == "0X") {
			trimmed = trimmed[2:]
		}
		if h.String() != "0x"+strings.ToLower(trimmed) {
			t.Fatalf("String() = %s, want 0x%s", h.String(), strings.ToLower(trimmed))
		}
		back, err := NewHashFromHex(h.String())
		if err != nil || !back.Equal(h) {
			t.Fatalf("round trip of %s = %v, %v", h.String(), back, err)
		}
		if !NewHashFromBig(h.Big()).Equal(h) {
			t.Fatalf("NewHashFromBig(Big()) = %s, want %s", NewHashFromBig(h.Big()), h)
		}
	})
}
