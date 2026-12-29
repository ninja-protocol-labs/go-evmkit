package morpho

import "github.com/ninja-protocol-labs/go-evmkit/rpc"

var _ IMidnight = (*Midnight)(nil)

// IMidnight is the Morpho Midnight client surface for existing lenders and borrowers.
type IMidnight interface {
	IMidnightReader
	IMidnightWriter
}

// Midnight reads and writes Morpho Midnight, the fixed-rate fixed-maturity lending market.
type Midnight struct {
	*MidnightReader
	*MidnightWriter
}

func NewMidnight(c rpc.Client) *Midnight {
	return &Midnight{
		MidnightReader: NewMidnightReader(c),
		MidnightWriter: NewMidnightWriter(c),
	}
}
