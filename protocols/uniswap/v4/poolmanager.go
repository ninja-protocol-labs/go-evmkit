// Package v4 encodes calls to and decodes results from Uniswap v4's PoolManager.
package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6909"
)

var _ IPoolManager = (*PoolManager)(nil)

// IERC6909Claims mirrors IERC6909Claims.sol, reusing erc6909.IERC6909 directly since the method set is the same.
type IERC6909Claims = erc6909.IERC6909

// IProtocolFees mirrors IProtocolFees.sol.
type IProtocolFees interface {
	IProtocolFeesReader
	IProtocolFeesWriter
}

// IExtsload mirrors IExtsload.sol, with its 3 overloaded extsload(...) as distinctly-named methods.
type IExtsload interface {
	IExtsloadReader
}

// IExttload mirrors IExttload.sol, with its 2 overloaded exttload(...) as distinctly-named methods.
type IExttload interface {
	IExttloadReader
}

// IPoolManager mirrors IPoolManager.sol plus IProtocolFees, IERC6909Claims, IExtsload and IExttload, and most actions revert with ManagerLocked outside unlock.
type IPoolManager interface {
	IProtocolFees
	IERC6909Claims
	IExtsload
	IExttload
	IPoolManagerReader
	IPoolManagerWriter
}

// PoolManager calls any PoolManager contract over a Client, promoting ERC-6909 claim methods from the embedded *erc6909.ERC6909.
type PoolManager struct {
	*erc6909.ERC6909
	*ProtocolFeesReader
	*ProtocolFeesWriter
	*ExtsloadReader
	*ExttloadReader
	*PoolManagerReader
	*PoolManagerWriter
}

// New returns a PoolManager calling deployments via c.
func New(c rpc.Client) *PoolManager {
	return &PoolManager{
		ERC6909:            erc6909.New(c),
		ProtocolFeesReader: NewProtocolFeesReader(c),
		ProtocolFeesWriter: NewProtocolFeesWriter(c),
		ExtsloadReader:     NewExtsloadReader(c),
		ExttloadReader:     NewExttloadReader(c),
		PoolManagerReader:  NewPoolManagerReader(c),
		PoolManagerWriter:  NewPoolManagerWriter(c),
	}
}
