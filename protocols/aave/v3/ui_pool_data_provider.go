package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUiPoolDataProvider = (*UiPoolDataProvider)(nil)

// IUiPoolDataProvider mirrors IUiPoolDataProviderV3's read surface as of V3.8.
type IUiPoolDataProvider interface {
	IUiPoolDataProviderReader
}

// UiPoolDataProvider calls a V3.8-layout UiPoolDataProviderV3 over a Client, and older deployments fail to decode.
type UiPoolDataProvider struct {
	*UiPoolDataProviderReader
}

// NewUiPoolDataProvider returns a UiPoolDataProvider calling contracts via c.
func NewUiPoolDataProvider(c rpc.Client) *UiPoolDataProvider {
	return &UiPoolDataProvider{
		UiPoolDataProviderReader: NewUiPoolDataProviderReader(c),
	}
}
