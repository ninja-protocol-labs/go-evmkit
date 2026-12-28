package lido

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ ILido = (*Lido)(nil)

// ILido mirrors the Lido stETH user surface: ERC-20 and permit through erc2612, plus shares, staking and pool getters.
type ILido interface {
	erc2612.IERC2612
	ILidoReader
	ILidoWriter
}

// Lido calls the Lido stETH contract over a Client, whose promoted ERC-20 methods map only erc20 reverts, so pass their errors to MapRevertError.
// stETH balances move by shares, so a Transfer can deliver 1-2 wei less than its amount.
type Lido struct {
	*erc2612.ERC2612
	*LidoReader
	*LidoWriter
}

// NewLido returns a Lido calling contracts via c.
func NewLido(c rpc.Client) *Lido {
	return &Lido{
		ERC2612:    erc2612.New(c),
		LidoReader: NewLidoReader(c),
		LidoWriter: NewLidoWriter(c),
	}
}
