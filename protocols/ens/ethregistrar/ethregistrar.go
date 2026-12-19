// Package ethregistrar is a client for the ENSv2 ETHRegistrar: commit-reveal registration and renewal of .eth names, paid in ERC-20 tokens.
package ethregistrar

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IETHRegistrar = (*ETHRegistrar)(nil)

// IETHRegistrar mirrors the deployed ETHRegistrar (IETHRegistrar, IETHRenewer, IRentPriceOracleProvider), minus the owner's admin writes.
type IETHRegistrar interface {
	erc165.IERC165
	IETHRegistrarReader
	IETHRegistrarWriter
}

// ETHRegistrar calls any ETHRegistrar deployment over a Client and holds no contract address.
type ETHRegistrar struct {
	*erc165.ERC165
	*ETHRegistrarReader
	*ETHRegistrarWriter
}

// New returns an ETHRegistrar calling deployments via c.
func New(c rpc.Client) *ETHRegistrar {
	return &ETHRegistrar{
		ERC165:             erc165.New(c),
		ETHRegistrarReader: NewETHRegistrarReader(c),
		ETHRegistrarWriter: NewETHRegistrarWriter(c),
	}
}
