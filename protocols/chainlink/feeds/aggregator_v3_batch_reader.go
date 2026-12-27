package feeds

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAggregatorV3BatchReader = (*AggregatorV3BatchReader)(nil)

// IAggregatorV3BatchReader groups the Multicall3-backed batch reads, mirroring no Solidity interface.
type IAggregatorV3BatchReader interface {
	Prices(ctx context.Context, opts *bind.CallOptions, req *PricesRequest) ([]PriceResult, error)
	LatestRoundDataBatch(ctx context.Context, opts *bind.CallOptions, req *LatestRoundDataBatchRequest) ([]RoundResult, error)
	FeedMetadata(ctx context.Context, opts *bind.CallOptions, req *FeedMetadataRequest) ([]FeedMetadata, error)
	GetRoundDataBatch(ctx context.Context, opts *bind.CallOptions, req *GetRoundDataBatchRequest) ([]RoundResult, error)
}

// AggregatorV3BatchReader batches feed reads through Multicall3 over a Client.
type AggregatorV3BatchReader struct {
	c rpc.Client
}

// NewAggregatorV3BatchReader returns an AggregatorV3BatchReader calling Multicall3 via c.
func NewAggregatorV3BatchReader(c rpc.Client) *AggregatorV3BatchReader {
	return &AggregatorV3BatchReader{
		c: c,
	}
}

// Prices batches latestRoundData and decimals on each of req.Proxies via Multicall3 at req.Multicall, one row per proxy in order, copying req once at the start so validation, encoding and decoding see the same rows.
func (r *AggregatorV3BatchReader) Prices(ctx context.Context, opts *bind.CallOptions, req *PricesRequest) ([]PriceResult, error) {
	if req != nil {
		req = NewPricesRequest(req.Multicall, req.Proxies, req.AllowFailure)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: prices: %w", err)
	}

	calldata, err := EncodePrices(req.Proxies, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: prices: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: prices: %w", MapRevertError(err))
	}

	out, err := DecodePrices(req.Proxies, data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: prices: %w", err)
	}

	return out, nil
}

// LatestRoundDataBatch batches latestRoundData on each of req.Proxies via Multicall3 at req.Multicall, one row per proxy in order, copying req once at the start so validation, encoding and decoding see the same rows.
func (r *AggregatorV3BatchReader) LatestRoundDataBatch(ctx context.Context, opts *bind.CallOptions, req *LatestRoundDataBatchRequest) ([]RoundResult, error) {
	if req != nil {
		req = NewLatestRoundDataBatchRequest(req.Multicall, req.Proxies, req.AllowFailure)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundDataBatch: %w", err)
	}

	calldata, err := EncodeLatestRoundDataBatch(req.Proxies, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundDataBatch: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundDataBatch: %w", MapRevertError(err))
	}

	out, err := DecodeLatestRoundDataBatch(req.Proxies, data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: latestRoundDataBatch: %w", err)
	}

	return out, nil
}

// FeedMetadata batches decimals, description and version on each of req.Proxies via Multicall3 at req.Multicall, one row per proxy in order, copying req once at the start so validation, encoding and decoding see the same rows.
func (r *AggregatorV3BatchReader) FeedMetadata(ctx context.Context, opts *bind.CallOptions, req *FeedMetadataRequest) ([]FeedMetadata, error) {
	if req != nil {
		req = NewFeedMetadataRequest(req.Multicall, req.Proxies, req.AllowFailure)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: feedMetadata: %w", err)
	}

	calldata, err := EncodeFeedMetadata(req.Proxies, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: feedMetadata: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: feedMetadata: %w", MapRevertError(err))
	}

	out, err := DecodeFeedMetadata(req.Proxies, data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: feedMetadata: %w", err)
	}

	return out, nil
}

// GetRoundDataBatch batches getRoundData on each of req.Queries via Multicall3 at req.Multicall, one row per query in order, copying req once at the start so validation, encoding and decoding see the same rows.
func (r *AggregatorV3BatchReader) GetRoundDataBatch(ctx context.Context, opts *bind.CallOptions, req *GetRoundDataBatchRequest) ([]RoundResult, error) {
	if req != nil {
		req = NewGetRoundDataBatchRequest(req.Multicall, req.Queries, req.AllowFailure)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundDataBatch: %w", err)
	}

	calldata, err := EncodeGetRoundDataBatch(req.Queries, req.AllowFailure)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundDataBatch: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Multicall, calldata)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundDataBatch: %w", MapRevertError(err))
	}

	out, err := DecodeGetRoundDataBatch(req.Queries, data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: getRoundDataBatch: %w", err)
	}

	return out, nil
}
