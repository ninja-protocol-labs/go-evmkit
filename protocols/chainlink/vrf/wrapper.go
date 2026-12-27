package vrf

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWrapper = (*Wrapper)(nil)

// IWrapper mirrors IVRFV2PlusWrapper and the public state of VRFV2PlusWrapper, leaving out the owner-only admin calls.
type IWrapper interface {
	IWrapperReader
	IWrapperWriter
}

// Wrapper calls a VRF v2.5 direct funding wrapper over a Client, so build it with NewWrapper and do not replace its embedded clients.
type Wrapper struct {
	*WrapperReader
	*WrapperWriter
}

// NewWrapper returns a Wrapper calling contracts via c.
func NewWrapper(c rpc.Client) *Wrapper {
	return &Wrapper{
		WrapperReader: NewWrapperReader(c),
		WrapperWriter: NewWrapperWriter(c),
	}
}
