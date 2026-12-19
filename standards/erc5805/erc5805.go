// Package erc5805 is a client for ERC-5805 voting tokens with delegation, mirroring IERC5805.sol (IVotes plus IERC6372).
// The clock is promoted from an embedded *erc6372.ERC6372, and Delegation signs the EIP-712 message delegateBySig takes.
package erc5805

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6372"
)

var _ IERC5805 = (*ERC5805)(nil)

// IERC5805 mirrors IERC5805.sol, embedding erc6372 since ERC-5805 requires ERC-6372, with GetPastTotalSupply from OpenZeppelin's IVotes.
type IERC5805 interface {
	erc6372.IERC6372
	IERC5805Reader
	IERC5805Writer
}

// ERC5805 calls any ERC-5805 contract over a Client, with Clock and ClockMode promoted from the embedded *erc6372.ERC6372.
type ERC5805 struct {
	*erc6372.ERC6372
	*ERC5805Reader
	*ERC5805Writer
}

// New returns an ERC5805 calling contracts via c.
func New(c rpc.Client) *ERC5805 {
	return &ERC5805{
		ERC6372:       erc6372.New(c),
		ERC5805Reader: NewERC5805Reader(c),
		ERC5805Writer: NewERC5805Writer(c),
	}
}
