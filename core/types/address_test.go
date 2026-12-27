package types

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"fmt"
	"math/big"
	"sync"
	"testing"
)

func TestNewAddressFromBytes(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		want [AddressLength]byte
	}{
		{"exact length", make([]byte, AddressLength), [AddressLength]byte{}},
		{
			"shorter than length is left-padded",
			[]byte{0x01, 0x02},
			[AddressLength]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x01, 0x02},
		},
		{
			"longer than length keeps trailing bytes",
			append([]byte{0xFF}, make([]byte, AddressLength)...),
			[AddressLength]byte{},
		},
		{"empty", nil, [AddressLength]byte{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := NewAddressFromBytes(tt.in)
			if a.bytes != tt.want {
				t.Errorf("got %x want %x", a.bytes, tt.want)
			}
		})
	}
}

func TestNewAddressFromHex(t *testing.T) {
	valid := "5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"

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
			a, err := NewAddressFromHex(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if a.String() != "0x"+valid {
				t.Errorf("got %s want %s", a.String(), "0x"+valid)
			}
		})
	}
}

func TestNewAddressFromBig(t *testing.T) {
	n := big.NewInt(0x1234)
	a := NewAddressFromBig(n)
	want := NewAddressFromBytes([]byte{0x12, 0x34})
	if !a.Equal(want) {
		t.Errorf("got %s want %s", a.String(), want.String())
	}
}

func TestIsHexAddress(t *testing.T) {
	valid := "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"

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
			if got := IsHexAddress(tt.in); got != tt.want {
				t.Errorf("got %v want %v", got, tt.want)
			}
		})
	}
}

func TestAddressBytes(t *testing.T) {
	in := make([]byte, AddressLength)
	in[0] = 0xAB
	a := NewAddressFromBytes(in)

	got := a.Bytes()
	if len(got) != AddressLength {
		t.Fatalf("length = %d, want %d", len(got), AddressLength)
	}
	got[0] = 0xFF
	if a.bytes[0] != 0xAB {
		t.Errorf("Bytes() must return a copy, mutation leaked into Address")
	}
}

func TestAddressIsZero(t *testing.T) {
	var nilAddr *Address
	if !nilAddr.IsZero() {
		t.Error("nil address should be zero")
	}

	zero := NewAddressFromBytes(nil)
	if !zero.IsZero() {
		t.Error("all-zero address should be zero")
	}

	nonZero := NewAddressFromBytes([]byte{0x01})
	if nonZero.IsZero() {
		t.Error("non-zero address reported as zero")
	}
}

func TestAddressEqual(t *testing.T) {
	a1 := NewAddressFromBytes([]byte{0x01, 0x02})
	a2 := NewAddressFromBytes([]byte{0x01, 0x02})
	a3 := NewAddressFromBytes([]byte{0x03, 0x04})
	var nilAddr *Address

	if !a1.Equal(a2) {
		t.Error("equal addresses reported as different")
	}
	if a1.Equal(a3) {
		t.Error("different addresses reported as equal")
	}
	if a1.Equal(nilAddr) {
		t.Error("non-nil address equal to nil address")
	}
	if !nilAddr.Equal(nil) {
		t.Error("nil address should equal nil")
	}
}

func TestAddressBig(t *testing.T) {
	a := NewAddressFromBytes([]byte{0x01, 0x02})
	want := new(big.Int).SetBytes([]byte{0x01, 0x02})
	if a.Big().Cmp(want) != 0 {
		t.Errorf("got %s want %s", a.Big().String(), want.String())
	}
}

func TestAddressStringChecksum(t *testing.T) {
	vectors := []string{
		"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed",
		"0xfB6916095ca1df60bB79Ce92cE3Ea74c37c5d359",
		"0xdbF03B407c01E7cD3CBea99509d93f8DDDC8C6FB",
		"0xD1220A0cf47c7B9Be7A2E6BA89F429762e7b9aDb",
		"0x52908400098527886E0F7030069857D2E4169EE7",
		"0x8617E340B3D01FA5F11F306F4090FD50E238070D",
		"0xde709f2102306220921060314715629080e2fb77",
		"0x27b1fdb04752bbc536007a920d24acb045561c26",
	}

	for _, v := range vectors {
		a, err := NewAddressFromHex(v)
		if err != nil {
			t.Fatalf("%s: %v", v, err)
		}
		if got := a.String(); got != v {
			t.Errorf("got %s want %s", got, v)
		}
	}
}

