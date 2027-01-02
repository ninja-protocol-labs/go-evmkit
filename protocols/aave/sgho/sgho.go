package sgho

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ ISGho = (*SGho)(nil)

// ISGho mirrors sGho: an ERC-4626 GHO vault with ERC-2612 share permits, a compounding yield index and depositWithPermit.
type ISGho interface {
	erc4626.IERC4626
	erc2612.IERC2612Reader
	erc2612.IERC2612Writer
	ISGhoReader
	ISGhoWriter
}

// SGho calls the sGHO vault over a Client, and its ERC-4626 calls map errors with erc4626.MapRevertError, where a zero-share deposit is erc4626.ErrUnknown.
type SGho struct {
	*erc4626.ERC4626
	*erc2612.ERC2612Reader
	*erc2612.ERC2612Writer
	*SGhoReader
	*SGhoWriter
}

// NewSGho returns an SGho calling contracts via c.
func NewSGho(c rpc.Client) *SGho {
	return &SGho{
		ERC4626:       erc4626.New(c),
		ERC2612Reader: erc2612.NewERC2612Reader(c),
		ERC2612Writer: erc2612.NewERC2612Writer(c),
		SGhoReader:    NewSGhoReader(c),
		SGhoWriter:    NewSGhoWriter(c),
	}
}
