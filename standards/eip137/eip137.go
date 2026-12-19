// Package eip137 is a client for EIP-137, the Ethereum Name Service core: namehash, the registry, and the addr resolver profile with ERC-165 promoted from *erc165.ERC165.
// Names must be ENSIP-15 normalized (protocols/ens/normalize) before Namehash, and ENS deployments live under protocols/ens.
package eip137

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IEIP137 = (*EIP137)(nil)

// IRegistry mirrors the EIP-137 registry specification.
type IRegistry interface {
	IRegistryReader
	IRegistryWriter
}

// IAddrResolver mirrors the EIP-137 resolver specification: the mandatory supportsInterface and the addr profile.
type IAddrResolver interface {
	erc165.IERC165
	IAddrResolverReader
}

// IEIP137 is the registry and the addr resolver profile.
type IEIP137 interface {
	IRegistry
	IAddrResolver
}

// EIP137 composes the registry and addr resolver clients for any EIP-137 contract.
type EIP137 struct {
	*erc165.ERC165
	*RegistryReader
	*RegistryWriter
	*AddrResolverReader
}

// New returns an EIP137 calling contracts via c.
func New(c rpc.Client) *EIP137 {
	return &EIP137{
		ERC165:             erc165.New(c),
		RegistryReader:     NewRegistryReader(c),
		RegistryWriter:     NewRegistryWriter(c),
		AddrResolverReader: NewAddrResolverReader(c),
	}
}
