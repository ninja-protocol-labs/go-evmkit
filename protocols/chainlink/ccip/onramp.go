package ccip

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IOnRamp = (*OnRamp)(nil)

// IOnRamp mirrors the OnRamp 2.0.0 views; sends go through the Router and admin calls are left out.
type IOnRamp interface {
	IOnRampReader
}

// OnRamp reads a CCIP OnRamp over a Client, so build it with NewOnRamp and do not replace its embedded client.
type OnRamp struct {
	*OnRampReader
}

// NewOnRamp returns an OnRamp calling contracts via c.
func NewOnRamp(c rpc.Client) *OnRamp {
	return &OnRamp{
		OnRampReader: NewOnRampReader(c),
	}
}
