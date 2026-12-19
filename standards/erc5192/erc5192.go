// Package erc5192 is a client for ERC-5192 minimal soulbound NFTs, mirroring IERC5192.sol, with the ERC-721 and ERC-165 surfaces promoted from an embedded *erc721.ERC721.
// While Locked is true every ERC-721 transfer of the token reverts.
package erc5192

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var _ IERC5192 = (*ERC5192)(nil)

// IERC5192 mirrors IERC5192.sol, embedding erc721 since ERC-5192 requires ERC-721 and ERC-165.
type IERC5192 interface {
	erc721.IERC721Metadata
	IERC5192Reader
}

// ERC5192 calls any ERC-5192 token over a Client and holds no contract address.
type ERC5192 struct {
	*erc721.ERC721
	*ERC5192Reader
}

// New returns an ERC5192 calling tokens via c.
func New(c rpc.Client) *ERC5192 {
	return &ERC5192{
		ERC721:        erc721.New(c),
		ERC5192Reader: NewERC5192Reader(c),
	}
}
