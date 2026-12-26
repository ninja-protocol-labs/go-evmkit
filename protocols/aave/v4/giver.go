package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGiverPositionManager = (*GiverPositionManager)(nil)

// IGiverPositionManager mirrors the user surface of IGiverPositionManager, leaving out admin calls, multicall and permitReserveUnderlying.
type IGiverPositionManager interface {
	IGiverPositionManagerReader
	IGiverPositionManagerWriter
}

// GiverPositionManager calls an Aave V4 GiverPositionManager over a Client, so build it with NewGiverPositionManager and do not replace its embedded clients.
type GiverPositionManager struct {
	*GiverPositionManagerReader
	*GiverPositionManagerWriter
}

// NewGiverPositionManager returns a GiverPositionManager calling contracts via c.
func NewGiverPositionManager(c rpc.Client) *GiverPositionManager {
	return &GiverPositionManager{
		GiverPositionManagerReader: NewGiverPositionManagerReader(c),
		GiverPositionManagerWriter: NewGiverPositionManagerWriter(c),
	}
}
