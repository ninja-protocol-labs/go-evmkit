// Package universalrouter encodes, decodes and executes Uniswap Universal Router 2.1 command plans.
package universalrouter

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUniversalRouter = (*UniversalRouter)(nil)

// IUniversalRouter mirrors IUniversalRouter plus RouteSigner's public noncesUsed getter.
type IUniversalRouter interface {
	IUniversalRouterReader
	IUniversalRouterWriter
}

// UniversalRouter calls any Universal Router 2.1 deployment over a Client and holds no contract address.
type UniversalRouter struct {
	*UniversalRouterReader
	*UniversalRouterWriter
}

// New returns a UniversalRouter calling deployments via c.
func New(c rpc.Client) *UniversalRouter {
	return &UniversalRouter{
		UniversalRouterReader: NewUniversalRouterReader(c),
		UniversalRouterWriter: NewUniversalRouterWriter(c),
	}
}
