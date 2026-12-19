// Package defaultreverseregistraradapter is a client for ENS v2's DefaultReverseRegistrarAdapter, which sets default.reverse names for contracts and HCAs through the DefaultReverseRegistrar.
package defaultreverseregistraradapter

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IDefaultReverseRegistrarAdapter = (*DefaultReverseRegistrarAdapter)(nil)

// IDefaultReverseRegistrarAdapter mirrors IDefaultReverseRegistrarAdapter plus its IContractNamer, HCAAuthorizer and ERC-165 surface.
type IDefaultReverseRegistrarAdapter interface {
	erc165.IERC165
	IDefaultReverseRegistrarAdapterReader
	IDefaultReverseRegistrarAdapterWriter
}

// DefaultReverseRegistrarAdapter calls any DefaultReverseRegistrarAdapter over a Client and holds no contract address.
type DefaultReverseRegistrarAdapter struct {
	*erc165.ERC165
	*DefaultReverseRegistrarAdapterReader
	*DefaultReverseRegistrarAdapterWriter
}

// New returns a DefaultReverseRegistrarAdapter calling deployments via c.
func New(c rpc.Client) *DefaultReverseRegistrarAdapter {
	return &DefaultReverseRegistrarAdapter{
		ERC165:                               erc165.New(c),
		DefaultReverseRegistrarAdapterReader: NewDefaultReverseRegistrarAdapterReader(c),
		DefaultReverseRegistrarAdapterWriter: NewDefaultReverseRegistrarAdapterWriter(c),
	}
}
