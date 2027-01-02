package safetymodule

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakedAaveV3 = (*StakedAaveV3)(nil)

// IStakedAaveV3 mirrors StakedAaveV3, the stkAAVE implementation: IStakedTokenV3 plus claimRewardsAndStake, since its reward and staked token are both AAVE.
type IStakedAaveV3 interface {
	IStakedTokenV3
	IStakedAaveReader
	IStakedAaveWriter
}

// StakedAaveV3 calls stkAAVE over a Client.
type StakedAaveV3 struct {
	*StakedTokenV3
	*StakedAaveReader
	*StakedAaveWriter
}

// NewStakedAaveV3 returns a StakedAaveV3 calling contracts via c.
func NewStakedAaveV3(c rpc.Client) *StakedAaveV3 {
	return &StakedAaveV3{
		StakedTokenV3:    NewStakedTokenV3(c),
		StakedAaveReader: NewStakedAaveReader(c),
		StakedAaveWriter: NewStakedAaveWriter(c),
	}
}
