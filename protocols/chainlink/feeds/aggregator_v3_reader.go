package feeds

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAggregatorV3Reader = (*AggregatorV3Reader)(nil)

// IAggregatorV3Reader is the read surface of IAggregatorV3.
type IAggregatorV3Reader interface {
	Decimals(ctx context.Context, opts *bind.CallOptions, req *DecimalsRequest) (uint8, error)
	Description(ctx context.Context, opts *bind.CallOptions, req *DescriptionRequest) (string, error)
	Version(ctx context.Context, opts *bind.CallOptions, req *VersionRequest) (*big.Int, error)
	GetRoundData(ctx context.Context, opts *bind.CallOptions, req *GetRoundDataRequest) (*RoundData, error)
	LatestRoundData(ctx context.Context, opts *bind.CallOptions, req *LatestRoundDataRequest) (*RoundData, error)
}

// AggregatorV3Reader implements IAggregatorV3Reader over a Client.
type AggregatorV3Reader struct {
	c rpc.Client
}

// NewAggregatorV3Reader returns an AggregatorV3Reader calling contracts via c.
func NewAggregatorV3Reader(c rpc.Client) *AggregatorV3Reader {
	return &AggregatorV3Reader{
		c: c,
	}
}

// Decimals returns the number of decimals req.Contract's answers are scaled by.
func (r *AggregatorV3Reader) Decimals(ctx context.Context, opts *bind.CallOptions, req *DecimalsRequest) (uint8, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: decimals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDecimals())
	if err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: decimals: %w", MapRevertError(err))
	}

	out, err := DecodeDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: decimals: %w", err)
	}

	return out, nil
}

// Description returns req.Contract's description, usually its pair such as "ETH / USD".
func (r *AggregatorV3Reader) Description(ctx context.Context, opts *bind.CallOptions, req *DescriptionRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("chainlinkfeeds: description: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDescription())
	if err != nil {
		return "", fmt.Errorf("chainlinkfeeds: description: %w", MapRevertError(err))
	}

	out, err := DecodeDescription(data)
	if err != nil {
		return "", fmt.Errorf("chainlinkfeeds: description: %w", err)
	}

	return out, nil
}

// Version returns the version of the aggregator behind req.Contract.
func (r *AggregatorV3Reader) Version(ctx context.Context, opts *bind.CallOptions, req *VersionRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: version: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeVersion())
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: version: %w", MapRevertError(err))
	}

	out, err := DecodeVersion(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: version: %w", err)
	}

	return out, nil
}

// GetRoundData returns round req.RoundID of req.Contract, ErrNoDataPresent when that round holds no data, or ErrRoundMismatch when the reply is for another round.
func (r *AggregatorV3Reader) GetRoundData(ctx context.Context, opts *bind.CallOptions, req *GetRoundDataRequest) (*RoundData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundData: %w", err)
	}

	calldata, err := EncodeGetRoundData(req.RoundID)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundData: %w", MapRevertError(err))
	}

	out, err := DecodeGetRoundData(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundData: %w", err)
	}

	if ops.BigIsZero(out.UpdatedAt) {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundData: %w: round %s has zero updatedAt", ErrNoDataPresent, req.RoundID)
	}

	if !ops.BigEq(out.RoundID, req.RoundID) {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundData: %w: asked for round %s, got round %s", ErrRoundMismatch, req.RoundID, out.RoundID)
	}

	return out, nil
}

// LatestRoundData returns req.Contract's latest round, or ErrNoDataPresent when the feed holds no data yet.
// Staleness is left to the caller via UpdatedAt.
func (r *AggregatorV3Reader) LatestRoundData(ctx context.Context, opts *bind.CallOptions, req *LatestRoundDataRequest) (*RoundData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLatestRoundData())
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundData: %w", MapRevertError(err))
	}

	out, err := DecodeLatestRoundData(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundData: %w", err)
	}

	if ops.BigIsZero(out.UpdatedAt) {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundData: %w: latest round has zero updatedAt", ErrNoDataPresent)
	}

	return out, nil
}
