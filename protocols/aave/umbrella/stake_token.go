package umbrella

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IStakeToken = (*StakeToken)(nil)

// IStakeToken mirrors UmbrellaStakeToken: an ERC-4626 vault with ERC-2612 share permits whose redeem and withdraw only pay inside a cooldown's withdrawal window.
type IStakeToken interface {
	erc4626.IERC4626
	erc2612.IERC2612Reader
	erc2612.IERC2612Writer
	IStakeTokenReader
	IStakeTokenWriter
}

// StakeToken calls any Umbrella stake token over a Client; its ERC-4626 calls map errors with erc4626.MapRevertError, so a closed window surfaces as erc4626.ErrExceededMaxRedeem.
type StakeToken struct {
	*erc4626.ERC4626
	*erc2612.ERC2612Reader
	*erc2612.ERC2612Writer
	*StakeTokenReader
	*StakeTokenWriter
}

// NewStakeToken returns a StakeToken calling contracts via c.
func NewStakeToken(c rpc.Client) *StakeToken {
	return &StakeToken{
		ERC4626:          erc4626.New(c),
		ERC2612Reader:    erc2612.NewERC2612Reader(c),
		ERC2612Writer:    erc2612.NewERC2612Writer(c),
		StakeTokenReader: NewStakeTokenReader(c),
		StakeTokenWriter: NewStakeTokenWriter(c),
	}
}
