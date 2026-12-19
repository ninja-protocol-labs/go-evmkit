// Package eip1577 is a client for the EIP-1577 ENS contenthash profile and its multicodec/CID value format.
package eip1577

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IEIP1577 = (*EIP1577)(nil)

// IEIP1577 is the contenthash resolver profile plus the ERC-165 it must answer.
type IEIP1577 interface {
	erc165.IERC165
	IEIP1577Reader
}

// EIP1577 calls any EIP-1577 resolver over a Client and holds no contract address.
type EIP1577 struct {
	*erc165.ERC165
	*EIP1577Reader
}

// New returns an EIP1577 calling resolvers via c.
func New(c rpc.Client) *EIP1577 {
	return &EIP1577{
		ERC165:        erc165.New(c),
		EIP1577Reader: NewEIP1577Reader(c),
	}
}
