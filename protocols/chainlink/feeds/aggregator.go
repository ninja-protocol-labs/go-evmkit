package feeds

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAggregatorV3 = (*Aggregator)(nil)

// IAggregatorV3 mirrors AggregatorV3Interface.
type IAggregatorV3 interface {
	IAggregatorV3Reader
}

// Aggregator calls any AggregatorV3Interface contract over a Client and holds no contract address, so one instance serves every feed.
type Aggregator struct {
	*AggregatorV3Reader
}

// NewAggregator returns an Aggregator calling feeds via c.
func NewAggregator(c rpc.Client) *Aggregator {
	return &Aggregator{
		AggregatorV3Reader: NewAggregatorV3Reader(c),
	}
}
