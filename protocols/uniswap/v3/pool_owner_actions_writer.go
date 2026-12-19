package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPoolOwnerActionsWriter = (*PoolOwnerActionsWriter)(nil)

// IPoolOwnerActionsWriter is the write surface of IPoolOwnerActions.
type IPoolOwnerActionsWriter interface {
	SetFeeProtocol(ctx context.Context, opts *bind.TransactOptions, req *SetFeeProtocolRequest) (core.Transaction, error)
	CollectProtocol(ctx context.Context, opts *bind.TransactOptions, req *CollectProtocolRequest) (core.Transaction, error)
}

// PoolOwnerActionsWriter implements IPoolOwnerActionsWriter over a Client.
type PoolOwnerActionsWriter struct {
	c rpc.Client
}

// NewPoolOwnerActionsWriter returns a PoolOwnerActionsWriter calling contracts via c.
func NewPoolOwnerActionsWriter(c rpc.Client) *PoolOwnerActionsWriter {
	return &PoolOwnerActionsWriter{
		c: c,
	}
}

// SetFeeProtocol sets req.Contract's protocol fee share, signed by opts.Signer, and only the factory owner may call it.
func (w *PoolOwnerActionsWriter) SetFeeProtocol(ctx context.Context, opts *bind.TransactOptions, req *SetFeeProtocolRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: setFeeProtocol: %w", err)
	}

	calldata, err := EncodeSetFeeProtocol(req.FeeProtocol0, req.FeeProtocol1)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: setFeeProtocol: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: setFeeProtocol: %w", mapPoolRevertError(err))
	}

	return signed, nil
}

// CollectProtocol collects req.Contract's protocol fees, signed by opts.Signer, and only the factory owner may call it.
func (w *PoolOwnerActionsWriter) CollectProtocol(ctx context.Context, opts *bind.TransactOptions, req *CollectProtocolRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: collectProtocol: %w", err)
	}

	calldata, err := EncodeCollectProtocol(req.Recipient, req.Amount0Requested, req.Amount1Requested)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: collectProtocol: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: collectProtocol: %w", mapPoolRevertError(err))
	}

	return signed, nil
}
