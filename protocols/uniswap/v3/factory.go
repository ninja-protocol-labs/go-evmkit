package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IFactory = (*Factory)(nil)

// IFactory mirrors IUniswapV3Factory.
type IFactory interface {
	IFactoryReader
	IFactoryWriter
}

// Factory calls any UniswapV3Factory contract over a Client and holds no contract address, so one instance serves every deployment.
type Factory struct {
	*FactoryReader
	*FactoryWriter
}

// NewFactory returns a Factory calling factories via c.
func NewFactory(c rpc.Client) *Factory {
	return &Factory{
		FactoryReader: NewFactoryReader(c),
		FactoryWriter: NewFactoryWriter(c),
	}
}
