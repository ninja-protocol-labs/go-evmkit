package rocketpool

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IRETH = (*RETH)(nil)

// IRETH mirrors the rETH user surface: ERC-20 through erc20, plus the exchange rate, collateral and burn.
type IRETH interface {
	erc20.IERC20Metadata
	IRETHReader
	IRETHWriter
}

// RETH calls the rETH contract over a Client, whose promoted ERC-20 methods map only erc20 reverts, so pass their errors to MapRevertError.
type RETH struct {
	*erc20.ERC20
	*RETHReader
	*RETHWriter
}

// NewRETH returns a RETH calling contracts via c.
func NewRETH(c rpc.Client) *RETH {
	return &RETH{
		ERC20:      erc20.New(c),
		RETHReader: NewRETHReader(c),
		RETHWriter: NewRETHWriter(c),
	}
}
