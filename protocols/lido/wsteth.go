package lido

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IWstETH = (*WstETH)(nil)

// IWstETH mirrors WstETH: ERC-20 and permit through erc2612, plus wrap, unwrap and the stETH conversions.
type IWstETH interface {
	erc2612.IERC2612
	IWstETHReader
	IWstETHWriter
}

// WstETH calls the Ethereum wstETH contract over a Client; bridged L2 wstETH lacks these methods, so use erc20 there.
type WstETH struct {
	*erc2612.ERC2612
	*WstETHReader
	*WstETHWriter
}

// NewWstETH returns a WstETH calling contracts via c.
func NewWstETH(c rpc.Client) *WstETH {
	return &WstETH{
		ERC2612:      erc2612.New(c),
		WstETHReader: NewWstETHReader(c),
		WstETHWriter: NewWstETHWriter(c),
	}
}
