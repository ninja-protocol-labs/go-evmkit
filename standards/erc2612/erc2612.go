// Package erc2612 is a client for ERC-2612 (Permit) tokens, mirroring IERC20Permit.sol, to pair with an *erc20.ERC20 on the same contract for the rest of the ERC-20 surface.
package erc2612

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IERC2612 = (*ERC2612)(nil)

// IERC2612 mirrors ERC20Permit, embedding erc20 since ERC-2612 requires ERC-20.
type IERC2612 interface {
	erc20.IERC20Metadata
	IERC2612Reader
	IERC2612Writer
}

// ERC2612 calls any ERC-2612 token contract over a Client and holds no contract address.
type ERC2612 struct {
	*erc20.ERC20
	*ERC2612Reader
	*ERC2612Writer
}

// New returns an ERC2612 calling contracts via c.
func New(c rpc.Client) *ERC2612 {
	return &ERC2612{
		ERC20:         erc20.New(c),
		ERC2612Reader: NewERC2612Reader(c),
		ERC2612Writer: NewERC2612Writer(c),
	}
}
