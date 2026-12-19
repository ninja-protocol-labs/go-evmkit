package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouter = (*Router)(nil)

// IRouter mirrors a V4Router-based deployment's executeActions(bytes) entry point, which unlocks PoolManager and dispatches the encoded actions.
type IRouter interface {
	IRouterReader
	IRouterWriter
}

// Router calls any V4Router-based deployment exposing executeActions(bytes) over a Client and holds no contract address.
type Router struct {
	*RouterReader
	*RouterWriter
}

// NewRouter returns a Router calling deployments via c.
func NewRouter(c rpc.Client) *Router {
	return &Router{
		RouterReader: NewRouterReader(c),
		RouterWriter: NewRouterWriter(c),
	}
}
