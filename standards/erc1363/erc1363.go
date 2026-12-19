// Package erc1363 is a client for ERC-1363 payable tokens, mirroring IERC1363.sol with the ERC-20 and ERC-165 surfaces promoted from erc20 and erc165.
// Each *AndCall reverts unless the receiver or spender is a contract that accepts the callback.
package erc1363

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IERC1363 = (*ERC1363)(nil)

// IERC1363 mirrors IERC1363.sol, embedding erc20 and erc165 since ERC-1363 requires ERC-20 and ERC-165, and the WithData methods are the bytes overloads.
type IERC1363 interface {
	erc20.IERC20Metadata
	erc165.IERC165
	IERC1363Reader
	IERC1363Writer
}

// ERC1363 calls any ERC-1363 token over a Client and holds no contract address.
type ERC1363 struct {
	*erc20.ERC20
	*erc165.ERC165
	*ERC1363Reader
	*ERC1363Writer
}

// New returns an ERC1363 calling tokens via c.
func New(c rpc.Client) *ERC1363 {
	return &ERC1363{
		ERC20:         erc20.New(c),
		ERC165:        erc165.New(c),
		ERC1363Reader: NewERC1363Reader(c),
		ERC1363Writer: NewERC1363Writer(c),
	}
}
