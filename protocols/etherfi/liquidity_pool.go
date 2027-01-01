package etherfi

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ILiquidityPool = (*LiquidityPool)(nil)

// ILiquidityPool mirrors the ether.fi LiquidityPool user surface: staking ETH for eETH, withdrawal requests, share conversions and pool getters.
type ILiquidityPool interface {
	ILiquidityPoolReader
	ILiquidityPoolWriter
}

// LiquidityPool calls the ether.fi LiquidityPool contract over a Client.
type LiquidityPool struct {
	*LiquidityPoolReader
	*LiquidityPoolWriter
}

// NewLiquidityPool returns a LiquidityPool calling contracts via c.
func NewLiquidityPool(c rpc.Client) *LiquidityPool {
	return &LiquidityPool{
		LiquidityPoolReader: NewLiquidityPoolReader(c),
		LiquidityPoolWriter: NewLiquidityPoolWriter(c),
	}
}
