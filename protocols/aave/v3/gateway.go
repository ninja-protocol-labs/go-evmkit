package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWrappedTokenGateway = (*WrappedTokenGateway)(nil)

// IWrappedTokenGateway mirrors aave-v3-origin's WrappedTokenGatewayV3 user surface, without support for v3.0 testnet gateways that take a rate mode argument.
type IWrappedTokenGateway interface {
	IWrappedTokenGatewayReader
	IWrappedTokenGatewayWriter
}

// WrappedTokenGateway calls any WrappedTokenGatewayV3 over a Client and always sends the pool argument, since older gateways use it.
type WrappedTokenGateway struct {
	*WrappedTokenGatewayReader
	*WrappedTokenGatewayWriter
}

// NewWrappedTokenGateway returns a WrappedTokenGateway calling gateways via c.
func NewWrappedTokenGateway(c rpc.Client) *WrappedTokenGateway {
	return &WrappedTokenGateway{
		WrappedTokenGatewayReader: NewWrappedTokenGatewayReader(c),
		WrappedTokenGatewayWriter: NewWrappedTokenGatewayWriter(c),
	}
}
