package cbor

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestStringRefSpecExamples(t *testing.T) {
	maps, err := encoding.Hex.Decode("d9010083a34472616e6b0445636f756e741901a1446e616d6548436f636b7461696ca3d819024442617468d81901190138d8190004a3d8190244466f6f64d819011902b3d8190004")
	require.NoError(t, err)
	require.Len(t, maps, 72)
	var decoded any
	require.NoError(t, Decode(maps, &decoded))
	require.Equal(t, []any{
		map[any]any{ByteString("rank"): uint64(4), ByteString("count"): uint64(417), ByteString("name"): []byte("Cocktail")},
		map[any]any{ByteString("rank"): uint64(4), ByteString("count"): uint64(312), ByteString("name"): []byte("Bath")},
		map[any]any{ByteString("rank"): uint64(4), ByteString("count"): uint64(691), ByteString("name"): []byte("Food")},
	}, decoded)
	resolved, err := ResolveStringRefs(maps)
	require.NoError(t, err)
	require.Len(t, resolved, 83)
	require.Equal(t, "83a34472616e6b0445636f756e741901a1446e616d6548436f636b7461696ca3446e616d65444261746845636f756e741901384472616e6b04a3446e616d6544466f6f6445636f756e741902b34472616e6b04", encoding.Hex.Encode(resolved))

	lengths, err := encoding.Hex.Decode("d9010098204131433232324333333341344335353543363636433737374338383843393939436161614362626243636363436464644365656543666666436767674368686843696969436a6a6a436b6b6b436c6c6c436d6d6d436e6e6e436f6f6f437070704371717143727272d819014473737373d8191743727272d8191818")
	require.NoError(t, err)
	require.NoError(t, Decode(lengths, &decoded))
	var want []any
	for _, s := range []string{"1", "222", "333", "4", "555", "666", "777", "888", "999", "aaa", "bbb", "ccc", "ddd", "eee", "fff", "ggg", "hhh", "iii", "jjj", "kkk", "lll", "mmm", "nnn", "ooo", "ppp", "qqq", "rrr", "333", "ssss", "qqq", "rrr", "ssss"} {
		want = append(want, []byte(s))
	}
	require.Equal(t, want, decoded)

	nested, err := encoding.Hex.Decode("d901008563616161d81900d90100836362626263616161d81901d901008263636363d81900d81900")
	require.NoError(t, err)
	require.NoError(t, Decode(nested, &decoded))
	require.Equal(t, []any{"aaa", "aaa", []any{"bbb", "aaa", "aaa"}, []any{"ccc", "ccc"}, "aaa"}, decoded)
	json, err := ToJSON(nested)
	require.NoError(t, err)
	require.Equal(t, `["aaa","aaa",["bbb","aaa","aaa"],["ccc","ccc"],"aaa"]`, string(json))
}

func TestStringRefKeepsByteAndTextStringsApart(t *testing.T) {
	data, err := encoding.Hex.Decode("d90100846361616143616161d81900d81901")
	require.NoError(t, err)
	var decoded any
	require.NoError(t, Decode(data, &decoded))
	require.Equal(t, []any{"aaa", []byte("aaa"), "aaa", []byte("aaa")}, decoded)
}

func TestStringRefRejects(t *testing.T) {
	for _, v := range []struct {
		hex  string
		want string
	}{
		{"d81900", "stringref outside a stringref namespace"},
		{"8243616161d81900", "stringref outside a stringref namespace"},
		{"d90100d81900", "stringref 0 out of 0 strings"},
		{"d901008243616161d81901", "stringref 1 out of 1 strings"},
		{"d9010082426161d81900", "stringref 0 out of 0 strings"},
		{"d90100827f63616161ffd81900", "stringref 0 out of 0 strings"},
		{"d901008243616161d9010081d81900", "stringref 0 out of 0 strings"},
		{"d901008243616161d8196161", "stringref index is not an unsigned integer"},
		{"d901008243616161d81920", "stringref index is not an unsigned integer"},
		{"d901008243616161d8199f00ff", "stringref index is not an unsigned integer"},
		{"d901008243616161d819", "unexpected end of data"},
	} {
		data, err := encoding.Hex.Decode(v.hex)
		require.NoError(t, err, v.hex)
		var decoded any
		err = Decode(data, &decoded)
		require.EqualError(t, err, "cbor: decode: "+v.want, v.hex)
		_, err = ResolveStringRefs(data)
		require.EqualError(t, err, v.want, v.hex)
	}
}

