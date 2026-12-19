// Package erc6538 is a client for the ERC-6538 stealth meta-address registry, whose stored values parse with erc5564.NewMetaAddressFromBytes.
package erc6538

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC6538Registry = (*ERC6538)(nil)

// IERC6538Registry is implemented by *ERC6538.
type IERC6538Registry interface {
	IERC6538RegistryReader
	IERC6538RegistryWriter
}

// ERC6538 calls any ERC-6538 registry over a Client and holds no address.
type ERC6538 struct {
	*ERC6538RegistryReader
	*ERC6538RegistryWriter
}

// New returns an ERC6538 calling registries via c.
func New(c rpc.Client) *ERC6538 {
	return &ERC6538{
		ERC6538RegistryReader: NewERC6538RegistryReader(c),
		ERC6538RegistryWriter: NewERC6538RegistryWriter(c),
	}
}
