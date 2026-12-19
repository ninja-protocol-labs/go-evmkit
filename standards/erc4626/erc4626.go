// Package erc4626 is a client for ERC-4626 tokenized vaults, mirroring IERC4626.sol, with the ERC-20 share surface promoted from an embedded *erc20.ERC20.
package erc4626

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IERC4626 = (*ERC4626)(nil)

// IERC4626 mirrors IERC4626.sol, embedding erc20 since ERC-4626 requires ERC-20 and its metadata.
type IERC4626 interface {
	erc20.IERC20Metadata
	IERC4626Reader
	IERC4626Writer
}

// ERC4626 calls any ERC-4626 vault over a Client, with ERC-20 share methods promoted from the embedded *erc20.ERC20.
type ERC4626 struct {
	*erc20.ERC20
	*ERC4626Reader
	*ERC4626Writer
}

// New returns an ERC4626 calling vaults via c.
func New(c rpc.Client) *ERC4626 {
	return &ERC4626{
		ERC20:         erc20.New(c),
		ERC4626Reader: NewERC4626Reader(c),
		ERC4626Writer: NewERC4626Writer(c),
	}
}
