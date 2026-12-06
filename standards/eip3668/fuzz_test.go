package eip3668

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzDecodeOffchainLookupRoundTrips$' -fuzztime=10s ./standards/eip3668
func FuzzDecodeOffchainLookupRoundTrips(f *testing.F) {
	for _, seed := range []string{
		"0x556f1830000000000000000000000000aabbccddeeaabbccddeeaabbccddeeaabbccddee00000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000000c0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000",
		"0x556f1830000000000000000000000000aabbccddeeaabbccddeeaabbccddeeaabbccddee00000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000000001c0f4d4d2f80000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000a0000000000000000000000000000000000000000000000000000000000000003068747470733a2f2f6578616d706c652e636f6d2f676174657761792f7b73656e6465727d2f7b646174617d2e6a736f6e00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000002968747470733a2f2f6578616d706c652e636f6d2f676174657761792f7b73656e6465727d2e6a736f6e0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000400112233000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000004deadbeef00000000000000000000000000000000000000000000000000000000",
	} {
		data, err := encoding.Hex.Decode(seed)
		require.NoError(f, err)
		f.Add(data)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		lookup, err := DecodeOffchainLookup(data)
		if err != nil {
			require.Nil(t, lookup)
			return
		}
		encoded, err := EncodeOffchainLookup(lookup)
		require.NoError(t, err)
		again, err := DecodeOffchainLookup(encoded)
		require.NoError(t, err)
		require.Equal(t, lookup, again)
		canonical, err := EncodeOffchainLookup(again)
		require.NoError(t, err)
		require.Equal(t, encoded, canonical)
	})
}

// go test -run '^$' -fuzz '^FuzzGatewayURLFillsOnlyThePlaceholders$' -fuzztime=10s ./standards/eip3668
func FuzzGatewayURLFillsOnlyThePlaceholders(f *testing.F) {
	f.Add("https://example.com/gateway/{sender}/{data}.json", []byte{0x00, 0x11})
	f.Add("https://x/{sender}{data}{sender}", []byte{})
	f.Add("{{data}}{sender{sender}}", []byte{0xff})

	f.Fuzz(func(t *testing.T, template string, callData []byte) {
		sender := types.MustNewAddressFromHex("0xaabbCCDdeeaABBcCddeeaABbCCDdEeAabBccDDee")
		filled := GatewayURL(template, sender, callData)
		require.NotContains(t, filled, "{sender}")
		require.NotContains(t, filled, "{data}")
		require.Len(t, filled, len(template)+strings.Count(template, "{sender}")*(42-8)+strings.Count(template, "{data}")*(2+2*len(callData)-6))
		require.Equal(t, strings.Count(template, "{sender}"), strings.Count(filled, "0xaabbccddeeaabbccddeeaabbccddeeaabbccddee")-strings.Count(template, "0xaabbccddeeaabbccddeeaabbccddeeaabbccddee"))
	})
}
