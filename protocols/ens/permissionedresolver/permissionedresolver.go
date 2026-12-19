// Package permissionedresolver is a client for ENSv2's PermissionedResolver: a UUPS resolver whose records are keyed by DNS-encoded name, read through resolve and written under EnhancedAccessControl roles.
package permissionedresolver

import (
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IPermissionedResolver = (*PermissionedResolver)(nil)

// IPermissionedResolver mirrors IPermissionedResolver with its record setters, IExtendedResolver, IMulticallable and IEnhancedAccessControl parents, plus the UUPS surface.
type IPermissionedResolver interface {
	enhancedaccesscontrol.IEnhancedAccessControl
	IPermissionedResolverReader
	IPermissionedResolverWriter
}

// PermissionedResolver calls any PermissionedResolver proxy over a Client and holds no contract address.
// grantRoles always reverts there, so use GrantSetterRoles or GrantRootRoles.
type PermissionedResolver struct {
	*erc165.ERC165
	*enhancedaccesscontrol.EnhancedAccessControl
	*PermissionedResolverReader
	*PermissionedResolverWriter
}

// New returns a PermissionedResolver calling deployments via c.
func New(c rpc.Client) *PermissionedResolver {
	return &PermissionedResolver{
		ERC165:                     erc165.New(c),
		EnhancedAccessControl:      enhancedaccesscontrol.New(c),
		PermissionedResolverReader: NewPermissionedResolverReader(c),
		PermissionedResolverWriter: NewPermissionedResolverWriter(c),
	}
}
