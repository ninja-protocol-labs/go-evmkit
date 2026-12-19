// Package enhancedaccesscontrol is a client for ENSv2's EnhancedAccessControl: per-resource role bitmaps with root overrides and 4-bit assignee counts, shared by the v2 registries and resolvers.
package enhancedaccesscontrol

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IEnhancedAccessControl = (*EnhancedAccessControl)(nil)

// IEnhancedAccessControl mirrors IEnhancedAccessControl.
type IEnhancedAccessControl interface {
	erc165.IERC165
	IEnhancedAccessControlReader
	IEnhancedAccessControlWriter
}

// EnhancedAccessControl calls any EnhancedAccessControl deployment over a Client and holds no contract address.
type EnhancedAccessControl struct {
	*erc165.ERC165
	*EnhancedAccessControlReader
	*EnhancedAccessControlWriter
}

// New returns an EnhancedAccessControl calling deployments via c.
func New(c rpc.Client) *EnhancedAccessControl {
	return &EnhancedAccessControl{
		ERC165:                      erc165.New(c),
		EnhancedAccessControlReader: NewEnhancedAccessControlReader(c),
		EnhancedAccessControlWriter: NewEnhancedAccessControlWriter(c),
	}
}
