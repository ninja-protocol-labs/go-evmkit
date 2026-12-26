package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISpoke = (*Spoke)(nil)

// ISpoke mirrors ISpoke's user-facing surface.
type ISpoke interface {
	ISpokeReader
	ISpokeWriter
}

// Spoke calls any Aave V4 Spoke proxy over a Client, so build it with NewSpoke and do not replace its embedded clients.
type Spoke struct {
	*SpokeReader
	*SpokeWriter
}

// NewSpoke returns a Spoke calling contracts via c.
func NewSpoke(c rpc.Client) *Spoke {
	return &Spoke{
		SpokeReader: NewSpokeReader(c),
		SpokeWriter: NewSpokeWriter(c),
	}
}
