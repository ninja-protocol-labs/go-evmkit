package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerNotifierWriter = (*PositionManagerNotifierWriter)(nil)

// IPositionManagerNotifierWriter is the write surface of IPositionManagerNotifier.
type IPositionManagerNotifierWriter interface {
	Subscribe(ctx context.Context, opts *bind.TransactOptions, req *SubscribeRequest) (core.Transaction, error)
	Unsubscribe(ctx context.Context, opts *bind.TransactOptions, req *UnsubscribeRequest) (core.Transaction, error)
}

// PositionManagerNotifierWriter implements IPositionManagerNotifierWriter over a Client.
type PositionManagerNotifierWriter struct {
	c rpc.Client
}

// NewPositionManagerNotifierWriter returns a PositionManagerNotifierWriter calling contracts via c.
func NewPositionManagerNotifierWriter(c rpc.Client) *PositionManagerNotifierWriter {
	return &PositionManagerNotifierWriter{
		c: c,
	}
}

// Subscribe sends subscribe(tokenId, newSubscriber, data) on req.Contract, signed by opts.Signer.
func (w *PositionManagerNotifierWriter) Subscribe(ctx context.Context, opts *bind.TransactOptions, req *SubscribeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: subscribe: %w", err)
	}

	calldata, err := EncodeSubscribe(req.TokenID, req.Subscriber, req.Data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: subscribe: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: subscribe: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}

// Unsubscribe sends unsubscribe(tokenId) on req.Contract, signed by opts.Signer.
func (w *PositionManagerNotifierWriter) Unsubscribe(ctx context.Context, opts *bind.TransactOptions, req *UnsubscribeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: unsubscribe: %w", err)
	}

	calldata, err := EncodeUnsubscribe(req.TokenID)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: unsubscribe: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: unsubscribe: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}
