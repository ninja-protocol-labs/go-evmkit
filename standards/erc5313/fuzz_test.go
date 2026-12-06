package erc5313

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// go test -run '^$' -fuzz '^FuzzDecodeOwner$' -fuzztime=10s ./standards/erc5313
func FuzzDecodeOwner(f *testing.F) {
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Add(append(make([]byte, 12), 0x53, 0x8c, 0x4f, 0x2a, 0xfa, 0x01, 0x29, 0x11, 0x85, 0x1d, 0xad, 0xf0, 0x65, 0x5c, 0xb6, 0x13, 0x77, 0xe7, 0xa8, 0xeb))
	f.Add(append([]byte{0x01}, make([]byte, 31)...))

	f.Fuzz(func(t *testing.T, data []byte) {
		owner, err := DecodeOwner(data)
		if len(data) < 32 {
			require.Error(t, err)
			require.Nil(t, owner)
			return
		}

		clean := true
		for _, b := range data[:12] {
			if b != 0 {
				clean = false
			}
		}
		if !clean {
			require.Error(t, err)
			require.Nil(t, owner)
			return
		}
		if err != nil {
			require.Nil(t, owner)
			return
		}
		require.Equal(t, data[12:32], owner.Bytes())
	})
}
