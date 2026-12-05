package erc7201

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// go test -run '^$' -fuzz '^FuzzSlotMatchesFormula$' -fuzztime=10s ./standards/erc7201
func FuzzSlotMatchesFormula(f *testing.F) {
	f.Add("example.main")
	f.Add("")
	f.Add("openzeppelin.storage.ERC20")
	f.Add(string([]byte{0x00, 0xff, 0x80}))

	f.Fuzz(func(t *testing.T, id string) {
		inner := new(big.Int).SetBytes(core.Keccak256([]byte(id)).Bytes())
		encoded, err := abi.Pack(abi.NewTypes(abi.Uint256), new(big.Int).Sub(inner, big.NewInt(1)))
		require.NoError(t, err)
		outer := core.Keccak256(encoded).Bytes()
		mask := new(big.Int).Not(big.NewInt(0xff))
		want := new(big.Int).And(new(big.Int).SetBytes(outer), mask)

		got := Slot(id)
		require.Zero(t, want.Cmp(new(big.Int).SetBytes(got[:])))
		require.Zero(t, got[31])
		require.Equal(t, got, Slot(id))
	})
}
