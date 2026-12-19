// Package eip205 is a client for the EIP-205 ENS ABI profile and its JSON, zlib JSON and CBOR ABI encodings.
package eip205

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IEIP205 = (*EIP205)(nil)

// IEIP205 is the ABI resolver profile plus the ERC-165 it must answer.
type IEIP205 interface {
	erc165.IERC165
	IEIP205Reader
}

// EIP205 calls any EIP-205 resolver over a Client and holds no contract address.
type EIP205 struct {
	*erc165.ERC165
	*EIP205Reader
}

// New returns an EIP205 calling resolvers via c.
func New(c rpc.Client) *EIP205 {
	return &EIP205{
		ERC165:       erc165.New(c),
		EIP205Reader: NewEIP205Reader(c),
	}
}
