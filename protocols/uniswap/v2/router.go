package v2

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouter = (*Router)(nil)

// IRouter mirrors IUniswapV2Router02 (which embeds IUniswapV2Router01).
type IRouter interface {
	IRouterReader
	IRouterWriter
}

// Router calls any UniswapV2Router02 contract over a Client and holds no contract address, so one instance serves every deployment.
type Router struct {
	*RouterReader
	*RouterWriter
}

// NewRouter returns a Router calling routers via c.
func NewRouter(c rpc.Client) *Router {
	return &Router{
		RouterReader: NewRouterReader(c),
		RouterWriter: NewRouterWriter(c),
	}
}