func TestResolveStringRefsLeavesOtherDataAlone(t *testing.T) {
	for _, hex := range []string{
		"00", "1bffffffffffffffff", "c349010000000000000000", "3903e7", "f97e00", "fb7e37e43c8800759c", "f8ff",
		"d82076687474703a2f2f7777772e6578616d706c652e636f6d", "5f42010243030405ff", "7f657374726561646d696e67ff",
		"9f018202039f0405ffff", "bf6346756ef563416d7421ff", "a56161614161626142616361436164614461656145",
	} {
		data, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		resolved, err := ResolveStringRefs(data)
		require.NoError(t, err)
		require.Equal(t, data, resolved, hex)
	}

	bare, err := encoding.Hex.Decode("d9010043616161")
	require.NoError(t, err)
	resolved, err := ResolveStringRefs(bare)
	require.NoError(t, err)
	require.Equal(t, "43616161", encoding.Hex.Encode(resolved))
	embedded, err := encoding.Hex.Decode("d818d9010043616161")
	require.NoError(t, err)
	resolved, err = ResolveStringRefs(embedded)
	require.NoError(t, err)
	require.Equal(t, "d81843616161", encoding.Hex.Encode(resolved))
}

func TestStringRefExpansionIsCapped(t *testing.T) {
	a := append([]byte{0x5a, 0x00, 0x10, 0x00, 0x00}, bytes.Repeat([]byte{'a'}, 1<<20)...)
	b := append([]byte{0x5a, 0x00, 0x0f, 0xff, 0xec}, bytes.Repeat([]byte{'b'}, 1048556)...)
	require.Equal(t, 1<<22, 3*len(a)+len(b))
	atLimit := append([]byte{0xd9, 0x01, 0x00, 0x86}, a...)
	atLimit = append(atLimit, b...)
	atLimit = append(atLimit, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x01)

	resolved, err := ResolveStringRefs(atLimit)
	require.NoError(t, err)
	require.Len(t, resolved, 1+4*len(a)+2*len(b))
	resolved, err = ResolveStringRefs(atLimit)
	require.NoError(t, err)
	require.Len(t, resolved, 1+4*len(a)+2*len(b))

	c := append([]byte{0x5a, 0x00, 0x0f, 0xff, 0xed}, bytes.Repeat([]byte{'c'}, 1048557)...)
	overLimit := append([]byte{0xd9, 0x01, 0x00, 0x86}, a...)
	overLimit = append(overLimit, c...)
	overLimit = append(overLimit, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x01)
	_, err = ResolveStringRefs(overLimit)
	require.EqualError(t, err, "stringrefs expand past 4194304 bytes")
	var decoded any
	require.EqualError(t, Decode(overLimit, &decoded), "cbor: decode: stringrefs expand past 4194304 bytes")
	_, err = ToJSON(overLimit)
	require.EqualError(t, err, "cbor: toJSON: stringrefs expand past 4194304 bytes")
}

func TestStringRefNamespacesShareTheExpansionCap(t *testing.T) {
	a := append([]byte{0x5a, 0x00, 0x10, 0x00, 0x00}, bytes.Repeat([]byte{'a'}, 1<<20)...)
	namespace := append([]byte{0xd9, 0x01, 0x00, 0x83}, a...)
	namespace = append(namespace, 0xd8, 0x19, 0x00, 0xd8, 0x19, 0x00)

	resolved, err := ResolveStringRefs(namespace)
	require.NoError(t, err)
	require.Len(t, resolved, 1+3*len(a))

	two := append([]byte{0x82}, namespace...)
	two = append(two, namespace...)
	require.Greater(t, 4*len(a), 1<<22)
	_, err = ResolveStringRefs(two)
	require.EqualError(t, err, "stringrefs expand past 4194304 bytes")
}
