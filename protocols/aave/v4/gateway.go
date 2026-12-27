package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INativeTokenGateway = (*NativeTokenGateway)(nil)

// INativeTokenGateway mirrors the user surface of INativeTokenGateway, leaving out admin calls, the disabled multicall and permitReserveUnderlying since wrapped native has no permit.
type INativeTokenGateway interface {
	INativeTokenGatewayReader
	INativeTokenGatewayWriter
}

// NativeTokenGateway calls an Aave V4 NativeTokenGateway over a Client, so build it with NewNativeTokenGateway and do not replace its embedded clients.
type NativeTokenGateway struct {
	*NativeTokenGatewayReader
	*NativeTokenGatewayWriter
}

// NewNativeTokenGateway returns a NativeTokenGateway calling contracts via c.
func NewNativeTokenGateway(c rpc.Client) *NativeTokenGateway {
	return &NativeTokenGateway{
		NativeTokenGatewayReader: NewNativeTokenGatewayReader(c),
		NativeTokenGatewayWriter: NewNativeTokenGatewayWriter(c),
	}
}
