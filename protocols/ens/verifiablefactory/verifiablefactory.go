// Package verifiablefactory is a client for ENS's VerifiableFactory, which deploys CREATE2 clone proxies that can prove they came from it, and for the UUPSProxyLogic those proxies run.
package verifiablefactory

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IVerifiableFactory = (*VerifiableFactory)(nil)

// IVerifiableFactory mirrors IVerifiableFactory and the IUUPSProxy / IProxyAuthorization surface of the proxies it deploys.
type IVerifiableFactory interface {
	IVerifiableFactoryReader
	IVerifiableFactoryWriter
}

// VerifiableFactory calls any VerifiableFactory and its proxies over a Client and holds no contract address.
type VerifiableFactory struct {
	*VerifiableFactoryReader
	*VerifiableFactoryWriter
}

// New returns a VerifiableFactory calling deployments via c.
func New(c rpc.Client) *VerifiableFactory {
	return &VerifiableFactory{
		VerifiableFactoryReader: NewVerifiableFactoryReader(c),
		VerifiableFactoryWriter: NewVerifiableFactoryWriter(c),
	}
}
