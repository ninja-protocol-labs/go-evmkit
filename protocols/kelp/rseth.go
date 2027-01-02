package kelp

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IRSETH = (*RSETH)(nil)

// IRSETH mirrors rsETH: the ERC-20 surface plus its mint limit and transfer block reads.
type IRSETH interface {
	erc20.IERC20Reader
	erc20.IERC20MetadataReader
	erc20.IERC20Writer
	IRSETHReader
}

// RSETH calls the Kelp rsETH token over a Client, and only the deposit pool mints it.
type RSETH struct {
	*erc20.ERC20Reader
	*erc20.ERC20MetadataReader
	*erc20.ERC20Writer
	*RSETHReader
}

// NewRSETH returns an RSETH calling contracts via c.
func NewRSETH(c rpc.Client) *RSETH {
	return &RSETH{
		ERC20Reader:         erc20.NewERC20Reader(c),
		ERC20MetadataReader: erc20.NewERC20MetadataReader(c),
		ERC20Writer:         erc20.NewERC20Writer(c),
		RSETHReader:         NewRSETHReader(c),
	}
}
