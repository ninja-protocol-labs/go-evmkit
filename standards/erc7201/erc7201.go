// Package erc7201 computes ERC-7201 namespaced storage locations.
package erc7201

import (
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
)

// Slot returns the root slot of the namespace id: keccak256(abi.encode(uint256(keccak256(id)) - 1)) & ~bytes32(uint256(0xff)).
func Slot(id string) [32]byte {
	n := new(big.Int).SetBytes(core.Keccak256([]byte(id)).Bytes())
	n.Sub(n, big.NewInt(1))

	var word [32]byte
	n.FillBytes(word[:])

	var slot [32]byte
	copy(slot[:], core.Keccak256(word[:]).Bytes())
	slot[31] = 0
	return slot
}
