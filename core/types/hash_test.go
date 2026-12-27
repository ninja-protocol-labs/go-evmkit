package types

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
)

func TestNewHashFromBytes(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want [HashLength]byte
	}{
		{"exact length", make([]byte, HashLength), [HashLength]byte{}},
		{
			"shorter than length is left-padded",
			[]byte{0x01, 0x02},
			func() [HashLength]byte {
				var b [HashLength]byte
				b[HashLength-2] = 0x01
				b[HashLength-1] = 0x02
				return b
			}(),
		},
		{
			"longer than length keeps trailing bytes",
			append([]byte{0xFF}, make([]byte, HashLength)...),
			[HashLength]byte{},
		},
		{"empty", nil, [HashLength]byte{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHashFromBytes(tt.in)
			if h.bytes != tt.want {
				t.Errorf("got %x want %x", h.bytes, tt.want)
			}
		})
	}
}

func TestNewHashFromHex(t *testing.T) {
	valid := "5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed5aAeb6053F3E94C9b9A09f33"

	tests := []struct {
		name    string
		in      string
		wantErr bool
	}{
		{"with 0x prefix", "0x" + valid, false},
		{"with 0X prefix", "0X" + valid, false},
		{"without prefix", valid, false},
		{"too short", "0x1234", true},
		{"too long", "0x" + valid + "00", true},
		{"invalid hex chars", "0x" + "zz" + valid[2:], true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := NewHashFromHex(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := "0x" + toLowerHex(valid)
			if h.String() != want {
				t.Errorf("got %s want %s", h.String(), want)
			}
		})
	}
}

func toLowerHex(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'F' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

func TestNewHashFromBig(t *testing.T) {
	n := big.NewInt(0x1234)
	h := NewHashFromBig(n)
	want := NewHashFromBytes([]byte{0x12, 0x34})
	if !h.Equal(want) {
		t.Errorf("got %s want %s", h.String(), want.String())
	}
}

func TestIsHexHash(t *testing.T) {
	valid := "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed5aAeb6053F3E94C9b9A09f33"

	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"valid with prefix", valid, true},
		{"valid without prefix", valid[2:], true},
		{"too short", "0x1234", false},
		{"invalid chars", "0xzz" + valid[4:], false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsHexHash(tt.in); got != tt.want {
				t.Errorf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestHashBytes(t *testing.T) {
	in := make([]byte, HashLength)
	in[0] = 0xAB
	h := NewHashFromBytes(in)

	got := h.Bytes()
	if len(got) != HashLength {
		t.Fatalf("length = %d, want %d", len(got), HashLength)
	}
	got[0] = 0xFF
	if h.bytes[0] != 0xAB {
		t.Errorf("Bytes() must return a copy, mutation leaked into Hash")
	}
}

func TestHashIsZero(t *testing.T) {
	var nilHash *Hash
	if !nilHash.IsZero() {
		t.Error("nil hash should be zero")
	}

	zero := NewHashFromBytes(nil)
	if !zero.IsZero() {
		t.Error("all-zero hash should be zero")
	}

	nonZero := NewHashFromBytes([]byte{0x01})
	if nonZero.IsZero() {
		t.Error("non-zero hash reported as zero")
	}
}

func TestHashEqual(t *testing.T) {
	h1 := NewHashFromBytes([]byte{0x01, 0x02})
	h2 := NewHashFromBytes([]byte{0x01, 0x02})
	h3 := NewHashFromBytes([]byte{0x03, 0x04})
	var nilHash *Hash

	if !h1.Equal(h2) {
		t.Error("equal hashes reported as different")
	}
	if h1.Equal(h3) {
		t.Error("different hashes reported as equal")
	}
	if h1.Equal(nilHash) {
		t.Error("non-nil hash equal to nil hash")
	}
	if !nilHash.Equal(nil) {
		t.Error("nil hash should equal nil")
	}
}

func TestHashBig(t *testing.T) {
	h := NewHashFromBytes([]byte{0x01, 0x02})
	want := new(big.Int).SetBytes([]byte{0x01, 0x02})
	if h.Big().Cmp(want) != 0 {
		t.Errorf("got %s want %s", h.Big().String(), want.String())
	}
}

func TestHashStringStable(t *testing.T) {
	h := NewHashFromBytes([]byte{0x01})
	first := h.String()
	second := h.String()
	if first != second {
		t.Errorf("String() mismatch: %s vs %s", first, second)
	}
}

func TestHashSetBytesReplacesValue(t *testing.T) {
	full := bytes.Repeat([]byte{0xff}, HashLength)
	h := NewHashFromBytes(full)
	if got, want := h.String(), "0x"+strings.Repeat("ff", HashLength); got != want {
		t.Fatalf("String() = %s, want %s", got, want)
	}

	h.SetBytes([]byte{0x01})
	want := make([]byte, HashLength)
	want[HashLength-1] = 0x01
	if !bytes.Equal(h.Bytes(), want) {
		t.Errorf("Bytes() after short SetBytes = %x, want %x", h.Bytes(), want)
	}
	if got, want := h.String(), "0x"+strings.Repeat("00", HashLength-1)+"01"; got != want {
		t.Errorf("String() after short SetBytes = %s, want %s", got, want)
	}
	if got := h.Copy().String(); got != h.String() {
		t.Errorf("Copy().String() = %s, want %s", got, h.String())
	}

	h.SetBytes(nil)
	if !h.IsZero() {
		t.Errorf("SetBytes(nil) left %x", h.Bytes())
	}
	if got, want := h.String(), "0x"+strings.Repeat("00", HashLength); got != want {
		t.Errorf("String() after SetBytes(nil) = %s, want %s", got, want)
	}

	h.SetBytes(full)
	if !h.Equal(NewHashFromBytes(full)) || h.String() != "0x"+strings.Repeat("ff", HashLength) {
		t.Errorf("SetBytes(full) = %s", h.String())
	}
}

func TestHashCopyString(t *testing.T) {
	h := NewHashFromBytes([]byte{0x01, 0x02})
	want := h.String()

	c := h.Copy()
	if got := c.String(); got != want {
		t.Errorf("got %s want %s", got, want)
	}

	c.SetBytes([]byte{0x03})
	if h.String() != want {
		t.Errorf("original String() changed to %s after mutating the copy", h.String())
	}
	if c.String() == want {
		t.Error("copy String() did not follow SetBytes")
	}
}

func TestHashConcurrentReads(t *testing.T) {
	h := NewHashFromBytes([]byte{0xab, 0xcd})
	want := "0x" + strings.Repeat("00", HashLength-2) + "abcd"
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				if h.String() != want {
					t.Error("String() changed under concurrent reads")
					return
				}
				_ = h.Bytes()
				_ = h.Copy()
			}
		}()
	}
	wg.Wait()
}

