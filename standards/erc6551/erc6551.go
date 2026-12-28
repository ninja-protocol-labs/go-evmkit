// Package erc6551 is a client for ERC-6551 token bound accounts: the singleton registry, IERC6551Account and IERC6551Executable.
package erc6551

import (
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var (
	_ IERC6551Registry   = (*ERC6551)(nil)
	_ IERC6551Account    = (*ERC6551)(nil)
	_ IERC6551Executable = (*ERC6551)(nil)
)

var registryAddress = types.MustNewAddressFromHex("0x000000006551c19487814612e58FE06813775758")

// RegistryAddress returns the singleton registry every chain shares, deployed through Nick's factory.
func RegistryAddress() *types.Address {
	return registryAddress.Copy()
}

// IERC6551Registry is implemented by *ERC6551.
type IERC6551Registry interface {
	IERC6551RegistryReader
	IERC6551RegistryWriter
}

// IERC6551Account is implemented by *ERC6551, and accounts must also answer ERC-165 and ERC-1271.
type IERC6551Account interface {
	erc165.IERC165
	erc1271.IERC1271
	IERC6551AccountReader
}

// IERC6551Executable is implemented by *ERC6551.
type IERC6551Executable interface {
	IERC6551ExecutableReader
	IERC6551ExecutableWriter
}

// ERC6551 calls any ERC-6551 registry or account over a Client and holds no address.
type ERC6551 struct {
	*erc165.ERC165
	*erc1271.ERC1271
	*ERC6551RegistryReader
	*ERC6551RegistryWriter
	*ERC6551AccountReader
	*ERC6551ExecutableReader
	*ERC6551ExecutableWriter
}

// New returns an ERC6551 calling registries and accounts via c.
func New(c rpc.Client) *ERC6551 {
	return &ERC6551{
		ERC165:                  erc165.New(c),
		ERC1271:                 erc1271.New(c),
		ERC6551RegistryReader:   NewERC6551RegistryReader(c),
		ERC6551RegistryWriter:   NewERC6551RegistryWriter(c),
		ERC6551AccountReader:    NewERC6551AccountReader(c),
		ERC6551ExecutableReader: NewERC6551ExecutableReader(c),
		ERC6551ExecutableWriter: NewERC6551ExecutableWriter(c),
	}
}
