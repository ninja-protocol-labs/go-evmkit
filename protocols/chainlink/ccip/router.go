package ccip

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouter = (*Router)(nil)

// IRouter mirrors IRouterClient and the Router 1.2.0 views, leaving out the owner-only ramp updates and the OffRamp-only routeMessage.
type IRouter interface {
	IRouterReader
	IRouterWriter
}

// Router calls a CCIP Router over a Client, so build it with NewRouter and do not replace its embedded clients.
type Router struct {
	*RouterReader
	*RouterWriter
}

// NewRouter returns a Router calling contracts via c.
func NewRouter(c rpc.Client) *Router {
	return &Router{
		RouterReader: NewRouterReader(c),
		RouterWriter: NewRouterWriter(c),
	}
}
