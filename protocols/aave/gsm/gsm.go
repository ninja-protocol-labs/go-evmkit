package gsm

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IGSM = (*GSM)(nil)

// IGSM mirrors the GSM user surface: state, quotes, trades and their signed variants.
type IGSM interface {
	IGSMReader
	IGSMWriter
}

// GSM calls a GHO Stability Module over a Client.
type GSM struct {
	*GSMReader
	*GSMWriter
}

// NewGSM returns a GSM calling contracts via c.
func NewGSM(c rpc.Client) *GSM {
	return &GSM{
		GSMReader: NewGSMReader(c),
		GSMWriter: NewGSMWriter(c),
	}
}
