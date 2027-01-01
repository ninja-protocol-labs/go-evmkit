package rocketpool

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositPool = (*DepositPool)(nil)

// IDepositPool mirrors the RocketDepositPool user surface, whose address RocketStorage resolves under ContractDepositPool and changes on upgrade.
type IDepositPool interface {
	IDepositPoolReader
	IDepositPoolWriter
}

// DepositPool calls the RocketDepositPool contract over a Client, and a replaced deposit pool reverts with ErrOutdatedContract.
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
