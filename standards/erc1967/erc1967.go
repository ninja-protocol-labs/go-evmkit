// Package erc1967 reads ERC-1967 proxy slots, beacons and ERC-1822 proxiableUUID, and upgrades UUPS proxies, beacons and transparent proxies, mirroring OpenZeppelin v5.4.0 in solidity/.
package erc1967

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1967 = (*ERC1967)(nil)

// IERC1967 is implemented by *ERC1967.
type IERC1967 interface {
	IERC1967Reader
	IERC1967Writer
}

// ERC1967 reads proxies over a Client and holds no address.
type ERC1967 struct {
	*ERC1967Reader
	*ERC1967Writer
}

// New returns an ERC1967 reading via c.
func New(c rpc.Client) *ERC1967 {
	return &ERC1967{
		ERC1967Reader: NewERC1967Reader(c),
		ERC1967Writer: NewERC1967Writer(c),
	}
}
