// Package reverseregistraradapter is a client for ENS v2's ReverseRegistrarAdapter, which claims addr.reverse records for contracts and HCAs through the L1 ReverseRegistrar.
package reverseregistraradapter

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IReverseRegistrarAdapter = (*ReverseRegistrarAdapter)(nil)

// IReverseRegistrarAdapter mirrors IReverseRegistrarAdapter plus its IContractNamer, HCAAuthorizer and ERC-165 surface.
type IReverseRegistrarAdapter interface {
	erc165.IERC165
	IReverseRegistrarAdapterReader
	IReverseRegistrarAdapterWriter
}

// ReverseRegistrarAdapter calls any ReverseRegistrarAdapter over a Client and holds no contract address.
type ReverseRegistrarAdapter struct {
	*erc165.ERC165
	*ReverseRegistrarAdapterReader
	*ReverseRegistrarAdapterWriter
}

// New returns a ReverseRegistrarAdapter calling deployments via c.
func New(c rpc.Client) *ReverseRegistrarAdapter {
	return &ReverseRegistrarAdapter{
		ERC165:                        erc165.New(c),
		ReverseRegistrarAdapterReader: NewReverseRegistrarAdapterReader(c),
		ReverseRegistrarAdapterWriter: NewReverseRegistrarAdapterWriter(c),
	}
}
