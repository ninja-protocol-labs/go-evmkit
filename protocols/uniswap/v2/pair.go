package v2

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IPair = (*Pair)(nil)

// IPair mirrors IUniswapV2Pair, embedding erc2612 (which embeds erc20) for the ERC20+Permit surface they share byte-for-byte.
type IPair interface {
	erc2612.IERC2612
	IPairReader
	IPairWriter
}

// Pair calls any UniswapV2Pair contract over a Client and holds no contract address, so one instance serves every pair.
type Pair struct {
	*erc2612.ERC2612
	*PairReader
	*PairWriter
}

// NewPair returns a Pair calling pairs via c.
func NewPair(c rpc.Client) *Pair {
	return &Pair{
		ERC2612:    erc2612.New(c),
		PairReader: NewPairReader(c),
		PairWriter: NewPairWriter(c),
	}
}
