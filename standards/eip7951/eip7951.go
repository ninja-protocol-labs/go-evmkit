// Package eip7951 calls the P256VERIFY precompile (secp256r1 ECDSA verification at 0x100, which supersedes RIP-7212) and mirrors it offchain.
package eip7951

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEIP7951 = (*EIP7951)(nil)

// IEIP7951 is the P256VERIFY precompile's surface.
type IEIP7951 interface {
	IEIP7951Reader
}

// EIP7951 calls P256VERIFY over a Client.
type EIP7951 struct {
	*EIP7951Reader
}

// New returns an EIP7951 calling the precompile via c.
func New(c rpc.Client) *EIP7951 {
	return &EIP7951{
		EIP7951Reader: NewEIP7951Reader(c),
	}
}
