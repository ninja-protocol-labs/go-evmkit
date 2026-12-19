// Package permissionedregistry is a client for ENSv2's PermissionedRegistry: an ERC-1155 registry of labels whose token owners and root accounts act through EnhancedAccessControl roles.
package permissionedregistry

import (
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/enhancedaccesscontrol"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1155"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

var _ IPermissionedRegistry = (*PermissionedRegistry)(nil)

// IPermissionedRegistry mirrors IPermissionedRegistry with its IStandardRegistry, ERC-1155, IEnhancedAccessControl, IUnsafeTransferable and IContractNamer parents.
type IPermissionedRegistry interface {
	erc1155.IERC1155MetadataURI
	enhancedaccesscontrol.IEnhancedAccessControl
	IPermissionedRegistryReader
	IPermissionedRegistryWriter
}

// PermissionedRegistry calls any PermissionedRegistry deployment over a Client and holds no contract address.
type PermissionedRegistry struct {
	*erc165.ERC165
	*erc1155.ERC1155
	*enhancedaccesscontrol.EnhancedAccessControl
	*PermissionedRegistryReader
	*PermissionedRegistryWriter
}

// New returns a PermissionedRegistry calling deployments via c.
func New(c rpc.Client) *PermissionedRegistry {
	return &PermissionedRegistry{
		ERC165:                     erc165.New(c),
		ERC1155:                    erc1155.New(c),
		EnhancedAccessControl:      enhancedaccesscontrol.New(c),
		PermissionedRegistryReader: NewPermissionedRegistryReader(c),
		PermissionedRegistryWriter: NewPermissionedRegistryWriter(c),
	}
}
