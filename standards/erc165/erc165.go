// Package erc165 is a client for ERC-165 introspection, mirroring
// solidity/interfaces/IERC165.sol.
package erc165

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC165 = (*ERC165)(nil)

// IERC165 is implemented by *ERC165.
type IERC165 interface {
	IERC165Reader
}

// ERC165 composes the ERC-165 reader for any contract.
type ERC165 struct {
	*ERC165Reader
}

// New returns an ERC165 calling contracts via c.
func New(c rpc.Client) *ERC165 {
	return &ERC165{
		ERC165Reader: NewERC165Reader(c),
	}
}
