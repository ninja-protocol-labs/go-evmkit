package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouter = (*Router)(nil)

// IRouterImmutables mirrors PeripheryImmutableState, the only state SwapRouter02 itself holds.
type IRouterImmutables interface {
	IRouterImmutablesReader
}

// IRouterSwap mirrors IV3SwapRouter, whose SwapRouter02 params have no deadline, so use Multicall with a Deadline.
type IRouterSwap interface {
	IRouterSwapReader
	IRouterSwapWriter
}

// IRouterPayments mirrors IPeripheryPaymentsWithFee.
type IRouterPayments interface {
	IRouterPaymentsWriter
}

// IRouterMulticall mirrors MulticallExtended.
type IRouterMulticall interface {
	IRouterMulticallReader
	IRouterMulticallWriter
}

// IRouterSelfPermit mirrors ISelfPermit.
type IRouterSelfPermit interface {
	IRouterSelfPermitWriter
}

// IRouter mirrors SwapRouter02's V3 surface.
type IRouter interface {
	IRouterImmutables
	IRouterSwap
	IRouterPayments
	IRouterMulticall
	IRouterSelfPermit
}

// Router calls any SwapRouter02 contract over a Client and holds no contract address, so one instance serves every deployment.
type Router struct {
	*RouterImmutablesReader
	*RouterSwapReader
	*RouterSwapWriter
	*RouterPaymentsWriter
	*RouterMulticallReader
	*RouterMulticallWriter
	*RouterSelfPermitWriter
}

// NewRouter returns a Router calling routers via c.
func NewRouter(c rpc.Client) *Router {
	return &Router{
		RouterImmutablesReader: NewRouterImmutablesReader(c),
		RouterSwapReader:       NewRouterSwapReader(c),
		RouterSwapWriter:       NewRouterSwapWriter(c),
		RouterPaymentsWriter:   NewRouterPaymentsWriter(c),
		RouterMulticallReader:  NewRouterMulticallReader(c),
		RouterMulticallWriter:  NewRouterMulticallWriter(c),
		RouterSelfPermitWriter: NewRouterSelfPermitWriter(c),
	}
}
