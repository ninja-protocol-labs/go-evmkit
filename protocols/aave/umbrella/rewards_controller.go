package umbrella

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRewardsController = (*RewardsController)(nil)

// IRewardsController mirrors the user surface of Umbrella's RewardsController, which pays stake token holders their rewards.
type IRewardsController interface {
	IRewardsControllerReader
	IRewardsControllerWriter
}

// RewardsController calls Umbrella's rewards controller over a Client.
type RewardsController struct {
	*RewardsControllerReader
	*RewardsControllerWriter
}

// NewRewardsController returns a RewardsController calling contracts via c.
func NewRewardsController(c rpc.Client) *RewardsController {
	return &RewardsController{
		RewardsControllerReader: NewRewardsControllerReader(c),
		RewardsControllerWriter: NewRewardsControllerWriter(c),
	}
}
