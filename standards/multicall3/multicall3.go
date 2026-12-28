// Package multicall3 is a client for the Multicall3 contract (https://github.com/mds1/multicall), mirroring solidity/interfaces/IMulticall3.sol.
package multicall3

import (
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IMulticall3 = (*Multicall3)(nil)

var defaultMulticall3Address = types.MustNewAddressFromHex("0xcA11bde05977b3631167028862bE2a173976CA11")

// DefaultMulticall3Address returns the address Multicall3 is conventionally deployed at on most EVM chains (https://github.com/mds1/multicall).
func DefaultMulticall3Address() *types.Address {
	return defaultMulticall3Address.Copy()
}

// IMulticall3 mirrors IMulticall3.sol.
type IMulticall3 interface {
	IMulticall3Reader
	IMulticall3Writer
}

// Multicall3 calls any Multicall3 deployment over a Client.
type Multicall3 struct {
	*Multicall3Reader
	*Multicall3Writer
}

// New returns a Multicall3 calling contracts via c.
func New(c rpc.Client) *Multicall3 {
	return &Multicall3{
		Multicall3Reader: NewMulticall3Reader(c),
		Multicall3Writer: NewMulticall3Writer(c),
	}
}
