package ethena

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IStakedUSDe = (*StakedUSDe)(nil)

// IStakedUSDe mirrors StakedUSDeV2: an ERC-4626 vault over USDe with ERC-2612 share permits, whose withdraw and redeem give way to cooldowns while a cooldown duration is set.
type IStakedUSDe interface {
	erc4626.IERC4626
	erc2612.IERC2612Reader
	erc2612.IERC2612Writer
	IStakedVaultReader
	IStakedVaultWriter
}

// StakedUSDe calls the Ethereum sUSDe vault over a Client, its deposit, mint, withdraw and redeem coming from the StakedVault reader and writer, so build it with NewStakedUSDe; calling through the ERC4626 field skips the opts checks and Ethena error mapping.
type StakedUSDe struct {
	*erc4626.ERC4626
	*erc2612.ERC2612Reader
	*erc2612.ERC2612Writer
	*StakedVaultReader
	*StakedVaultWriter
}

// NewStakedUSDe returns a StakedUSDe calling contracts via c.
func NewStakedUSDe(c rpc.Client) *StakedUSDe {
	return &StakedUSDe{
		ERC4626:           erc4626.New(c),
		ERC2612Reader:     erc2612.NewERC2612Reader(c),
		ERC2612Writer:     erc2612.NewERC2612Writer(c),
		StakedVaultReader: NewStakedVaultReader(c),
		StakedVaultWriter: NewStakedVaultWriter(c),
	}
}
