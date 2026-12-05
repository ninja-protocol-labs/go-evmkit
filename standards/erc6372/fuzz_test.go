package erc6372

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzDecodersDoNotPanic$' -fuzztime=10s ./standards/erc6372
func FuzzDecodersDoNotPanic(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add([]byte{0x01})

	f.Fuzz(func(t *testing.T, data []byte) {
		clock, err := DecodeClock(data)
		if err != nil {
			require.Zero(t, clock)
		} else {
			require.Less(t, clock, uint64(1<<48))
		}
		mode, err := DecodeClockMode(data)
		if err != nil {
			require.Empty(t, mode)
		}
	})
}

// go test -run '^$' -fuzz '^FuzzParseClockMode$' -fuzztime=10s ./standards/erc6372
func FuzzParseClockMode(f *testing.F) {
	f.Add("mode=blocknumber&from=default")
	f.Add("mode=timestamp")
	f.Add("mode=blocknumber&from=eip155:1")
	f.Add("")
	f.Add("mode=%zz")

	f.Fuzz(func(t *testing.T, s string) {
		got, err := ParseClockMode(s)
		if err != nil {
			require.ErrorIs(t, err, ErrInvalidClockMode)
			require.Nil(t, got)
			return
		}
		require.NotEmpty(t, got.Mode)
		values, err := url.ParseQuery(s)
		require.NoError(t, err)
		require.Equal(t, values.Get("mode"), got.Mode)
		require.Equal(t, values.Get("from"), got.From)
		if got.Mode == ModeBlockNumber {
			require.NotEmpty(t, got.From)
		}
		require.False(t, got.IsBlockNumber() && got.IsTimestamp())
	})
}
