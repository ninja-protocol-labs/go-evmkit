package cbor

import (
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestRFC8949AppendixADecodes(t *testing.T) {
	twoTo64, ok := new(big.Int).SetString("18446744073709551616", 10)
	require.True(t, ok)
	for _, v := range []struct {
		hex  string
		want any
	}{
		{"00", uint64(0)},
		{"01", uint64(1)},
		{"0a", uint64(10)},
		{"17", uint64(23)},
		{"1818", uint64(24)},
		{"1819", uint64(25)},
		{"1864", uint64(100)},
		{"1903e8", uint64(1000)},
		{"1a000f4240", uint64(1000000)},
		{"1b000000e8d4a51000", uint64(1000000000000)},
		{"1bffffffffffffffff", uint64(math.MaxUint64)},
		{"c249010000000000000000", twoTo64},
		{"3bffffffffffffffff", new(big.Int).Neg(twoTo64)},
		{"c349010000000000000000", new(big.Int).Sub(new(big.Int).Neg(twoTo64), big.NewInt(1))},
		{"20", int64(-1)},
		{"29", int64(-10)},
		{"3863", int64(-100)},
		{"3903e7", int64(-1000)},
		{"f90000", 0.0},
		{"f93c00", 1.0},
		{"fb3ff199999999999a", 1.1},
		{"f93e00", 1.5},
		{"f97bff", 65504.0},
		{"fa47c35000", 100000.0},
		{"fa7f7fffff", 3.4028234663852886e+38},
		{"fb7e37e43c8800759c", 1.0e+300},
		{"f90001", 5.960464477539063e-8},
		{"f90400", 0.00006103515625},
		{"f9c400", -4.0},
		{"fbc010666666666666", -4.1},
		{"f97c00", math.Inf(1)},
		{"f9fc00", math.Inf(-1)},
		{"fa7f800000", math.Inf(1)},
		{"faff800000", math.Inf(-1)},
		{"fb7ff0000000000000", math.Inf(1)},
		{"fbfff0000000000000", math.Inf(-1)},
		{"f4", false},
		{"f5", true},
		{"f6", nil},
		{"f7", nil},
		{"f0", SimpleValue(16)},
		{"f8ff", SimpleValue(255)},
		{"d74401020304", Tag{Number: 23, Content: []byte{1, 2, 3, 4}}},
		{"d818456449455446", Tag{Number: 24, Content: []byte("dIETF")}},
		{"d82076687474703a2f2f7777772e6578616d706c652e636f6d", Tag{Number: 32, Content: "http://www.example.com"}},
		{"40", []byte{}},
		{"4401020304", []byte{1, 2, 3, 4}},
		{"60", ""},
		{"6161", "a"},
		{"6449455446", "IETF"},
		{"62225c", "\"\\"},
		{"62c3bc", "ü"},
		{"63e6b0b4", "水"},
		{"64f0908591", "𐅑"},
		{"80", []any{}},
		{"83010203", []any{uint64(1), uint64(2), uint64(3)}},
		{"8301820203820405", []any{uint64(1), []any{uint64(2), uint64(3)}, []any{uint64(4), uint64(5)}}},
		{"a0", map[any]any{}},
		{"a201020304", map[any]any{uint64(1): uint64(2), uint64(3): uint64(4)}},
		{"a26161016162820203", map[any]any{"a": uint64(1), "b": []any{uint64(2), uint64(3)}}},
		{"826161a161626163", []any{"a", map[any]any{"b": "c"}}},
		{"a56161614161626142616361436164614461656145", map[any]any{"a": "A", "b": "B", "c": "C", "d": "D", "e": "E"}},
		{"5f42010243030405ff", []byte{1, 2, 3, 4, 5}},
		{"7f657374726561646d696e67ff", "streaming"},
		{"9fff", []any{}},
		{"9f018202039f0405ffff", []any{uint64(1), []any{uint64(2), uint64(3)}, []any{uint64(4), uint64(5)}}},
		{"9f01820203820405ff", []any{uint64(1), []any{uint64(2), uint64(3)}, []any{uint64(4), uint64(5)}}},
		{"83018202039f0405ff", []any{uint64(1), []any{uint64(2), uint64(3)}, []any{uint64(4), uint64(5)}}},
		{"83019f0203ff820405", []any{uint64(1), []any{uint64(2), uint64(3)}, []any{uint64(4), uint64(5)}}},
		{"bf61610161629f0203ffff", map[any]any{"a": uint64(1), "b": []any{uint64(2), uint64(3)}}},
		{"826161bf61626163ff", []any{"a", map[any]any{"b": "c"}}},
		{"bf6346756ef563416d7421ff", map[any]any{"Fun": true, "Amt": int64(-2)}},
	} {
		data, err := encoding.Hex.Decode(v.hex)
		require.NoError(t, err)
		var got any
		require.NoError(t, Decode(data, &got), v.hex)
		require.Equal(t, v.want, got, v.hex)
	}

	var negativeZero any
	require.NoError(t, Decode([]byte{0xf9, 0x80, 0x00}, &negativeZero))
	require.True(t, math.Signbit(negativeZero.(float64)))
	for _, nan := range []string{"f97e00", "fa7fc00000", "fb7ff8000000000000"} {
		data, err := encoding.Hex.Decode(nan)
		require.NoError(t, err)
		var got any
		require.NoError(t, Decode(data, &got))
		require.True(t, math.IsNaN(got.(float64)), nan)
	}
}

func TestEncodeIsCoreDeterministic(t *testing.T) {
	twoTo64, ok := new(big.Int).SetString("18446744073709551616", 10)
	require.True(t, ok)
	for _, v := range []struct {
		value any
		hex   string
	}{
		{uint64(0), "00"},
		{23, "17"},
		{24, "1818"},
		{1000000, "1a000f4240"},
		{uint64(math.MaxUint64), "1bffffffffffffffff"},
		{twoTo64, "c249010000000000000000"},
		{new(big.Int).Neg(twoTo64), "3bffffffffffffffff"},
		{new(big.Int).Sub(new(big.Int).Neg(twoTo64), big.NewInt(1)), "c349010000000000000000"},
		{big.NewInt(1000), "1903e8"},
		{-1, "20"},
		{-1000, "3903e7"},
		{0.0, "f90000"},
		{math.Copysign(0, -1), "f98000"},
		{1.1, "fb3ff199999999999a"},
		{1.5, "f93e00"},
		{65504.0, "f97bff"},
		{100000.0, "fa47c35000"},
		{1000000.5, "fa49742408"},
		{3.4028234663852886e+38, "fa7f7fffff"},
		{5.960464477539063e-8, "f90001"},
		{math.Inf(1), "f97c00"},
		{math.Inf(-1), "f9fc00"},
		{math.NaN(), "f97e00"},
		{false, "f4"},
		{nil, "f6"},
		{SimpleValue(16), "f0"},
		{Tag{Number: 32, Content: "http://www.example.com"}, "d82076687474703a2f2f7777772e6578616d706c652e636f6d"},
		{[]byte{1, 2, 3, 4}, "4401020304"},
		{"水", "63e6b0b4"},
		{[]any{1, []any{2, 3}, []any{4, 5}}, "8301820203820405"},
		{map[any]any{"b": []any{2, 3}, "a": 1}, "a26161016162820203"},
		{map[any]any{false: 6, "aa": 5, 100: 2, -1: 3, "z": 4, 10: 1}, "a60a011864022003617a0462616105f406"},
	} {
		data, err := Encode(v.value)
		require.NoError(t, err, "%v", v.value)
		require.Equal(t, v.hex, encoding.Hex.Encode(data), "%v", v.value)
	}

	_, err := Encode(make(chan int))
	require.ErrorContains(t, err, "cbor: encode: ")
}

func TestTimeTags(t *testing.T) {
	rfc3339, err := encoding.Hex.Decode("c074323031332d30332d32315432303a30343a30305a")
	require.NoError(t, err)
	var decoded any
	require.NoError(t, Decode(rfc3339, &decoded))
	require.True(t, decoded.(time.Time).Equal(time.Date(2013, time.March, 21, 20, 4, 0, 0, time.UTC)))
	epoch, err := Encode(decoded)
	require.NoError(t, err)
	require.Equal(t, "c11a514b67b0", encoding.Hex.Encode(epoch))

	fractional, err := encoding.Hex.Decode("c1fb41d452d9ec200000")
	require.NoError(t, err)
	require.NoError(t, Decode(fractional, &decoded))
	require.Equal(t, int64(1363896240500), decoded.(time.Time).UnixMilli())
	again, err := Encode(decoded)
	require.NoError(t, err)
	require.Equal(t, fractional, again)
}

func TestDecodeIntoTypedValues(t *testing.T) {
	data, err := encoding.Hex.Decode("a26161016162820203")
	require.NoError(t, err)
	var typed struct {
		A uint64   `cbor:"a"`
		B []uint16 `cbor:"b"`
	}
	require.NoError(t, Decode(data, &typed))
	require.Equal(t, uint64(1), typed.A)
	require.Equal(t, []uint16{2, 3}, typed.B)

	var wrong string
	err = Decode(data, &wrong)
	require.ErrorContains(t, err, "cbor: decode: ")
}

func TestDecodeRejects(t *testing.T) {
	for _, hex := range []string{
		"",
		"0000",
		"1c",
		"1d",
		"1e",
		"1f",
		"3f",
		"df",
		"ff",
		"18",
		"1900",
		"430102",
		"5f6101ff",
		"5f5f4101ffff",
		"5f41",
		"9bffffffffffffffff",
		"bbffffffffffffffff",
		"82",
		"9f01",
		"a2616101616102",
		"a1616101ff",
		"c249",
		"c2a0",
		"6280ff",
		"f818",
		"81818181818181818181818181818181818181818181818181818181818181818100",
	} {
		data, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		var v any
		err = Decode(data, &v)
		require.ErrorContains(t, err, "cbor: decode: ", hex)
		_, err = ToJSON(data)
		require.ErrorContains(t, err, "cbor: toJSON: ", hex)
	}
}
