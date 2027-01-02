package safetymodule

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IStakedTokenV3 = (*StakedTokenV3)(nil)

// IStakedTokenV3 mirrors StakedTokenV3's user surface: ERC-20 through erc20, permit through erc2612, and staking, cooldown, redeem and rewards.
type IStakedTokenV3 interface {
	erc20.IERC20Metadata
	erc2612.IERC2612Writer
	IStakedTokenReader
	IStakedTokenWriter
}

// StakedTokenV3 calls any StakedTokenV3 deployment over a Client; promoted ERC-20 and permit methods map only their own package's reverts, so pass their errors to MapRevertError.
type StakedTokenV3 struct {
	*erc20.ERC20
	*erc2612.ERC2612Writer
	*StakedTokenReader
	*StakedTokenWriter
}

// NewStakedTokenV3 returns a StakedTokenV3 calling contracts via c.
func NewStakedTokenV3(c rpc.Client) *StakedTokenV3 {
	return &StakedTokenV3{
		ERC20:             erc20.New(c),
		ERC2612Writer:     erc2612.NewERC2612Writer(c),
		StakedTokenReader: NewStakedTokenReader(c),
		StakedTokenWriter: NewStakedTokenWriter(c),
	}
}
