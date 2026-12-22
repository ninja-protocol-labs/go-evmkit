package feeds

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ISequencerUptimeReader = (*SequencerUptimeReader)(nil)

// ISequencerUptimeReader reads an L2 Sequencer Uptime Feed, an AggregatorV3 proxy whose answer is a status rather than a price, mirroring no Solidity interface.
type ISequencerUptimeReader interface {
	SequencerStatus(ctx context.Context, opts *bind.CallOptions, req *SequencerStatusRequest) (*SequencerStatus, error)
}

// SequencerUptimeReader reads sequencer uptime feeds over a Client.
type SequencerUptimeReader struct {
	c rpc.Client
}

// NewSequencerUptimeReader returns a SequencerUptimeReader calling feeds via c.
func NewSequencerUptimeReader(c rpc.Client) *SequencerUptimeReader {
	return &SequencerUptimeReader{
		c: c,
	}
}

// SequencerStatus reads req.Contract's latest round as a sequencer status, reporting ErrSequencerNotInitialized before ErrNoDataPresent so an uninitialized feed is never read as up.
func (r *SequencerUptimeReader) SequencerStatus(ctx context.Context, opts *bind.CallOptions, req *SequencerStatusRequest) (*SequencerStatus, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: sequencerStatus: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLatestRoundData())
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: sequencerStatus: %w", MapRevertError(err))
	}

	out, err := DecodeSequencerStatus(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: sequencerStatus: %w", err)
	}

	return out, nil
}
