package ccip

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IOffRamp = (*OffRamp)(nil)

// IOffRamp mirrors the OffRamp 2.0.0 views and manual execution, leaving out admin calls.
type IOffRamp interface {
	IOffRampReader
	IOffRampWriter
}

// OffRamp calls a CCIP OffRamp over a Client, so build it with NewOffRamp and do not replace its embedded clients.
type OffRamp struct {
	*OffRampReader
	*OffRampWriter
}

// NewOffRamp returns an OffRamp calling contracts via c.
func NewOffRamp(c rpc.Client) *OffRamp {
	return &OffRamp{
		OffRampReader: NewOffRampReader(c),
		OffRampWriter: NewOffRampWriter(c),
	}
}
