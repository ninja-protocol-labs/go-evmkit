package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ ITakerPositionManager = (*TakerPositionManager)(nil)

// ITakerPositionManager mirrors the user surface of ITakerPositionManager, including its WithSig permits and ERC-5267 eip712Domain, leaving out admin calls, multicall and permitReserveUnderlying.
type ITakerPositionManager interface {
	erc5267.IERC5267
	ITakerPositionManagerReader
	ITakerPositionManagerWriter
}

// TakerPositionManager calls an Aave V4 TakerPositionManager over a Client, so build it with NewTakerPositionManager and do not replace its embedded clients.
type TakerPositionManager struct {
	*erc5267.ERC5267
	*TakerPositionManagerReader
	*TakerPositionManagerWriter
}

// NewTakerPositionManager returns a TakerPositionManager calling contracts via c.
func NewTakerPositionManager(c rpc.Client) *TakerPositionManager {
	return &TakerPositionManager{
		ERC5267:                    erc5267.New(c),
		TakerPositionManagerReader: NewTakerPositionManagerReader(c),
		TakerPositionManagerWriter: NewTakerPositionManagerWriter(c),
	}
}
