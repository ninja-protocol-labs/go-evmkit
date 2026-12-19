// Package erc7739 builds and checks ERC-7739 nested signatures, which bind an ERC-1271 signature to one smart account with readable contents.
// The ERC-1271 and ERC-5267 surfaces are promoted from embedded *erc1271.ERC1271 and *erc5267.ERC5267.
package erc7739

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ IERC7739 = (*ERC7739)(nil)

// IERC7739 mirrors no Solidity interface since ERC-7739 adds no functions, so it embeds the required erc1271 and erc5267 and adds support detection.
type IERC7739 interface {
	erc1271.IERC1271
	erc5267.IERC5267
	IERC7739Reader
}

// ERC7739 calls any ERC-7739 account over a Client and holds no account address.
type ERC7739 struct {
	*erc1271.ERC1271
	*erc5267.ERC5267
	*ERC7739Reader
}

// New returns an ERC7739 calling accounts via c.
func New(c rpc.Client) *ERC7739 {
	return &ERC7739{
		ERC1271:       erc1271.New(c),
		ERC5267:       erc5267.New(c),
		ERC7739Reader: NewERC7739Reader(c),
	}
}
