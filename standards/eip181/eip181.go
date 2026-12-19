// Package eip181 is a client for EIP-181 ENS reverse resolution: the addr.reverse records, the reverse registrar, and the name resolver profile.
package eip181

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IEIP181 = (*EIP181)(nil)

// IReverseRegistrar mirrors the EIP-181 registrar: every write acts on the caller's own reverse record.
type IReverseRegistrar interface {
	IReverseRegistrarReader
	IReverseRegistrarWriter
}

// INameResolver mirrors the EIP-181 resolver interface with the supportsInterface EIP-137 requires, which older reverse resolvers lack.
type INameResolver interface {
	erc165.IERC165
	INameResolverReader
}

// IEIP181 is the reverse registrar and the name resolver profile.
type IEIP181 interface {
	IReverseRegistrar
	INameResolver
}

// EIP181 calls any EIP-181 registrar or resolver over a Client and holds no contract address.
type EIP181 struct {
	*erc165.ERC165
	*ReverseRegistrarReader
	*ReverseRegistrarWriter
	*NameResolverReader
}

// New returns an EIP181 calling contracts via c.
func New(c rpc.Client) *EIP181 {
	return &EIP181{
		ERC165:                 erc165.New(c),
		ReverseRegistrarReader: NewReverseRegistrarReader(c),
		ReverseRegistrarWriter: NewReverseRegistrarWriter(c),
		NameResolverReader:     NewNameResolverReader(c),
	}
}
