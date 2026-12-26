package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IHub = (*Hub)(nil)

// IHub mirrors IHub's read surface, as its writes belong to spokes and governance.
type IHub interface {
	IHubReader
}

// Hub calls any Aave V4 Hub over a Client, so build it with NewHub and do not replace its embedded client.
type Hub struct {
	*HubReader
}

// NewHub returns a Hub calling contracts via c.
func NewHub(c rpc.Client) *Hub {
	return &Hub{
		HubReader: NewHubReader(c),
	}
}
