package kelp

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositPool = (*DepositPool)(nil)

// IDepositPool mirrors the depositor surface of the Kelp LRTDepositPool.
type IDepositPool interface {
	IDepositPoolReader
	IDepositPoolWriter
}

// DepositPool calls the Kelp LRTDepositPool over a Client.
type DepositPool struct {
	*DepositPoolReader
	*DepositPoolWriter
}

// NewDepositPool returns a DepositPool calling contracts via c.
func NewDepositPool(c rpc.Client) *DepositPool {
	return &DepositPool{
		DepositPoolReader: NewDepositPoolReader(c),
		DepositPoolWriter: NewDepositPoolWriter(c),
	}
}
