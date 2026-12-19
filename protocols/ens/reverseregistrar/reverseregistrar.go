// Package reverseregistrar is a client for ENS's L1 ReverseRegistrar, the addr.reverse registrar that ENS v2's ReverseRegistrarAdapter forwards to.
package reverseregistrar

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip181"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5313"
)

var _ IReverseRegistrar = (*ReverseRegistrar)(nil)

// IReverseRegistrar mirrors ENS's ReverseRegistrar: EIP-181 plus the claimForAddr/setNameForAddr, Controllable and v4 Ownable surface.
type IReverseRegistrar interface {
	eip181.IEIP181
	erc5313.IERC5313
	IReverseRegistrarReader
	IReverseRegistrarWriter
}

// ReverseRegistrar calls any ENS ReverseRegistrar over a Client and holds no contract address.
type ReverseRegistrar struct {
	*eip181.EIP181
	*erc5313.ERC5313
	*ReverseRegistrarReader
	*ReverseRegistrarWriter
}

// New returns a ReverseRegistrar calling deployments via c.
func New(c rpc.Client) *ReverseRegistrar {
	return &ReverseRegistrar{
		EIP181:                 eip181.New(c),
		ERC5313:                erc5313.New(c),
		ReverseRegistrarReader: NewReverseRegistrarReader(c),
		ReverseRegistrarWriter: NewReverseRegistrarWriter(c),
	}
}
