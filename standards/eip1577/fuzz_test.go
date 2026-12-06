package eip1577

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzSplitContenthashRoundTrips$' -fuzztime=10s ./standards/eip1577
func FuzzSplitContenthashRoundTrips(f *testing.F) {
	f.Add([]byte{0xe3, 0x01, 0x01, 0x70, 0x12, 0x02, 0xaa, 0xbb})
	f.Add([]byte{0xe4, 0x01, 0x01, 0xfa, 0x01, 0x1b, 0x00})
	f.Add([]byte{0xe5, 0x01, 0x01, 0x70, 0x00, 0x01, 0x61})
	f.Add([]byte{0x80, 0x00})

	f.Fuzz(func(t *testing.T, data []byte) {
		split, err := SplitContenthash(data)
		if err != nil {
			require.ErrorIs(t, err, ErrInvalidContenthash)
			require.Nil(t, split)
			return
		}
		require.Equal(t, data, split.Bytes())

		text, err := FormatContenthash(data)
		if err != nil {
			require.ErrorIs(t, err, ErrUnsupportedCodec)
			return
		}
		parsed, err := ParseContenthash(text)
		require.NoError(t, err, text)
		require.Equal(t, data, parsed)
	})
}

// go test -run '^$' -fuzz '^FuzzParseContenthashRoundTrips$' -fuzztime=10s ./standards/eip1577
func FuzzParseContenthashRoundTrips(f *testing.F) {
	for _, seed := range []string{
		"ipfs://QmRAQB6YaCyidP37UdDnjFY5vQuiBrcqdyoW1CuDgwxkD4",
		"ipfs://bafkreibj6lixxzqtsb45ysdjnupvqkufgdvzqbnvmhw2kf7cfkesy7r7d4",
		"ipfs://zdj7WYFeYXcRgTKW6M3DNBQbdNeYd79uQ2yWJD2g1HtWPXeNz",
		"bzz://d1de9994b4d039f6548d191eb26786769f580809256b4685ef316805265ea162",
		"ipns://x",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, uri string) {
		data, err := ParseContenthash(uri)
		if err != nil {
			require.Nil(t, data)
			return
		}
		text, err := FormatContenthash(data)
		require.NoError(t, err, "%q -> %x", uri, data)
		again, err := ParseContenthash(text)
		require.NoError(t, err, text)
		require.Equal(t, data, again)
	})
}
