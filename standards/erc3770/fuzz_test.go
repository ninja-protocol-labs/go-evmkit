package erc3770

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzParseRoundTrips$' -fuzztime=10s ./standards/erc3770
func FuzzParseRoundTrips(f *testing.F) {
	f.Add("eth:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B")
	f.Add("base:0xab5801a7d398351b8be11c439e05c5b3259aec9b")
	f.Add("TST:0xAB5801A7D398351B8BE11C439E05C5B3259AEC9B")
	f.Add("eth:0xAB5801a7D398351b8bE11C439e05C5B3259aeC9B")
	f.Add("eip155:1:0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B")
	f.Add(":")
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		got, err := Parse(s)
		if err != nil {
			require.Nil(t, got)
			require.True(t, errors.Is(err, ErrInvalidChainAddress))
			return
		}
		id, err := ChainID(got.ShortName)
		require.NoError(t, err)
		require.Equal(t, id, got.ChainID)
		text, err := Format(got.ChainID, got.Address)
		require.NoError(t, err)
		require.Equal(t, got.String(), text)
		again, err := Parse(text)
		require.NoError(t, err)
		require.Equal(t, got, again)
		require.Len(t, s, len(text))
	})
}

// go test -run '^$' -fuzz '^FuzzFormatRoundTrips$' -fuzztime=10s ./standards/erc3770
func FuzzFormatRoundTrips(f *testing.F) {
	f.Add(uint64(1), make([]byte, 20))
	f.Add(uint64(8453), []byte{0xab, 0x58, 0x01})
	f.Add(uint64(18), []byte{0xff})
	f.Add(uint64(0), []byte{})
	f.Fuzz(func(t *testing.T, chainID uint64, raw []byte) {
		address := types.NewAddressFromBytes(raw)
		text, err := Format(chainID, address)
		if err != nil {
			require.ErrorIs(t, err, ErrUnknownChainID)
			_, err = ShortName(chainID)
			require.ErrorIs(t, err, ErrUnknownChainID)
			return
		}
		got, err := Parse(text)
		require.NoError(t, err)
		require.Equal(t, chainID, got.ChainID)
		require.True(t, address.Equal(got.Address))
		require.Equal(t, text, got.String())
	})
}
