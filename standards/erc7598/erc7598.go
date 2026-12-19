// Package erc7598 is a client for ERC-7598 contract signatures on ERC-3009 transfers, mirroring solidity/FiatTokenV2_2.sol (Circle stablecoin-evm fc85788).
package erc7598

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc3009"
)

var _ IERC7598 = (*ERC7598)(nil)

// IERC7598 adds the bytes-signature overloads and typehash getters to erc3009.IERC3009, which ERC-7598 requires.
type IERC7598 interface {
	erc3009.IERC3009
	IERC7598Reader
	IERC7598Writer
}

// ERC7598 calls any ERC-7598 token over a Client, redefining the ERC-3009 writes to map FiatTokenV2_2 reverts and promoting the rest from *erc3009.ERC3009.
type ERC7598 struct {
	*erc3009.ERC3009
	*ERC7598Reader
	*ERC7598Writer
}

// New returns an ERC7598 calling tokens via c.
func New(c rpc.Client) *ERC7598 {
	return &ERC7598{
		ERC3009:       erc3009.New(c),
		ERC7598Reader: NewERC7598Reader(c),
		ERC7598Writer: NewERC7598Writer(c),
	}
}
