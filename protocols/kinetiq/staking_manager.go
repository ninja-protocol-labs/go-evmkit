package kinetiq

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakingManager = (*StakingManager)(nil)

// IStakingManager mirrors the staker surface of the Kinetiq StakingManager diamond.
type IStakingManager interface {
	IStakingManagerReader
	IStakingManagerWriter
}

// StakingManager calls the Kinetiq StakingManager over a Client.
type StakingManager struct {
	*StakingManagerReader
	*StakingManagerWriter
}

// NewStakingManager returns a StakingManager calling contracts via c.
func NewStakingManager(c rpc.Client) *StakingManager {
	return &StakingManager{
		StakingManagerReader: NewStakingManagerReader(c),
		StakingManagerWriter: NewStakingManagerWriter(c),
	}
}
