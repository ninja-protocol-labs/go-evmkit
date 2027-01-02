package stakemanager

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeManager = (*StakeManager)(nil)

// IStakeManager mirrors the StakeManager read surface a delegator needs, since delegations go through each ValidatorShare.
type IStakeManager interface {
	IStakeManagerReader
}

// StakeManager reads the Polygon PoS StakeManager on Ethereum over a Client.
type StakeManager struct {
	*StakeManagerReader
}

// NewStakeManager returns a StakeManager calling contracts via c.
func NewStakeManager(c rpc.Client) *StakeManager {
	return &StakeManager{
		StakeManagerReader: NewStakeManagerReader(c),
	}
}
