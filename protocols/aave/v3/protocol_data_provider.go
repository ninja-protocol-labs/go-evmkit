package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IProtocolDataProvider = (*ProtocolDataProvider)(nil)

// IProtocolDataProvider mirrors IPoolDataProvider.
type IProtocolDataProvider interface {
	IProtocolDataProviderReader
}

// ProtocolDataProvider calls any Aave V3 AaveProtocolDataProvider over a Client, found by GetPoolDataProvider on the market's provider.
type ProtocolDataProvider struct {
	*ProtocolDataProviderReader
}

// NewProtocolDataProvider returns a ProtocolDataProvider calling contracts via c.
func NewProtocolDataProvider(c rpc.Client) *ProtocolDataProvider {
	return &ProtocolDataProvider{
		ProtocolDataProviderReader: NewProtocolDataProviderReader(c),
	}
}
