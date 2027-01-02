package stakehub

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ IStakeCredit = (*StakeCredit)(nil)

// IStakeCredit mirrors a validator's StakeCredit: ERC-20 share and metadata reads, pooled BNB and the unbond queue.
type IStakeCredit interface {
	erc20.IERC20Reader
	erc20.IERC20MetadataReader
	IStakeCreditReader
}

// StakeCredit reads a validator's StakeCredit over a Client, and its shares only move through StakeHub.
type StakeCredit struct {
	*erc20.ERC20Reader
	*erc20.ERC20MetadataReader
	*StakeCreditReader
}

// NewStakeCredit returns a StakeCredit calling contracts via c.
func NewStakeCredit(c rpc.Client) *StakeCredit {
	return &StakeCredit{
		ERC20Reader:         erc20.NewERC20Reader(c),
		ERC20MetadataReader: erc20.NewERC20MetadataReader(c),
		StakeCreditReader:   NewStakeCreditReader(c),
	}
}
