package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolOwnerActionsReader = (*PoolOwnerActionsReader)(nil)

// IPoolOwnerActionsReader is the read surface of IPoolOwnerActions.
type IPoolOwnerActionsReader interface {
	CallCollectProtocol(ctx context.Context, opts *bind.CallOptions, req *CollectProtocolRequest) (*big.Int, *big.Int, error)
}

// PoolOwnerActionsReader implements IPoolOwnerActionsReader over a Client.
type PoolOwnerActionsReader struct {
	c rpc.Client
}

// NewPoolOwnerActionsReader returns a PoolOwnerActionsReader calling contracts via c.
func NewPoolOwnerActionsReader(c rpc.Client) *PoolOwnerActionsReader {
	return &PoolOwnerActionsReader{
		c: c,
	}
}

// CallCollectProtocol runs collectProtocol via eth_call as opts.From, returning (amount0, amount1) or the revert.
func (r *PoolOwnerActionsReader) CallCollectProtocol(ctx context.Context, opts *bind.CallOptions, req *CollectProtocolRequest) (*big.Int, *big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollectProtocol: %w", err)
	}

	calldata, err := EncodeCollectProtocol(req.Recipient, req.Amount0Requested, req.Amount1Requested)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollectProtocol: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollectProtocol: %w", mapPoolRevertError(err))
	}

	amount0, amount1, err := DecodeCollectProtocol(data)
	if err != nil {
		return nil, nil, fmt.Errorf("uniswapv3: callCollectProtocol: %w", err)
	}

	return amount0, amount1, nil
}
