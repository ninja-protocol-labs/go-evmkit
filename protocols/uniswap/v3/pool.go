package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPool = (*Pool)(nil)

// IPoolImmutables mirrors IUniswapV3PoolImmutables.
type IPoolImmutables interface {
	IPoolImmutablesReader
}

// IPoolState mirrors IUniswapV3PoolState.
type IPoolState interface {
	IPoolStateReader
}

// IPoolDerivedState mirrors IUniswapV3PoolDerivedState.
type IPoolDerivedState interface {
	IPoolDerivedStateReader
}

// IPoolActions mirrors IUniswapV3PoolActions.
type IPoolActions interface {
	IPoolActionsReader
	IPoolActionsWriter
}

// IPoolOwnerActions mirrors IUniswapV3PoolOwnerActions.
type IPoolOwnerActions interface {
	IPoolOwnerActionsReader
	IPoolOwnerActionsWriter
}

// IPool mirrors IUniswapV3Pool, composed the same way the Solidity interface is.
type IPool interface {
	IPoolImmutables
	IPoolState
	IPoolDerivedState
	IPoolActions
	IPoolOwnerActions
}

// Pool calls any UniswapV3Pool contract over a Client and holds no contract address, so one instance serves every pool.
type Pool struct {
	*PoolImmutablesReader
	*PoolStateReader
	*PoolDerivedStateReader
	*PoolActionsReader
	*PoolActionsWriter
	*PoolOwnerActionsReader
	*PoolOwnerActionsWriter
}

// NewPool returns a Pool calling pools via c.
func NewPool(c rpc.Client) *Pool {
	return &Pool{
		PoolImmutablesReader:   NewPoolImmutablesReader(c),
		PoolStateReader:        NewPoolStateReader(c),
		PoolDerivedStateReader: NewPoolDerivedStateReader(c),
		PoolActionsReader:      NewPoolActionsReader(c),
		PoolActionsWriter:      NewPoolActionsWriter(c),
		PoolOwnerActionsReader: NewPoolOwnerActionsReader(c),
		PoolOwnerActionsWriter: NewPoolOwnerActionsWriter(c),
	}
}
