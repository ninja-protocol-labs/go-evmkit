package v2

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IFactory = (*Factory)(nil)

// IFactory mirrors IUniswapV2Factory.
type IFactory interface {
	IFactoryReader
	IFactoryWriter
}

// Factory calls any UniswapV2Factory deployment over a Client.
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
