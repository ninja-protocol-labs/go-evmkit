// Package erc5267 is a client for ERC-5267 EIP-712 domain retrieval, mirroring solidity/interfaces/IERC5267.sol.
package erc5267

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5267 = (*ERC5267)(nil)

// IERC5267 is implemented by *ERC5267.
type IERC5267 interface {
	IERC5267Reader
}

// ERC5267 calls any ERC-5267 contract over a Client and holds no address.
type ERC5267 struct {
	*ERC5267Reader
}

// New returns an ERC5267 calling contracts via c.
func New(c rpc.Client) *ERC5267 {
	return &ERC5267{
		ERC5267Reader: NewERC5267Reader(c),
	}
}
