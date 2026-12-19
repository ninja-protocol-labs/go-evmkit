package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IQuoterImmutablesReader = (*QuoterImmutablesReader)(nil)

// IQuoterImmutablesReader is the read surface of IQuoterImmutables.
type IQuoterImmutablesReader interface {
	PoolManager(ctx context.Context, opts *bind.CallOptions, req *PoolManagerRequest) (*types.Address, error)
	MsgSender(ctx context.Context, opts *bind.CallOptions, req *MsgSenderRequest) (*types.Address, error)
}

// QuoterImmutablesReader implements IQuoterImmutablesReader over a Client.
type QuoterImmutablesReader struct {
	c rpc.Client
}

// NewQuoterImmutablesReader returns a QuoterImmutablesReader calling contracts via c.
func NewQuoterImmutablesReader(c rpc.Client) *QuoterImmutablesReader {
	return &QuoterImmutablesReader{
		c: c,
	}
}

// PoolManager returns the PoolManager req.Contract quotes against.
func (r *QuoterImmutablesReader) PoolManager(ctx context.Context, opts *bind.CallOptions, req *PoolManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: quoterPoolManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeQuoterPoolManager())
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: quoterPoolManager: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoterPoolManager(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: quoterPoolManager: %w", err)
	}

	return out, nil
}

// MsgSender returns req.Contract's current msgSender, the zero address outside a quote.
func (r *QuoterImmutablesReader) MsgSender(ctx context.Context, opts *bind.CallOptions, req *MsgSenderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: quoterMsgSender: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeQuoterMsgSender())
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: quoterMsgSender: %w", mapQuoterRevertError(err))
	}

	out, err := DecodeQuoterMsgSender(data)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: quoterMsgSender: %w", err)
	}

	return out, nil
}
