package vrf

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ICoordinator = (*Coordinator)(nil)

// ICoordinator mirrors IVRFCoordinatorV2Plus and the public state of VRFCoordinatorV2_5, leaving out the owner-only admin calls.
type ICoordinator interface {
	ICoordinatorReader
	ICoordinatorWriter
}

// Coordinator calls a VRF v2.5 coordinator over a Client, so build it with NewCoordinator and do not replace its embedded clients.
type Coordinator struct {
	*CoordinatorReader
	*CoordinatorWriter
}

// NewCoordinator returns a Coordinator calling contracts via c.
func NewCoordinator(c rpc.Client) *Coordinator {
	return &Coordinator{
		CoordinatorReader: NewCoordinatorReader(c),
		CoordinatorWriter: NewCoordinatorWriter(c),
	}
}
