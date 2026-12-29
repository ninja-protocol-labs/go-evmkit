package morpho

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBundles = (*Bundles)(nil)

// IBundles simulates and sends the Morpho bundles: VaultBundlesV1, VaultExitBundlesV1 and BlueBundlesV1, each at its own address.
type IBundles interface {
	IBundlesReader
	IBundlesWriter
}

// Bundles is the Morpho bundles client; pass each bundle's address as the request Contract.
type Bundles struct {
	*BundlesReader
	*BundlesWriter
}

func NewBundles(c rpc.Client) *Bundles {
	return &Bundles{
		BundlesReader: NewBundlesReader(c),
		BundlesWriter: NewBundlesWriter(c),
	}
}
