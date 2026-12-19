package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolAddressesProvider = (*PoolAddressesProvider)(nil)

// IPoolAddressesProvider mirrors IPoolAddressesProvider's read surface.
type IPoolAddressesProvider interface {
	IPoolAddressesProviderReader
}

// PoolAddressesProvider calls any Aave V3 PoolAddressesProvider over a Client, where each market is identified by its provider.
type PoolAddressesProvider struct {
	*PoolAddressesProviderReader
}

// NewPoolAddressesProvider returns a PoolAddressesProvider calling contracts via c.
func NewPoolAddressesProvider(c rpc.Client) *PoolAddressesProvider {
	return &PoolAddressesProvider{
		PoolAddressesProviderReader: NewPoolAddressesProviderReader(c),
	}
}