func TestAddressStringStable(t *testing.T) {
	a := NewAddressFromBytes([]byte{0x01})
	first := a.String()
	second := a.String()
	if first != second {
		t.Errorf("String() mismatch: %s vs %s", first, second)
	}
}

func TestAddressSetBytesReplacesValue(t *testing.T) {
	full := bytes.Repeat([]byte{0xff}, AddressLength)
	a := NewAddressFromBytes(full)
	if got, want := a.String(), "0xFFfFfFffFFfffFFfFFfFFFFFffFFFffffFfFFFfF"; got != want {
		t.Fatalf("String() = %s, want %s", got, want)
	}

	a.SetBytes([]byte{0x01})
	want := make([]byte, AddressLength)
	want[AddressLength-1] = 0x01
	if !bytes.Equal(a.Bytes(), want) {
		t.Errorf("Bytes() after short SetBytes = %x, want %x", a.Bytes(), want)
	}
	if got, want := a.String(), "0x0000000000000000000000000000000000000001"; got != want {
		t.Errorf("String() after short SetBytes = %s, want %s", got, want)
	}
	if got := a.Copy().String(); got != a.String() {
		t.Errorf("Copy().String() = %s, want %s", got, a.String())
	}

	a.SetBytes(nil)
	if !a.IsZero() {
		t.Errorf("SetBytes(nil) left %x", a.Bytes())
	}
	if got, want := a.String(), "0x0000000000000000000000000000000000000000"; got != want {
		t.Errorf("String() after SetBytes(nil) = %s, want %s", got, want)
	}

	a.SetBytes(full)
	if !a.Equal(NewAddressFromBytes(full)) || a.String() != "0xFFfFfFffFFfffFFfFFfFFFFFffFFFffffFfFFFfF" {
		t.Errorf("SetBytes(full) = %s", a.String())
	}
}

func TestAddressConcurrentReads(t *testing.T) {
	a := MustNewAddressFromHex("0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed")
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for range 100 {
				if a.String() != "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed" {
					t.Error("String() changed under concurrent reads")
					return
				}
				_ = a.Bytes()
				_ = a.Copy()
			}
		})
	}
	wg.Wait()
}

func TestMustNewAddressFromHex(t *testing.T) {
	valid := "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"
	a := MustNewAddressFromHex(valid)
	if a.String() != valid {
		t.Errorf("got %s want %s", a.String(), valid)
	}
}

func TestMustNewAddressFromHexPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for invalid hex, got none")
		}
	}()
	MustNewAddressFromHex("not an address")
}

func TestAddressCopy(t *testing.T) {
	a := NewAddressFromBytes([]byte{0x01, 0x02})
	c := a.Copy()

	if !a.Equal(c) {
		t.Fatalf("copy has different bytes: %s vs %s", a.String(), c.String())
	}

	c.SetBytes([]byte{0x03, 0x04})
	if a.Equal(c) {
		t.Error("mutating the copy affected the original")
	}

	a2 := NewAddressFromBytes([]byte{0x05, 0x06})
	c2 := a2.Copy()
	a2.SetBytes([]byte{0x07, 0x08})
	if a2.Equal(c2) {
		t.Error("mutating the original affected the copy")
	}
}

func TestAddressCopyString(t *testing.T) {
	a := NewAddressFromBytes([]byte{0x01, 0x02})
	want := a.String()

	c := a.Copy()
	if got := c.String(); got != want {
		t.Errorf("got %s want %s", got, want)
	}

	c.SetBytes([]byte{0x03})
	if a.String() != want {
		t.Errorf("original String() changed to %s after mutating the copy", a.String())
	}
	if c.String() == want {
		t.Error("copy String() did not follow SetBytes")
	}
}

