// Package erc6372 is a client for ERC-6372 contract clocks, mirroring IERC6372.sol, as exposed by ERC-5805 voting tokens and governors.
package erc6372

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6372 = (*ERC6372)(nil)

// IERC6372 mirrors IERC6372.sol.
type IERC6372 interface {
	IERC6372Reader
}

// ERC6372 calls any ERC-6372 contract over a Client and holds no contract address.
type ERC6372 struct {
	*ERC6372Reader
}

// New returns an ERC6372 calling contracts via c.
func New(c rpc.Client) *ERC6372 {
	return &ERC6372{
		ERC6372Reader: NewERC6372Reader(c),
	}
}
