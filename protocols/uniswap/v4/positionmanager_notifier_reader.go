package v4

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerNotifierReader = (*PositionManagerNotifierReader)(nil)

// IPositionManagerNotifierReader is the read surface of IPositionManagerNotifier.
type IPositionManagerNotifierReader interface {
	Subscriber(ctx context.Context, opts *bind.CallOptions, req *SubscriberRequest) (*types.Address, error)
	UnsubscribeGasLimit(ctx context.Context, opts *bind.CallOptions, req *UnsubscribeGasLimitRequest) (*big.Int, error)
}

// PositionManagerNotifierReader implements IPositionManagerNotifierReader over a Client.
type PositionManagerNotifierReader struct {
	c rpc.Client
}

// NewPositionManagerNotifierReader returns a PositionManagerNotifierReader calling contracts via c.
func NewPositionManagerNotifierReader(c rpc.Client) *PositionManagerNotifierReader {
	return &PositionManagerNotifierReader{
		c: c,
	}
}

// Subscriber returns the subscriber of position req.TokenID, the zero address if none.
func (r *PositionManagerNotifierReader) Subscriber(ctx context.Context, opts *bind.CallOptions, req *SubscriberRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: subscriber: %w", err)
	}

	calldata, err := EncodeSubscriber(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: subscriber: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: subscriber: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodeSubscriber(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: subscriber: %w", err)
	}

	return out, nil
}

// UnsubscribeGasLimit returns the gas req.Contract forwards to a subscriber's notifyUnsubscribe.
func (r *PositionManagerNotifierReader) UnsubscribeGasLimit(ctx context.Context, opts *bind.CallOptions, req *UnsubscribeGasLimitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: unsubscribeGasLimit: %w", err)
	}

	calldata, err := EncodeUnsubscribeGasLimit()
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: unsubscribeGasLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: unsubscribeGasLimit: %w", mapPositionManagerRevertError(err))
	}

	out, err := DecodeUnsubscribeGasLimit(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: unsubscribeGasLimit: %w", err)
	}

	return out, nil
}
