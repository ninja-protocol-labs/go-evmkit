// Package defaultreverseregistrar is a client for ENS's DefaultReverseRegistrar, the ENSIP-19 default.reverse registrar that holds an address's primary name on every chain.
package defaultreverseregistrar

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

var _ IDefaultReverseRegistrar = (*DefaultReverseRegistrar)(nil)

// IDefaultReverseRegistrar mirrors IDefaultReverseRegistrar and IStandaloneReverseRegistrar, plus Controllable and its Ownable parent.
type IDefaultReverseRegistrar interface {
	erc173.IERC173
	IDefaultReverseRegistrarReader
	IDefaultReverseRegistrarWriter
}

// DefaultReverseRegistrar calls any DefaultReverseRegistrar over a Client and holds no contract address.
type DefaultReverseRegistrar struct {
	*erc173.ERC173
	*DefaultReverseRegistrarReader
	*DefaultReverseRegistrarWriter
}

// New returns a DefaultReverseRegistrar calling deployments via c.
func New(c rpc.Client) *DefaultReverseRegistrar {
	return &DefaultReverseRegistrar{
		ERC173:                        erc173.New(c),
		DefaultReverseRegistrarReader: NewDefaultReverseRegistrarReader(c),
		DefaultReverseRegistrarWriter: NewDefaultReverseRegistrarWriter(c),
	}
}
