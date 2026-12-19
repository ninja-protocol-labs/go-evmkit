// Package erc7674 is a client for ERC-7674 temporary ERC-20 approvals that last one transaction, with the ERC-20 surface promoted from an embedded *erc20.ERC20.
package erc7674

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IERC7674 = (*ERC7674)(nil)

// IERC7674 mirrors IERC7674, embedding erc20 since ERC-7674 requires ERC-20, and its Allowance includes the temporary allowance, saturating at the uint256 max.
type IERC7674 interface {
	erc20.IERC20
	IERC7674Reader
	IERC7674Writer
}

// ERC7674 calls any ERC-7674 token over a Client and holds no address.
type ERC7674 struct {
	*erc20.ERC20
	*ERC7674Reader
	*ERC7674Writer
}

// New returns an ERC7674 calling tokens via c.
func New(c rpc.Client) *ERC7674 {
	return &ERC7674{
		ERC20:         erc20.New(c),
		ERC7674Reader: NewERC7674Reader(c),
		ERC7674Writer: NewERC7674Writer(c),
	}
}
