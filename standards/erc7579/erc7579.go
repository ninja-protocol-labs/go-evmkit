// Package erc7579 is a client for ERC-7579 modular smart accounts and their modules, with mode and execution encoders and errors following OpenZeppelin v5.7.0 AccountERC7579 (solidity/).
package erc7579

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var (
	_ IERC7579Account = (*ERC7579)(nil)
	_ IERC7579Module  = (*ERC7579)(nil)
)

// IERC7579Account is implemented by *ERC7579, where ERC-1271 is required and ERC-165 optional for accounts.
type IERC7579Account interface {
	erc165.IERC165
	erc1271.IERC1271
	IERC7579AccountReader
	IERC7579AccountWriter
}

// IERC7579Module is implemented by *ERC7579, and onInstall, validateUserOp and the hook calls are only simulated since the account makes them.
type IERC7579Module interface {
	IERC7579ModuleReader
}

// ERC7579 calls any ERC-7579 account or module over a Client and holds no address.
type ERC7579 struct {
	*erc165.ERC165
	*erc1271.ERC1271
	*ERC7579AccountReader
	*ERC7579AccountWriter
	*ERC7579ModuleReader
}

// New returns an ERC7579 calling accounts and modules via c.
func New(c rpc.Client) *ERC7579 {
	return &ERC7579{
		ERC165:               erc165.New(c),
		ERC1271:              erc1271.New(c),
		ERC7579AccountReader: NewERC7579AccountReader(c),
		ERC7579AccountWriter: NewERC7579AccountWriter(c),
		ERC7579ModuleReader:  NewERC7579ModuleReader(c),
	}
}
