package ccip

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ITokenAdminRegistry = (*TokenAdminRegistry)(nil)

// ITokenAdminRegistry mirrors the TokenAdminRegistry views, leaving out the administrator and owner calls.
type ITokenAdminRegistry interface {
	ITokenAdminRegistryReader
}

// TokenAdminRegistry reads a CCIP TokenAdminRegistry over a Client, so build it with NewTokenAdminRegistry and do not replace its embedded client.
type TokenAdminRegistry struct {
	*TokenAdminRegistryReader
}

// NewTokenAdminRegistry returns a TokenAdminRegistry calling contracts via c.
func NewTokenAdminRegistry(c rpc.Client) *TokenAdminRegistry {
	return &TokenAdminRegistry{
		TokenAdminRegistryReader: NewTokenAdminRegistryReader(c),
	}
}
