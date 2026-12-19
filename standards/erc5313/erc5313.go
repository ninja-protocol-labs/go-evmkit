// Package erc5313 is a client for ERC-5313 light contract ownership, mirroring IERC5313.sol: a single owner() read with no ERC-165 id.
package erc5313

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5313 = (*ERC5313)(nil)

// IERC5313 mirrors IERC5313.sol.
type IERC5313 interface {
	IERC5313Reader
}

// ERC5313 calls any ERC-5313 contract over a Client and holds no contract address.
type ERC5313 struct {
	*ERC5313Reader
}

// New returns an ERC5313 calling contracts via c.
func New(c rpc.Client) *ERC5313 {
	return &ERC5313{
		ERC5313Reader: NewERC5313Reader(c),
	}
}
