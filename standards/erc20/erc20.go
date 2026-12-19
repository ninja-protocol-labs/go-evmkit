// Package erc20 is a client for ERC-20 tokens, mirroring IERC20.sol and IERC20Metadata.sol.
package erc20

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var (
	_ IERC20         = (*ERC20)(nil)
	_ IERC20Metadata = (*ERC20)(nil)
	_ IERC20Batcher  = (*ERC20)(nil)
)

// IERC20 is the ERC-20 read and write surface.
type IERC20 interface {
	IERC20Reader
	IERC20Writer
}

// IERC20Metadata mirrors IERC20Metadata.sol, including its IERC20 embedding.
type IERC20Metadata interface {
	IERC20
	IERC20MetadataReader
}

// IERC20Batcher groups the Multicall3-backed batch reads.
type IERC20Batcher interface {
	IERC20BatchReader
}

// ERC20 composes the ERC-20 role clients for any token contract.
type ERC20 struct {
	*ERC20Reader
	*ERC20Writer
	*ERC20MetadataReader
	*ERC20BatchReader
}

// New returns an ERC20 calling tokens via c.
func New(c rpc.Client) *ERC20 {
	return &ERC20{
		ERC20Reader:         NewERC20Reader(c),
		ERC20Writer:         NewERC20Writer(c),
		ERC20MetadataReader: NewERC20MetadataReader(c),
		ERC20BatchReader:    NewERC20BatchReader(c),
	}
}
