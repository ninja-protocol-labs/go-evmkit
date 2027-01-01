package etherfi

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IWeETH = (*WeETH)(nil)

// IWeETH mirrors the Ethereum weETH user surface: ERC-20 and permit through erc2612, plus wrap, unwrap and the eETH conversions.
type IWeETH interface {
	erc2612.IERC2612
	IWeETHReader
	IWeETHWriter
}

// WeETH calls the Ethereum weETH contract over a Client, whose promoted ERC-20 methods map only erc20 reverts, so pass their errors to MapRevertError.
// Bridged L2 weETH lacks these methods, so use erc20 there.
type WeETH struct {
	*erc2612.ERC2612
	*WeETHReader
	*WeETHWriter
}

// NewWeETH returns a WeETH calling contracts via c.
func NewWeETH(c rpc.Client) *WeETH {
	return &WeETH{
		ERC2612:     erc2612.New(c),
		WeETHReader: NewWeETHReader(c),
		WeETHWriter: NewWeETHWriter(c),
	}
}
