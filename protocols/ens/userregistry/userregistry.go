// Package userregistry is a client for ENS v2's UserRegistry, the upgradeable PermissionedRegistry users deploy through a VerifiableFactory for their own subnames.
package userregistry

import (
	"github.com/ninja-protocol-labs/go-evmkit/protocols/ens/permissionedregistry"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUserRegistry = (*UserRegistry)(nil)

// IUserRegistry mirrors UserRegistry: PermissionedRegistry plus IEACGrantInitializable, IProxyAuthorization and UUPSUpgradeable.
type IUserRegistry interface {
	permissionedregistry.IPermissionedRegistry
	IUserRegistryReader
	IUserRegistryWriter
}

// UserRegistry calls any UserRegistry over a Client and holds no contract address.
type UserRegistry struct {
	*permissionedregistry.PermissionedRegistry
	*UserRegistryReader
	*UserRegistryWriter
}

// New returns a UserRegistry calling deployments via c.
func New(c rpc.Client) *UserRegistry {
	return &UserRegistry{
		PermissionedRegistry: permissionedregistry.New(c),
		UserRegistryReader:   NewUserRegistryReader(c),
		UserRegistryWriter:   NewUserRegistryWriter(c),
	}
}
