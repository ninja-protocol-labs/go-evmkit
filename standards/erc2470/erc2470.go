// Package erc2470 is a client for the ERC-2470 Singleton Factory, which deploys contracts via CREATE2 at the same address on every chain that has it.
package erc2470

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC2470 = (*ERC2470)(nil)

// IERC2470 is the Singleton Factory read and write surface.
type IERC2470 interface {
	IERC2470Reader
	IERC2470Writer
}

// ERC2470 composes the Singleton Factory role clients.
type ERC2470 struct {
	*ERC2470Reader
	*ERC2470Writer
}

// New returns an ERC2470 calling the factory via c.
func New(c rpc.Client) *ERC2470 {
	return &ERC2470{
		ERC2470Reader: NewERC2470Reader(c),
		ERC2470Writer: NewERC2470Writer(c),
	}
}
