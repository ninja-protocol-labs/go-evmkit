package erc165

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// go test -run '^$' -fuzz '^FuzzNewInterfaceID$' -fuzztime=10s ./standards/erc165
func FuzzNewInterfaceID(f *testing.F) {
	f.Add(uint32(0), uint32(0), uint32(0))
	f.Add(uint32(0x01ffc9a7), uint32(0), uint32(0))
	f.Add(uint32(0xffffffff), uint32(0xffffffff), uint32(0x80ac58cd))
	f.Add(uint32(0x12345678), uint32(0x9abcdef0), uint32(0x0fedcba9))
	f.Fuzz(func(t *testing.T, x, y, z uint32) {
		var a, b, c abi.Selector
		binary.BigEndian.PutUint32(a[:], x)
		binary.BigEndian.PutUint32(b[:], y)
		binary.BigEndian.PutUint32(c[:], z)

		id := NewInterfaceID(a, b, c)
		require.Equal(t, x^y^z, binary.BigEndian.Uint32(id[:]))
		require.Equal(t, id, NewInterfaceID(c, a, b))
		require.Equal(t, id, NewInterfaceID(abi.Selector(NewInterfaceID(a, b)), c))
		require.Equal(t, NewInterfaceID(a, b), NewInterfaceID(abi.Selector(id), c))
		require.Equal(t, InterfaceID{}, NewInterfaceID(a, b, c, abi.Selector(id)))
		require.True(t, id.Equal(NewInterfaceID(b, c, a)))
		require.Equal(t, x^y^z == 0x01ffc9a7, id.Equal(IERC165ID))

		s := id.String()
		require.Len(t, s, 10)
		raw, err := encoding.Hex.Decode(s)
		require.NoError(t, err)
		require.Equal(t, id[:], raw)
	})
}
