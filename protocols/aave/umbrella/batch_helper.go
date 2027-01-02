package umbrella

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBatchHelper = (*BatchHelper)(nil)

// IBatchHelper mirrors UmbrellaBatchHelper, which routes tokens, aTokens and StataTokens into and out of stake tokens and batches permits.
type IBatchHelper interface {
	IBatchHelperReader
	IBatchHelperWriter
}

// BatchHelper calls UmbrellaBatchHelper over a Client.
type BatchHelper struct {
	*BatchHelperReader
	*BatchHelperWriter
}

// NewBatchHelper returns a BatchHelper calling contracts via c.
func NewBatchHelper(c rpc.Client) *BatchHelper {
	return &BatchHelper{
		BatchHelperReader: NewBatchHelperReader(c),
		BatchHelperWriter: NewBatchHelperWriter(c),
	}
}
