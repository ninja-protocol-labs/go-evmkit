package stakehub

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeHub = (*StakeHub)(nil)

// IStakeHub mirrors the StakeHub delegator surface: parameters, validators, delegation and unbond claims.
type IStakeHub interface {
	IStakeHubReader
	IStakeHubWriter
}

// StakeHub calls the BSC StakeHub system contract over a Client.
type StakeHub struct {
	*StakeHubReader
	*StakeHubWriter
}

// NewStakeHub returns a StakeHub calling contracts via c.
func NewStakeHub(c rpc.Client) *StakeHub {
	return &StakeHub{
		StakeHubReader: NewStakeHubReader(c),
		StakeHubWriter: NewStakeHubWriter(c),
	}
}
