// Package eip1014 computes the deterministic contract address that the EIP-1014 CREATE2 opcode produces.
package eip1014

import (
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"slices"
)

// Address returns the CREATE2 address keccak256(0xff ++ deployer ++ salt ++ keccak256(initCode))[12:] from EIP-1014.
func Address(deployer *types.Address, salt [32]byte, initCode []byte) *types.Address {
	a, h := deployer.Array(), core.Keccak256(initCode).Array()
	d := core.Keccak256(slices.Concat([]byte{0xff}, a[:], salt[:], h[:])).Array()
	return types.NewAddressFromBytes(d[12:])
}
