// Package erc1271 is a client for ERC-1271 contract signature validation, mirroring solidity/interfaces/IERC1271.sol and the ERC-1271 branch of OpenZeppelin SignatureChecker.
package erc1271

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IERC1271 = (*ERC1271)(nil)

// IERC1271 is implemented by *ERC1271.
type IERC1271 interface {
	IERC1271Reader
}

// ERC1271 calls any ERC-1271 account (a smart account or an EIP-7702 delegated EOA) over a Client and holds no address.
type ERC1271 struct {
	*ERC1271Reader
}

// New returns an ERC1271 calling accounts via c.
func New(c rpc.Client) *ERC1271 {
	return &ERC1271{
		ERC1271Reader: NewERC1271Reader(c),
	}
}
