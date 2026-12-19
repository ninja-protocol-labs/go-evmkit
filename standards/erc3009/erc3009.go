// Package erc3009 is a client for ERC-3009 transfer with authorization, mirroring solidity/ERC3009.sol (OpenZeppelin v5.7.0).
package erc3009

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ IERC3009 = (*ERC3009)(nil)

// IERC3009 mirrors OpenZeppelin's ERC3009, embedding erc20 (ERC-3009 requires ERC-20) and erc5267 for the token's signing domain.
type IERC3009 interface {
	erc20.IERC20Metadata
	erc5267.IERC5267
	IERC3009Reader
	IERC3009Writer
}

// ERC3009 calls any ERC-3009 token over a Client and holds no contract address.
type ERC3009 struct {
	*erc20.ERC20
	*erc5267.ERC5267
	*ERC3009Reader
	*ERC3009Writer
}

// New returns an ERC3009 calling tokens via c.
func New(c rpc.Client) *ERC3009 {
	return &ERC3009{
		ERC20:         erc20.New(c),
		ERC5267:       erc5267.New(c),
		ERC3009Reader: NewERC3009Reader(c),
		ERC3009Writer: NewERC3009Writer(c),
	}
}
