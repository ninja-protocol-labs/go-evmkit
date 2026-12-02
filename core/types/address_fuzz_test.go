package types

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"

	"github.com/ninja-protocol-labs/go-lib-cryptography/keccak"
)

// go test -run '^$' -fuzz '^FuzzAddressSetBytes$' -fuzztime=10s ./core/types
func FuzzAddressSetBytes(f *testing.F) {
	f.Add(bytes.Repeat([]byte{0xff}, AddressLength), []byte{0x01})
	f.Add(bytes.Repeat([]byte{0xff}, AddressLength), []byte{})
	f.Add([]byte{0x01}, bytes.Repeat([]byte{0xee}, AddressLength))
	f.Add(bytes.Repeat([]byte{0xaa}, 40), bytes.Repeat([]byte{0xbb}, 33))
	f.Add([]byte{}, []byte{})
	f.Fuzz(func(t *testing.T, prev, next []byte) {
		a := NewAddressFromBytes(prev)
		before := a.String()
		snapshot := a.Copy()

		a.SetBytes(next)

		want := make([]byte, AddressLength)
		if len(next) >= AddressLength {
			copy(want, next[len(next)-AddressLength:])
		} else {
			copy(want[AddressLength-len(next):], next)
		}
		if !bytes.Equal(a.Bytes(), want) {
			t.Fatalf("Bytes() = %x, want %x", a.Bytes(), want)
		}
		fresh := NewAddressFromBytes(next)
		if !a.Equal(fresh) || !fresh.Equal(a) {
			t.Fatalf("SetBytes result %s differs from fresh %s", a, fresh)
		}
		if a.String() != fresh.String() {
			t.Fatalf("String() = %s, fresh = %s", a.String(), fresh.String())
		}
		if strings.ToLower(a.String()) != "0x"+hex.EncodeToString(want) {
			t.Fatalf("String() = %s does not encode %x", a.String(), want)
		}
		if a.Copy().String() != a.String() {
			t.Fatalf("Copy().String() = %s, want %s", a.Copy().String(), a.String())
		}
		if a.Big().Cmp(new(big.Int).SetBytes(want)) != 0 {
			t.Fatalf("Big() = %s, want %x", a.Big(), want)
		}
		if a.IsZero() != bytes.Equal(want, make([]byte, AddressLength)) {
			t.Fatalf("IsZero() = %v for %x", a.IsZero(), want)
		}
		if snapshot.String() != before {
			t.Fatalf("Copy taken before SetBytes changed to %s, want %s", snapshot.String(), before)
		}
		if snapshot.Equal(a) != (before == a.String()) {
			t.Fatalf("snapshot.Equal(a) = %v but strings %s vs %s", snapshot.Equal(a), before, a.String())
		}
	})
}

// go test -run '^$' -fuzz '^FuzzAddressChecksum$' -fuzztime=10s ./core/types
func FuzzAddressChecksum(f *testing.F) {
	f.Add(bytes.Repeat([]byte{0xff}, AddressLength))
	f.Add(make([]byte, AddressLength))
	f.Add([]byte{0x5a, 0xae, 0xb6, 0x05, 0x3f, 0x3e, 0x94, 0xc9, 0xb9, 0xa0, 0x9f, 0x33, 0x66, 0x94, 0x35, 0xe7, 0xef, 0x1b, 0xea, 0xed})
	f.Add([]byte{0xde, 0xad})
	f.Fuzz(func(t *testing.T, b []byte) {
		a := NewAddressFromBytes(b)
		s := a.String()
		if len(s) != 2+2*AddressLength || s[:2] != "0x" {
			t.Fatalf("String() = %q has the wrong shape", s)
		}

		lower := hex.EncodeToString(a.Bytes())
		digest := keccak.Hash256([]byte(lower)).Bytes()
		for i := 0; i < len(lower); i++ {
			c := s[2+i]
			nibble := digest[i/2] & 0x0f
			if i%2 == 0 {
				nibble = digest[i/2] >> 4
			}
			switch {
			case lower[i] >= '0' && lower[i] <= '9':
				if c != lower[i] {
					t.Fatalf("digit %d = %q, want %q in %s", i, c, lower[i], s)
				}
			case nibble >= 8:
				if c != lower[i]-('a'-'A') {
					t.Fatalf("letter %d = %q, want upper in %s", i, c, s)
				}
			default:
				if c != lower[i] {
					t.Fatalf("letter %d = %q, want lower in %s", i, c, s)
				}
			}
		}

		for _, form := range []string{s, strings.ToLower(s), "0x" + strings.ToUpper(s[2:]), s[2:], "0X" + s[2:]} {
			parsed, err := NewAddressFromHex(form)
			if err != nil {
				t.Fatalf("NewAddressFromHex(%q): %v", form, err)
			}
			if !parsed.Equal(a) || parsed.String() != s {
				t.Fatalf("NewAddressFromHex(%q) = %s, want %s", form, parsed, s)
			}
			if !IsHexAddress(form) {
				t.Fatalf("IsHexAddress(%q) = false", form)
			}
		}
		if !NewAddressFromBig(a.Big()).Equal(a) {
			t.Fatalf("NewAddressFromBig(Big()) = %s, want %s", NewAddressFromBig(a.Big()), s)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzNewAddressFromHex$' -fuzztime=10s ./core/types
func FuzzNewAddressFromHex(f *testing.F) {
	f.Add("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed")
	f.Add("5aaeb6053f3e94c9b9a09f33669435e7ef1beaed")
	f.Add("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAe")
	f.Add("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAedd")
	f.Add("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAeg")
	f.Add("0x")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		a, err := NewAddressFromHex(s)
		if IsHexAddress(s) != (err == nil) {
			t.Fatalf("IsHexAddress(%q) = %v but NewAddressFromHex err = %v", s, IsHexAddress(s), err)
		}
		if err != nil {
			if a != nil {
				t.Fatalf("NewAddressFromHex(%q) returned %s with error %v", s, a, err)
			}
			return
		}
		trimmed := s
		if len(trimmed) >= 2 && (trimmed[:2] == "0x" || trimmed[:2] == "0X") {
			trimmed = trimmed[2:]
		}
		if !strings.EqualFold(a.String()[2:], trimmed) {
			t.Fatalf("String() = %s does not match input %q", a.String(), s)
		}
		back, err := NewAddressFromHex(a.String())
		if err != nil || !back.Equal(a) {
			t.Fatalf("round trip of %s = %v, %v", a.String(), back, err)
		}
	})
}
