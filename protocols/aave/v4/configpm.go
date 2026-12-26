package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IConfigPositionManager = (*ConfigPositionManager)(nil)

// IConfigPositionManager mirrors the user surface of IConfigPositionManager, leaving out the WithSig permits, admin calls, multicall and permitReserveUnderlying.
type IConfigPositionManager interface {
	IConfigPositionManagerReader
	IConfigPositionManagerWriter
}

// ConfigPositionManager calls an Aave V4 ConfigPositionManager over a Client, so build it with NewConfigPositionManager and do not replace its embedded clients.
type ConfigPositionManager struct {
	*ConfigPositionManagerReader
	*ConfigPositionManagerWriter
}

// NewConfigPositionManager returns a ConfigPositionManager calling contracts via c.
func NewConfigPositionManager(c rpc.Client) *ConfigPositionManager {
	return &ConfigPositionManager{
		ConfigPositionManagerReader: NewConfigPositionManagerReader(c),
		ConfigPositionManagerWriter: NewConfigPositionManagerWriter(c),
	}
}
