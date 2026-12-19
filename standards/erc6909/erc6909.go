// Package erc6909 is a client for ERC-6909 multi-token contracts, mirroring IERC6909.sol and IERC6909Metadata.sol.
package erc6909

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var (
	_ IERC6909         = (*ERC6909)(nil)
	_ IERC6909Metadata = (*ERC6909)(nil)
)

// IERC6909 mirrors IERC6909.sol, including its IERC165 embedding.
type IERC6909 interface {
	erc165.IERC165
	IERC6909Reader
	IERC6909Writer
}

// IERC6909Metadata mirrors IERC6909Metadata.sol, including its IERC6909 embedding.
type IERC6909Metadata interface {
	IERC6909
	IERC6909MetadataReader
}

// ERC6909 calls any ERC-6909 contract over a Client, with SupportsInterface promoted from the embedded *erc165.ERC165 because IERC6909 is IERC165.
type ERC6909 struct {
	*erc165.ERC165
	*ERC6909Reader
	*ERC6909Writer
	*ERC6909MetadataReader
}

// New returns an ERC6909 calling contracts via c.
func New(c rpc.Client) *ERC6909 {
	return &ERC6909{
		ERC165:                erc165.New(c),
		ERC6909Reader:         NewERC6909Reader(c),
		ERC6909Writer:         NewERC6909Writer(c),
		ERC6909MetadataReader: NewERC6909MetadataReader(c),
	}
}
