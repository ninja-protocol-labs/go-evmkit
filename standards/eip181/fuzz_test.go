package eip181

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
)

// go test -run '^$' -fuzz '^FuzzReverseNodeMatchesTheRegistrar$' -fuzztime=10s ./standards/eip181
func FuzzReverseNodeMatchesTheRegistrar(f *testing.F) {
	f.Add(make([]byte, 20))
	f.Add([]byte{0xd8, 0xda, 0x6b, 0xf2, 0x69, 0x64, 0xaf, 0x9d, 0x7e, 0xed, 0x9e, 0x03, 0xe5, 0x34, 0x15, 0xd3, 0x7a, 0xa9, 0x60, 0x45})
	f.Add([]byte{0xff})

	f.Fuzz(func(t *testing.T, raw []byte) {
		addr := types.NewAddressFromBytes(raw)
		name := ReverseName(addr)
		require.Len(t, name, 40+len(".addr.reverse"))
		label, rest, _ := strings.Cut(name, ".")
		require.Equal(t, "addr.reverse", rest)
		require.Equal(t, strings.ToLower(label), label)

		lookup := "0123456789abcdef"
		hexAddr := make([]byte, 40)
		for i, b := range addr.Bytes() {
			hexAddr[2*i], hexAddr[2*i+1] = lookup[b>>4], lookup[b&0xf]
		}
		require.Equal(t, eip137.Subnode(AddrReverseNode(), core.Keccak256(hexAddr)), ReverseNode(addr))
		require.Equal(t, eip137.Namehash(name), ReverseNode(addr))
	})
}

// go test -run '^$' -fuzz '^FuzzSetNameRoundTrips$' -fuzztime=10s ./standards/eip181
func FuzzSetNameRoundTrips(f *testing.F) {
	for _, seed := range []string{"", "vitalik.eth", "ξ.eth", strings.Repeat("a", 64), "\x00", "\xff\xfe"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, name string) {
		calldata, err := EncodeSetName(name)
		require.NoError(t, err)
		require.Equal(t, setNameFn.SelectorBytes(), calldata[:4])
		require.Zero(t, len(calldata[4:])%32)

		decoded, err := DecodeName(calldata[4:])
		require.NoError(t, err)
		require.Equal(t, name, decoded)
	})
}
