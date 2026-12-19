// Package erc1155 is a client for ERC-1155 tokens, mirroring IERC1155.sol and IERC1155MetadataURI.sol.
package erc1155

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var (
	_ IERC1155            = (*ERC1155)(nil)
	_ IERC1155MetadataURI = (*ERC1155)(nil)
	_ IERC1155Batcher     = (*ERC1155)(nil)
)

// IERC1155 mirrors IERC1155.sol, including its IERC165 embedding.
type IERC1155 interface {
	erc165.IERC165
	IERC1155Reader
	IERC1155Writer
}

// IERC1155MetadataURI mirrors IERC1155MetadataURI.sol, including its IERC1155 embedding.
type IERC1155MetadataURI interface {
	IERC1155
	IERC1155MetadataURIReader
}

// IERC1155Batcher groups the batched balance and approval reads and mirrors no Solidity interface.
type IERC1155Batcher interface {
	IERC1155BatchReader
}

// ERC1155 calls any ERC-1155 token contract over a Client, promoting SupportsInterface from the embedded *erc165.ERC165 as IERC1155 is IERC165.
type ERC1155 struct {
	*erc165.ERC165
	*ERC1155Reader
	*ERC1155Writer
	*ERC1155MetadataURIReader
	*ERC1155BatchReader
}

// New returns an ERC1155 calling contracts via c.
func New(c rpc.Client) *ERC1155 {
	return &ERC1155{
		ERC165:                   erc165.New(c),
		ERC1155Reader:            NewERC1155Reader(c),
		ERC1155Writer:            NewERC1155Writer(c),
		ERC1155MetadataURIReader: NewERC1155MetadataURIReader(c),
		ERC1155BatchReader:       NewERC1155BatchReader(c),
	}
}
