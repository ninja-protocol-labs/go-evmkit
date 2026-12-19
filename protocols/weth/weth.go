// Package weth is a client for WETH9, the de facto contract for wrapping a chain's native asset into an ERC-20 and back.
package weth

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IWETH = (*WETH)(nil)

// IWETH mirrors WETH9, embedding erc20 for the shared ERC-20 surface.
type IWETH interface {
	erc20.IERC20Metadata
	IWETHWriter
}

// WETH calls any WETH9-shaped contract over a Client, promoting ERC-20 methods from the embedded *erc20.ERC20.
type WETH struct {
	*erc20.ERC20
	*WETHWriter
}

// New returns a WETH calling contracts via c.
func New(c rpc.Client) *WETH {
	return &WETH{
		ERC20:      erc20.New(c),
		WETHWriter: NewWETHWriter(c),
	}
}
