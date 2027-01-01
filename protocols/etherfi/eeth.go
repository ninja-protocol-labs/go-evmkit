package etherfi

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IEETH = (*EETH)(nil)

// IEETH mirrors the eETH user surface: ERC-20 and permit through erc2612, plus shares.
type IEETH interface {
	erc2612.IERC2612
	IEETHReader
}

// EETH calls the ether.fi eETH contract over a Client, whose promoted ERC-20 methods map only erc20 reverts, so pass their errors to MapRevertError.
// eETH balances move by shares, so a Transfer can deliver 1 wei less than its amount.
type EETH struct {
	*erc2612.ERC2612
	*EETHReader
}

// NewEETH returns an EETH calling contracts via c.
func NewEETH(c rpc.Client) *EETH {
	return &EETH{
		ERC2612:    erc2612.New(c),
		EETHReader: NewEETHReader(c),
	}
}
