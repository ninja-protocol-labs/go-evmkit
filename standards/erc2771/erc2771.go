// Package erc2771 is a client for ERC-2771 meta transactions: recipients and OpenZeppelin's ERC2771Forwarder (v5.7.0, solidity/).
package erc2771

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ IERC2771 = (*ERC2771)(nil)

// IERC2771 covers the recipient's isTrustedForwarder (plus ERC2771Context's trustedForwarder) and OpenZeppelin's ERC2771Forwarder, embedding erc5267 for the signing domain.
type IERC2771 interface {
	erc5267.IERC5267
	IERC2771Reader
	IERC2771Writer
}

// ERC2771 calls ERC-2771 recipients and forwarders over a Client and holds no contract address.
type ERC2771 struct {
	*erc5267.ERC5267
	*ERC2771Reader
	*ERC2771Writer
}

// New returns an ERC2771 calling recipients and forwarders via c.
func New(c rpc.Client) *ERC2771 {
	return &ERC2771{
		ERC5267:       erc5267.New(c),
		ERC2771Reader: NewERC2771Reader(c),
		ERC2771Writer: NewERC2771Writer(c),
	}
}
