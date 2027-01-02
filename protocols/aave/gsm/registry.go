package gsm

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRegistry = (*Registry)(nil)

// IRegistry mirrors the GsmRegistry views, leaving out the owner-only addGsm and removeGsm.
type IRegistry interface {
	IRegistryReader
}

// Registry reads a GsmRegistry over a Client.
type Registry struct {
	*RegistryReader
}

// NewRegistry returns a Registry calling contracts via c.
func NewRegistry(c rpc.Client) *Registry {
	return &Registry{
		RegistryReader: NewRegistryReader(c),
	}
}
