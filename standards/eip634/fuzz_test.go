package eip634

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// go test -run '^$' -fuzz '^FuzzTextRoundTrips$' -fuzztime=10s ./standards/eip634
func FuzzTextRoundTrips(f *testing.F) {
	f.Add(make([]byte, 32), "url", "https://vitalik.ca")
	f.Add([]byte{0x01}, "", "")
	f.Add([]byte{0xff, 0xfe}, "com.twitter", strings.Repeat("ξ", 40))

	f.Fuzz(func(t *testing.T, nodeWord []byte, key, value string) {
		node := types.NewHashFromBytes(nodeWord)
		calldata, err := EncodeText(node, key)
		require.NoError(t, err)
		require.Equal(t, textFn.SelectorBytes(), calldata[:4])
		args, err := abi.Unpack(textFn.Inputs(), calldata[4:])
		require.NoError(t, err)
		require.Equal(t, node.Bytes(), args[0])
		require.Equal(t, key, args[1])

		ret, err := abi.Pack(textFn.Outputs(), value)
		require.NoError(t, err)
		decoded, err := DecodeText(ret)
		require.NoError(t, err)
		require.Equal(t, value, decoded)
	})
}

// go test -run '^$' -fuzz '^FuzzKeyForms$' -fuzztime=10s ./standards/eip634
func FuzzKeyForms(f *testing.F) {
	for _, seed := range []string{"", "avatar", "com.github", "a..b", ".x", "x.", "Avatar", "my-key", "ξ"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, key string) {
		global := true
		for _, r := range key {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				global = false
			}
		}
		require.Equal(t, key != "" && global, IsGlobalKey(key))

		segments := strings.Split(key, ".")
		service := len(segments) > 1
		for _, segment := range segments {
			if segment == "" {
				service = false
			}
		}
		require.Equal(t, service, IsServiceKey(key))
		require.False(t, IsGlobalKey(key) && IsServiceKey(key))
	})
}
