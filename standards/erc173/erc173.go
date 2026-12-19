// Package erc173 is a client for ERC-173 contract ownership, mirroring IERC173.sol, with owner() promoted from an embedded *erc5313.ERC5313 and supportsInterface from *erc165.ERC165.
package erc173

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
)

var _ IERC173 = (*ERC173)(nil)

// IERC173 mirrors IERC173.sol: ERC-5313's owner() plus transferOwnership, and ERC-165 which the spec recommends.
type IERC173 interface {
	erc5313.IERC5313
	erc165.IERC165
	IERC173Writer
}

// ERC173 calls any ERC-173 contract over a Client and holds no contract address.
type ERC173 struct {
	*erc5313.ERC5313
	*erc165.ERC165
	*ERC173Writer
}

// New returns an ERC173 calling contracts via c.
func New(c rpc.Client) *ERC173 {
	return &ERC173{
		ERC5313:      erc5313.New(c),
		ERC165:       erc165.New(c),
		ERC173Writer: NewERC173Writer(c),
	}
}
