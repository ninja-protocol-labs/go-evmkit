// Package erc7540 is a client for ERC-7540 asynchronous vaults, mirroring IERC7540.sol.
// The ERC-7575, ERC-4626, ERC-20 and ERC-165 surface is promoted from an embedded *erc7575.ERC7575, whose deposit, mint, withdraw and redeem claim Claimable Requests.
package erc7540

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7575"
)

var _ IERC7540 = (*ERC7540)(nil)

// IERC7540 mirrors IERC7540.sol, embedding erc7575 since ERC-7540 requires ERC-7575, ERC-4626, ERC-20 and ERC-165.
type IERC7540 interface {
	erc7575.IERC7575
	IERC7540Reader
	IERC7540Writer
}

// ERC7540 calls any ERC-7540 vault over a Client, redefining ERC-4626 previews, deposit, mint, withdraw and redeem to map ERC-7540 reverts and promoting the rest from *erc7575.ERC7575.
type ERC7540 struct {
	*erc7575.ERC7575
	*ERC7540Reader
	*ERC7540Writer
}

// New returns an ERC7540 calling vaults via c.
func New(c rpc.Client) *ERC7540 {
	return &ERC7540{
		ERC7575:       erc7575.New(c),
		ERC7540Reader: NewERC7540Reader(c),
		ERC7540Writer: NewERC7540Writer(c),
	}
}
