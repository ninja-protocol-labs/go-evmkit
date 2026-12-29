package morpho

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPublicAllocator = (*PublicAllocator)(nil)

// IPublicAllocator reads and calls a BluePublicAllocator, which moves a Vault V2's liquidity between Morpho Blue markets for a penalty.
type IPublicAllocator interface {
	IPublicAllocatorReader
	IPublicAllocatorWriter
}

// PublicAllocator is the BluePublicAllocator client.
type PublicAllocator struct {
	*PublicAllocatorReader
	*PublicAllocatorWriter
}

func NewPublicAllocator(c rpc.Client) *PublicAllocator {
	return &PublicAllocator{
		PublicAllocatorReader: NewPublicAllocatorReader(c),
		PublicAllocatorWriter: NewPublicAllocatorWriter(c),
	}
}
