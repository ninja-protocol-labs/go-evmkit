package cbor

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzEncodeOfDecodeIsStable$' -fuzztime=10s ./core/cbor
func FuzzEncodeOfDecodeIsStable(f *testing.F) {
	for _, seed := range [][]byte{
		{0x00}, {0x3b, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, {0xf9, 0x7e, 0x00}, {0xc1, 0x1a, 0x51, 0x4b, 0x67, 0xb0},
		{0xbf, 0x63, 0x46, 0x75, 0x6e, 0xf5, 0x63, 0x41, 0x6d, 0x74, 0x21, 0xff}, {0x5f, 0x42, 0x01, 0x02, 0x43, 0x03, 0x04, 0x05, 0xff},
		{0xd9, 0x01, 0x00, 0x82, 0x63, 0x61, 0x61, 0x61, 0xd8, 0x19, 0x00},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var first any
		if err := Decode(data, &first); err != nil {
			return
		}
		encoded, err := Encode(first)
		if err != nil {
			return
		}
		var second any
		require.NoError(t, Decode(encoded, &second), "%x -> %x", data, encoded)
		again, err := Encode(second)
		require.NoError(t, err)
		require.Equal(t, encoded, again, "%x", data)
		resolved, err := ResolveStringRefs(encoded)
		require.NoError(t, err)
		require.Equal(t, encoded, resolved)
	})
}

// go test -run '^$' -fuzz '^FuzzToJSONIsValidJSON$' -fuzztime=10s ./core/cbor
func FuzzToJSONIsValidJSON(f *testing.F) {
	for _, seed := range [][]byte{
		{0xa1, 0x61, 0x61, 0x01}, {0xc3, 0x41, 0x00}, {0xd6, 0x82, 0x42, 0x01, 0x02, 0x41, 0x03}, {0x62, 0x22, 0x5c},
		{0xd9, 0x01, 0x00, 0x82, 0x63, 0x61, 0x61, 0x61, 0xd8, 0x19, 0x00}, {0xfb, 0x7e, 0x37, 0xe4, 0x3c, 0x88, 0x00, 0x75, 0x9c},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		out, err := ToJSON(data)
		if err != nil {
			require.Nil(t, out)
			return
		}
		require.True(t, json.Valid(out), "%x -> %s", data, out)
		var decoded any
		require.NoError(t, Decode(data, &decoded), "%x converts to JSON but does not decode", data)
	})
}

// go test -run '^$' -fuzz '^FuzzStringRefNamespaceExpandsToTheStrings$' -fuzztime=10s ./core/cbor
func FuzzStringRefNamespaceExpandsToTheStrings(f *testing.F) {
	f.Add([]byte("aaa\x00bbbb\x00aaa\x00c\x00bbbb"))
	f.Add([]byte("x\x00xyz\x00xyz\x00xyz"))

	f.Fuzz(func(t *testing.T, joined []byte) {
		var plain, packed []byte
		var namespace [][]byte
		count := 0
		start := 0
		for i := 0; i <= len(joined) && count < 23; i++ {
			if i < len(joined) && joined[i] != 0 {
				continue
			}
			text := joined[start:i]
			start = i + 1
			if len(text) > 23 {
				text = text[:23]
			}
			item := append([]byte{0x40 | byte(len(text))}, text...)
			plain = append(plain, item...)
			count++
			index := -1
			for j, seen := range namespace {
				if string(seen) == string(item) {
					index = j
				}
			}
			if index >= 0 {
				packed = append(packed, 0xd8, 0x19, byte(index))
				continue
			}
			packed = append(packed, item...)
			if len(text) >= 3 {
				namespace = append(namespace, item)
			}
		}
		plain = append([]byte{0x80 | byte(count)}, plain...)
		packed = append([]byte{0xd9, 0x01, 0x00, 0x80 | byte(count)}, packed...)

		resolved, err := ResolveStringRefs(packed)
		require.NoError(t, err, "%x", packed)
		require.Equal(t, plain, resolved)
		var fromPacked, fromPlain any
		require.NoError(t, Decode(packed, &fromPacked))
		require.NoError(t, Decode(plain, &fromPlain))
		require.Equal(t, fromPlain, fromPacked)
	})
}
