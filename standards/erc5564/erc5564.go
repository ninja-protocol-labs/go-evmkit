// Package erc5564 is a client for the ERC-5564 stealth address announcer, with scheme 1 (secp256k1 with view tags) derivation compatible with the ScopeLift SDK.
package erc5564

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC5564Announcer = (*ERC5564)(nil)

// IERC5564Announcer is implemented by *ERC5564.
type IERC5564Announcer interface {
	IERC5564AnnouncerReader
	IERC5564AnnouncerWriter
}

// ERC5564 calls any ERC-5564 announcer over a Client and holds no address.
type ERC5564 struct {
	*ERC5564AnnouncerReader
	*ERC5564AnnouncerWriter
}

// New returns an ERC5564 calling announcers via c.
func New(c rpc.Client) *ERC5564 {
	return &ERC5564{
		ERC5564AnnouncerReader: NewERC5564AnnouncerReader(c),
		ERC5564AnnouncerWriter: NewERC5564AnnouncerWriter(c),
	}
}