func TestZeroAddress(t *testing.T) {
	z := ZeroAddress()
	if !z.IsZero() {
		t.Error("ZeroAddress() is not the zero address")
	}

	z.SetBytes([]byte{0x01})
	if ZeroAddress().Equal(z) {
		t.Error("ZeroAddress() returned a shared, mutable instance")
	}
}

func TestDeadAddress(t *testing.T) {
	want := "0x000000000000000000000000000000000000dEaD"
	d := DeadAddress()
	if d.String() != want {
		t.Errorf("got %s want %s", d.String(), want)
	}

	d.SetBytes([]byte{0x01})
	if DeadAddress().Equal(d) {
		t.Error("DeadAddress() returned a shared, mutable instance")
	}
}

func TestAddressArray(t *testing.T) {
	in := make([]byte, AddressLength)
	for i := range in {
		in[i] = byte(i + 1)
	}
	a := NewAddressFromBytes(in)

	got := a.Array()
	if !bytes.Equal(got[:], in) {
		t.Fatalf("Array() = %x, want %x", got, in)
	}
	got[0] = 0xFF
	if a.bytes[0] != 0x01 {
		t.Errorf("Array() must return a copy, mutation leaked into Address")
	}
}

func TestAddressZeroAllocs(t *testing.T) {
	a := NewAddressFromBytes([]byte{1, 2, 3})
	b := NewAddressFromBytes([]byte{1, 2, 3})
	for name, f := range map[string]func(){
		"Array":  func() { _ = a.Array() },
		"Equal":  func() { _ = a.Equal(b) },
		"IsZero": func() { _ = a.IsZero() },
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s allocates %v times", name, n)
		}
	}
}

func TestAddressPointerFormat(t *testing.T) {
	a := MustNewAddressFromHex("0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed")
	s := "0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"
	if v := fmt.Sprint(a); v != s {
		t.Errorf("pointer prints %s, not %s", v, s)
	}
	if v := fmt.Sprint((*Address)(nil)); v != "<nil>" {
		t.Errorf("nil prints %s", v)
	}
}

func TestAddressJSON(t *testing.T) {
	a := MustNewAddressFromHex("0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed")
	q := `"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed"`
	in := map[string]any{
		"pointer": a,
		"slice":   []Address{*a, *a},
		"ptrs":    []*Address{a, nil},
	}
	s := `{"pointer":` + q + `,"ptrs":[` + q + `,null],"slice":[` + q + `,` + q + `]}`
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

	var v Address
	if err := json.Unmarshal([]byte(q), &v); err != nil || !v.Equal(a) {
		t.Errorf("json/v2 decodes %s, %v", &v, err)
	}
	var ps []*Address
	if err := json.Unmarshal([]byte(`[`+q+`,null]`), &ps); err != nil || len(ps) != 2 || !ps[0].Equal(a) || ps[1] != nil {
		t.Errorf("json/v2 decodes %v, %v", ps, err)
	}
	var out1 Address
	if err := jsonv1.Unmarshal([]byte(`"5aaeb6053f3e94c9b9a09f33669435e7ef1beaed"`), &out1); err != nil || !out1.Equal(a) {
		t.Errorf("encoding/json decodes %s, %v", &out1, err)
	}
}

func TestAddressUnmarshalTextRejects(t *testing.T) {
	a := MustNewAddressFromHex("0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed")
	for _, s := range []string{"", "0x", "0x5aaeb6053f3e94c9b9a09f33669435e7ef1bea", "0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed00", "0xzz", `"0x5aaeb6053f3e94c9b9a09f33669435e7ef1beaed"`} {
		v := a.Copy()
		if err := v.UnmarshalText([]byte(s)); err == nil {
			t.Errorf("%q accepted", s)
		}
		if !v.Equal(a) {
			t.Errorf("%q changed the address to %s", s, v)
		}
	}
	if err := json.Unmarshal([]byte(`123`), new(Address)); err == nil {
		t.Error("number accepted")
	}
}
