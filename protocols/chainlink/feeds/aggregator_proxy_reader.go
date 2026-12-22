package feeds

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAggregatorProxyReader = (*AggregatorProxyReader)(nil)

// IAggregatorProxyReader reads AggregatorProxy's phase state: the current aggregator and phase, each phase's aggregator and a pending proposal.
type IAggregatorProxyReader interface {
	Aggregator(ctx context.Context, opts *bind.CallOptions, req *AggregatorRequest) (*types.Address, error)
	PhaseID(ctx context.Context, opts *bind.CallOptions, req *PhaseIDRequest) (uint16, error)
	PhaseAggregators(ctx context.Context, opts *bind.CallOptions, req *PhaseAggregatorsRequest) (*types.Address, error)
	ProposedAggregator(ctx context.Context, opts *bind.CallOptions, req *ProposedAggregatorRequest) (*types.Address, error)
}

// AggregatorProxyReader implements IAggregatorProxyReader over a Client.
type AggregatorProxyReader struct {
	c rpc.Client
}

// NewAggregatorProxyReader returns an AggregatorProxyReader calling proxies via c.
func NewAggregatorProxyReader(c rpc.Client) *AggregatorProxyReader {
	return &AggregatorProxyReader{
		c: c,
	}
}

// Aggregator returns the aggregator behind req.Contract's current phase.
func (r *AggregatorProxyReader) Aggregator(ctx context.Context, opts *bind.CallOptions, req *AggregatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: aggregator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAggregator())
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: aggregator: %w", MapRevertError(err))
	}

	out, err := DecodeAggregator(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: aggregator: %w", err)
	}

	return out, nil
}

// PhaseID returns req.Contract's current phase, the top bits of every roundId it hands out.
func (r *AggregatorProxyReader) PhaseID(ctx context.Context, opts *bind.CallOptions, req *PhaseIDRequest) (uint16, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: phaseId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePhaseID())
	if err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: phaseId: %w", MapRevertError(err))
	}

	out, err := DecodePhaseID(data)
	if err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: phaseId: %w", err)
	}

	return out, nil
}

// PhaseAggregators returns the aggregator req.Contract used in phase req.PhaseID, or the zero address for a phase it never had.
func (r *AggregatorProxyReader) PhaseAggregators(ctx context.Context, opts *bind.CallOptions, req *PhaseAggregatorsRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: phaseAggregators: %w", err)
	}

	calldata, err := EncodePhaseAggregators(req.PhaseID)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: phaseAggregators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: phaseAggregators: %w", MapRevertError(err))
	}

	out, err := DecodePhaseAggregators(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: phaseAggregators: %w", err)
	}

	return out, nil
}

// ProposedAggregator returns the aggregator proposed for req.Contract's next phase, or the zero address when none is pending.
func (r *AggregatorProxyReader) ProposedAggregator(ctx context.Context, opts *bind.CallOptions, req *ProposedAggregatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: proposedAggregator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProposedAggregator())
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: proposedAggregator: %w", MapRevertError(err))
	}

	out, err := DecodeProposedAggregator(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: proposedAggregator: %w", err)
	}

	return out, nil
}
