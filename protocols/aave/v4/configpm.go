package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ IConfigPositionManager = (*ConfigPositionManager)(nil)

// IConfigPositionManager mirrors the user surface of IConfigPositionManager, including its WithSig permits and ERC-5267 eip712Domain, leaving out admin calls, multicall and permitReserveUnderlying.
type IConfigPositionManager interface {
	erc5267.IERC5267
	IConfigPositionManagerReader
	IConfigPositionManagerWriter
}

// ConfigPositionManager calls an Aave V4 ConfigPositionManager over a Client, so build it with NewConfigPositionManager and do not replace its embedded clients.
type ConfigPositionManager struct {
	*erc5267.ERC5267
	*ConfigPositionManagerReader
	*ConfigPositionManagerWriter
}

// NewConfigPositionManager returns a ConfigPositionManager calling contracts via c.
func NewConfigPositionManager(c rpc.Client) *ConfigPositionManager {
	return &ConfigPositionManager{
		ERC5267:                     erc5267.New(c),
		ConfigPositionManagerReader: NewConfigPositionManagerReader(c),
		ConfigPositionManagerWriter: NewConfigPositionManagerWriter(c),
	}
}
