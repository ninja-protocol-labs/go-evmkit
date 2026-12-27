package feeds

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var (
	_ IAggregatorV3        = (*Aggregator)(nil)
	_ IAggregatorV3Batcher = (*Aggregator)(nil)
	_ ISequencerUptime     = (*Aggregator)(nil)
	_ IAggregatorProxy     = (*Aggregator)(nil)
)

// IAggregatorV3 mirrors AggregatorV3Interface.
type IAggregatorV3 interface {
	IAggregatorV3Reader
}

// IAggregatorV3Batcher groups the Multicall3-backed batch reads.
type IAggregatorV3Batcher interface {
	IAggregatorV3BatchReader
}

// ISequencerUptime groups the L2 Sequencer Uptime Feed reads.
type ISequencerUptime interface {
	ISequencerUptimeReader
}

// IAggregatorProxy groups the AggregatorProxy phase reads.
type IAggregatorProxy interface {
	IAggregatorProxyReader
}

// Aggregator calls any AggregatorV3Interface contract over a Client and holds no contract address, so one instance serves every feed.
type Aggregator struct {
	*AggregatorV3Reader
	*AggregatorV3BatchReader
	*SequencerUptimeReader
	*AggregatorProxyReader
}

// NewAggregator returns an Aggregator calling feeds via c with every reader set; use it instead of a struct literal, which leaves readers nil.
func NewAggregator(c rpc.Client) *Aggregator {
	return &Aggregator{
		AggregatorV3Reader:      NewAggregatorV3Reader(c),
		AggregatorV3BatchReader: NewAggregatorV3BatchReader(c),
		SequencerUptimeReader:   NewSequencerUptimeReader(c),
		AggregatorProxyReader:   NewAggregatorProxyReader(c),
	}
}
