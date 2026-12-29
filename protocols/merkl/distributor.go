package merkl

import "github.com/ninja-protocol-labs/go-evmkit/rpc"

var _ IDistributor = (*Distributor)(nil)

// IDistributor is the Merkl Distributor client surface for reward claimers.
type IDistributor interface {
	IDistributorReader
	IDistributorWriter
}

// Distributor reads and writes the Merkl Distributor.
type Distributor struct {
	*DistributorReader
	*DistributorWriter
}

func NewDistributor(c rpc.Client) *Distributor {
	return &Distributor{
		DistributorReader: NewDistributorReader(c),
		DistributorWriter: NewDistributorWriter(c),
	}
}
