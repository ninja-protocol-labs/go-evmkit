// Package l2reverseregistrar is a client for ENS's L2ReverseRegistrar, the ENSIP-19 registrar holding primary names for one L2's coin type.
package l2reverseregistrar

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IL2ReverseRegistrar = (*L2ReverseRegistrar)(nil)

// IL2ReverseRegistrar mirrors IL2ReverseRegistrar, IStandaloneReverseRegistrar, coinType and ERC-165, leaving out Base's owner-only migration surface.
type IL2ReverseRegistrar interface {
	erc165.IERC165
	IL2ReverseRegistrarReader
	IL2ReverseRegistrarWriter
}

// L2ReverseRegistrar calls any L2ReverseRegistrar over a Client and holds no contract address.
type L2ReverseRegistrar struct {
	*erc165.ERC165
	*L2ReverseRegistrarReader
	*L2ReverseRegistrarWriter
}

// New returns an L2ReverseRegistrar calling deployments via c.
func New(c rpc.Client) *L2ReverseRegistrar {
	return &L2ReverseRegistrar{
		ERC165:                   erc165.New(c),
		L2ReverseRegistrarReader: NewL2ReverseRegistrarReader(c),
		L2ReverseRegistrarWriter: NewL2ReverseRegistrarWriter(c),
	}
}
