package staking

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStaking = (*Staking)(nil)

// IStaking mirrors the delegator surface of the Monad staking precompile.
type IStaking interface {
	IStakingReader
	IStakingWriter
}

// Staking calls the Monad staking precompile over a Client.
type Staking struct {
	*StakingReader
	*StakingWriter
}

// NewStaking returns a Staking calling the precompile via c.
func NewStaking(c rpc.Client) *Staking {
	return &Staking{
		StakingReader: NewStakingReader(c),
		StakingWriter: NewStakingWriter(c),
	}
}
