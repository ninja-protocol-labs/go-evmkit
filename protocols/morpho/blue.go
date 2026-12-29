package morpho

import "github.com/ninja-protocol-labs/go-evmkit/rpc"

var _ IBlue = (*Blue)(nil)

// IBlue is the Morpho Blue client surface.
type IBlue interface {
	IBlueReader
	IBlueWriter
}

// Blue reads and writes Morpho Blue, its IRMs and its oracles.
type Blue struct {
	*BlueReader
	*BlueWriter
}

func NewBlue(c rpc.Client) *Blue {
	return &Blue{
		BlueReader: NewBlueReader(c),
		BlueWriter: NewBlueWriter(c),
	}
}
