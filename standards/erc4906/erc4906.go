// Package erc4906 is a client for ERC-4906 NFT metadata updates, mirroring IERC4906.sol, with the ERC-721 and ERC-165 surfaces promoted from an embedded *erc721.ERC721.
// MetadataUpdate and BatchMetadataUpdate events are read with the Extract functions.
package erc4906

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

// IERC4906 mirrors IERC4906.sol, which adds only events to IERC721 and IERC165, and embeds IERC721Metadata because metadata is what it signals.
type IERC4906 interface {
	erc721.IERC721Metadata
}

var _ IERC4906 = (*ERC4906)(nil)

// ERC4906 calls any ERC-4906 token over a Client and holds no contract address.
type ERC4906 struct {
	*erc721.ERC721
}

// New returns an ERC4906 calling tokens via c.
func New(c rpc.Client) *ERC4906 {
	return &ERC4906{
		ERC721: erc721.New(c),
	}
}
