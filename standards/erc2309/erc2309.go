// Package erc2309 is a client for ERC-2309 consecutive transfers, mirroring IERC2309.sol; the ERC-721 surface is promoted from an embedded
// *erc721.ERC721, and ConsecutiveTransfer events are read with ExtractConsecutiveTransfers.
package erc2309

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

// IERC2309 mirrors IERC2309.sol, which adds only the ConsecutiveTransfer event to ERC-721, so it embeds IERC721Metadata.
type IERC2309 interface {
	erc721.IERC721Metadata
}

var _ IERC2309 = (*ERC2309)(nil)

// ERC2309 calls any ERC-2309 token over a Client; it holds no contract address.
type ERC2309 struct {
	*erc721.ERC721
}

// New returns an ERC2309 calling tokens via cli.
func New(cli rpc.Client) *ERC2309 {
	return &ERC2309{
		ERC721: erc721.New(cli),
	}
}
