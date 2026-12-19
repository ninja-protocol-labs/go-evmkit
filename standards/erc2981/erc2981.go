// Package erc2981 is a client for ERC-2981 NFT royalties, mirroring IERC2981.sol, with the ERC-165 surface promoted from an embedded *erc165.ERC165.
package erc2981

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IERC2981 = (*ERC2981)(nil)

// IERC2981 mirrors IERC2981.sol, embedding erc165 since ERC-2981 requires ERC-165.
type IERC2981 interface {
	erc165.IERC165
	IERC2981Reader
}

// ERC2981 calls any ERC-2981 contract over a Client and holds no contract address.
type ERC2981 struct {
	*erc165.ERC165
	*ERC2981Reader
}

// New returns an ERC2981 calling contracts via c.
func New(c rpc.Client) *ERC2981 {
	return &ERC2981{
		ERC165:        erc165.New(c),
		ERC2981Reader: NewERC2981Reader(c),
	}
}
