// Package erc721 is a client for ERC-721 tokens, mirroring IERC721.sol and IERC721Metadata.sol.
package erc721

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var (
	_ IERC721         = (*ERC721)(nil)
	_ IERC721Metadata = (*ERC721)(nil)
	_ IERC721Batcher  = (*ERC721)(nil)
)

// IERC721 mirrors IERC721.sol, including its IERC165 embedding.
type IERC721 interface {
	erc165.IERC165
	IERC721Reader
	IERC721Writer
}

// IERC721Metadata mirrors IERC721Metadata.sol, including its IERC721 embedding.
type IERC721Metadata interface {
	IERC721
	IERC721MetadataReader
}

// IERC721Batcher groups the Multicall3-backed batch reads and mirrors no Solidity interface.
type IERC721Batcher interface {
	IERC721BatchReader
}

// ERC721 calls any ERC-721 token contract over a Client, promoting SupportsInterface from the embedded *erc165.ERC165 because IERC721 is IERC165.
type ERC721 struct {
	*erc165.ERC165
	*ERC721Reader
	*ERC721Writer
	*ERC721MetadataReader
	*ERC721BatchReader
}

// New returns an ERC721 calling contracts via c.
func New(c rpc.Client) *ERC721 {
	return &ERC721{
		ERC165:               erc165.New(c),
		ERC721Reader:         NewERC721Reader(c),
		ERC721Writer:         NewERC721Writer(c),
		ERC721MetadataReader: NewERC721MetadataReader(c),
		ERC721BatchReader:    NewERC721BatchReader(c),
	}
}
