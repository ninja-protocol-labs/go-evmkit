// Package erc4494 is a client for ERC-4494 (permit for ERC-721), mirroring IERC4494 on top of the erc721 client.
package erc4494

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var _ IERC4494 = (*ERC4494)(nil)

// IERC4494 mirrors IERC4494, embedding erc721 since ERC-4494 requires ERC-721 (and ERC-165).
type IERC4494 interface {
	erc721.IERC721Metadata
	IERC4494Reader
	IERC4494Writer
}

// ERC4494 calls any ERC-4494 token contract over a Client and holds no contract address.
type ERC4494 struct {
	*erc721.ERC721
	*ERC4494Reader
	*ERC4494Writer
}

// New returns an ERC4494 calling contracts via c.
func New(c rpc.Client) *ERC4494 {
	return &ERC4494{
		ERC721:        erc721.New(c),
		ERC4494Reader: NewERC4494Reader(c),
		ERC4494Writer: NewERC4494Writer(c),
	}
}
