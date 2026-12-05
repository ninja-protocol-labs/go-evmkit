package erc7201

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestSlotMatchesKnownLocations(t *testing.T) {
	for _, tc := range []struct {
		id   string
		want string
	}{
		{"example.main", "0x183a6125c38840424c4a85fa12bab2ab606c4b6d0e7cc73c0c06ba5300eab500"},
		{"Uniswap.Calibur.1.0.0", "0x3b86514c5c56b21f08d8e56ab090292e07c2483b3e667a2a45849dcb71368600"},
		{"openzeppelin.storage.ERC20", "0x52c63247e1f47db19d5ce0460030c497f067ca4cebf71ba98eeadabe20bace00"},
		{"openzeppelin.storage.Initializable", "0xf0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a00"},
		{"openzeppelin.storage.Ownable", "0x9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c199300"},
		{"", "0x4318a0031e4d2f411be9017543511db04d79cf580aaff6bae7539a4a49eacc00"},
		{"a", "0xaa6955119ac6db8afacd510d4dc900f542a917fd4d68365a4f3f0cf3f486ab00"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			got := Slot(tc.id)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(got[:]))
		})
	}
}
