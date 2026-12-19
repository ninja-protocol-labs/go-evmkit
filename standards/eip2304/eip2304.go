// Package eip2304 is a client for EIP-2304 multichain ENS addresses: the addr(bytes32,uint256) profile, its recommended setAddr, and the spec's text/binary address encodings.
package eip2304

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IEIP2304 = (*EIP2304)(nil)

// IEIP2304 is the multicoin addr resolver profile plus its recommended setter and the ERC-165 it is detected by.
type IEIP2304 interface {
	erc165.IERC165
	IEIP2304Reader
	IEIP2304Writer
}

// EIP2304 calls any EIP-2304 resolver over a Client and holds no contract address.
type EIP2304 struct {
	*erc165.ERC165
	*EIP2304Reader
	*EIP2304Writer
}

// New returns an EIP2304 calling resolvers via c.
func New(c rpc.Client) *EIP2304 {
	return &EIP2304{
		ERC165:        erc165.New(c),
		EIP2304Reader: NewEIP2304Reader(c),
		EIP2304Writer: NewEIP2304Writer(c),
	}
}
