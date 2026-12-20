package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPool = (*Pool)(nil)

// IPool mirrors IPool's lending and position surface.
type IPool interface {
	IPoolReader
	IPoolWriter
}

// Pool calls any Aave V3 Pool proxy over a Client, so build it with NewPool and do not replace its embedded clients.
type Pool struct {
	*PoolReader
	*PoolWriter
}

// NewPool returns a Pool calling contracts via c.
func NewPool(c rpc.Client) *Pool {
	return &Pool{
		PoolReader: NewPoolReader(c),
		PoolWriter: NewPoolWriter(c),
	}
}
