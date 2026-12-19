// Package erc7821 is a client for ERC-7821 minimal batch executors, mirroring solidity/ERC7821.sol (Solady v0.1.26).
package erc7821

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC7821 = (*ERC7821)(nil)

// IERC7821 is implemented by *ERC7821.
type IERC7821 interface {
	IERC7821Reader
	IERC7821Writer
}

// ERC7821 calls any ERC-7821 executor over a Client, typically an EIP-7702 delegated EOA, and holds no address.
type ERC7821 struct {
	*ERC7821Reader
	*ERC7821Writer
}

// New returns an ERC7821 calling executors via c.
func New(c rpc.Client) *ERC7821 {
	return &ERC7821{
		ERC7821Reader: NewERC7821Reader(c),
		ERC7821Writer: NewERC7821Writer(c),
	}
}