func TestHashArray(t *testing.T) {
	in := make([]byte, HashLength)
	for i := range in {
		in[i] = byte(i + 1)
	}
	h := NewHashFromBytes(in)

	got := h.Array()
	if !bytes.Equal(got[:], in) {
		t.Fatalf("Array() = %x, want %x", got, in)
	}
	got[0] = 0xFF
	if h.bytes[0] != 0x01 {
		t.Errorf("Array() must return a copy, mutation leaked into Hash")
	}
}

func TestHashZeroAllocs(t *testing.T) {
	h1 := NewHashFromBytes([]byte{1, 2, 3})
	h2 := NewHashFromBytes([]byte{1, 2, 3})
	for name, f := range map[string]func(){
		"Array":  func() { _ = h1.Array() },
		"Equal":  func() { _ = h1.Equal(h2) },
		"IsZero": func() { _ = h1.IsZero() },
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s allocates %v times", name, n)
		}
	}
}

func TestHashPointerFormat(t *testing.T) {
	h := MustNewHashFromHex("0xC5D2460186F7233C927E7DB2DCC703C0E500B653CA82273B7BFAD8045D85A470")
	s := "0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470"
	if v := fmt.Sprint(h); v != s {
		t.Errorf("pointer prints %s, not %s", v, s)
	}
	if v := fmt.Sprint((*Hash)(nil)); v != "<nil>" {
		t.Errorf("nil prints %s", v)
	}
}

func TestHashJSON(t *testing.T) {
	h := MustNewHashFromHex("0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470")
	q := `"0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470"`
	in := map[string]any{
		"pointer": h,
		"slice":   []Hash{*h},
		"ptrs":    []*Hash{h, nil},
	}
	s := `{"pointer":` + q + `,"ptrs":[` + q + `,null],"slice":[` + q + `]}`
	b2, err := json.Marshal(in, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}
	if string(b2) != s {
		t.Errorf("json/v2 encodes %s", b2)
	}
	b1, err := jsonv1.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	if string(b1) != s {
		t.Errorf("encoding/json encodes %s", b1)
	}

	var ps []*Hash
	if err := json.Unmarshal([]byte(`[`+q+`,null]`), &ps); err != nil || len(ps) != 2 || !ps[0].Equal(h) || ps[1] != nil {
		t.Errorf("json/v2 decodes %v, %v", ps, err)
	}
	var v Hash
	if err := jsonv1.Unmarshal([]byte(q), &v); err != nil || !v.Equal(h) {
		t.Errorf("encoding/json decodes %s, %v", &v, err)
	}
}

func TestHashUnmarshalTextRejects(t *testing.T) {
	h := MustNewHashFromHex("0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470")
	for _, s := range []string{"", "0x", "0xc5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a4", "0xzz"} {
		v := h.Copy()
		if err := v.UnmarshalText([]byte(s)); err == nil {
			t.Errorf("%q accepted", s)
		}
		if !v.Equal(h) {
			t.Errorf("%q changed the hash to %s", s, v)
		}
	}
}
