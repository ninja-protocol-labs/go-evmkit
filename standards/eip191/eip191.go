// Package eip191 implements the EIP-191 personal-sign message digest.
package eip191

import (
	"slices"
	"strconv"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// eip191Prefix is the personal-sign prefix defined by EIP-191.
const eip191Prefix = "\x19Ethereum Signed Message:\n"

// Hash returns keccak256 of msg behind the EIP-191 personal message prefix plus len(msg), the digest wallets sign for personal_sign.
func Hash(msg []byte) *types.Hash {
	var n [20]byte
	return core.Keccak256(slices.Concat([]byte(eip191Prefix), strconv.AppendInt(n[:0], int64(len(msg)), 10), msg))
}
