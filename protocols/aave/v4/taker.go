package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITakerPositionManager = (*TakerPositionManager)(nil)

// ITakerPositionManager mirrors the user surface of ITakerPositionManager, leaving out the WithSig permits, admin calls, multicall and permitReserveUnderlying.
type ITakerPositionManager interface {
	ITakerPositionManagerReader
	ITakerPositionManagerWriter
}

// TakerPositionManager calls an Aave V4 TakerPositionManager over a Client, so build it with NewTakerPositionManager and do not replace its embedded clients.
type TakerPositionManager struct {
	*TakerPositionManagerReader
	*TakerPositionManagerWriter
}

// NewTakerPositionManager returns a TakerPositionManager calling contracts via c.
func NewTakerPositionManager(c rpc.Client) *TakerPositionManager {
	return &TakerPositionManager{
		TakerPositionManagerReader: NewTakerPositionManagerReader(c),
		TakerPositionManagerWriter: NewTakerPositionManagerWriter(c),
	}
}
