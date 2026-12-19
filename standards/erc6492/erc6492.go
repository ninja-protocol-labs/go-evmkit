// Package erc6492 verifies signatures from possibly undeployed accounts with the ERC-6492 reference validator, deployless (ValidateSigOffchain) or at a UniversalSigValidator singleton.
// The ERC-1271 surface is promoted from an embedded *erc1271.ERC1271.
package erc6492

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
)

var _ IERC6492 = (*ERC6492)(nil)

// IERC6492 is implemented by *ERC6492, embedding erc1271 since ERC-6492 requires ERC-1271.
type IERC6492 interface {
	erc1271.IERC1271
	IERC6492Reader
	IERC6492Writer
}

// ERC6492 verifies signatures over a Client, promoting ERC-1271 methods from the embedded *erc1271.ERC1271.
type ERC6492 struct {
	*erc1271.ERC1271
	*ERC6492Reader
	*ERC6492Writer
}

// New returns an ERC6492 calling accounts via c.
func New(c rpc.Client) *ERC6492 {
	return &ERC6492{
		ERC1271:       erc1271.New(c),
		ERC6492Reader: NewERC6492Reader(c),
		ERC6492Writer: NewERC6492Writer(c),
	}
}
