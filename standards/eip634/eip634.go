// Package eip634 is a client for EIP-634 ENS text records, mirroring IERC634 with supportsInterface promoted from *erc165.ERC165.
package eip634

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IERC634 = (*EIP634)(nil)

// IERC634 mirrors IERC634 plus the ERC-165 it requires.
type IERC634 interface {
	erc165.IERC165
	IERC634Reader
}

// EIP634 calls any EIP-634 resolver over a Client and holds no contract address.
type EIP634 struct {
	*erc165.ERC165
	*ERC634Reader
}

// New returns an EIP634 calling resolvers via c.
func New(c rpc.Client) *EIP634 {
	return &EIP634{
		ERC165:       erc165.New(c),
		ERC634Reader: NewERC634Reader(c),
	}
}
