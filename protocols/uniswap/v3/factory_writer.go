package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IFactoryWriter = (*FactoryWriter)(nil)

// IFactoryWriter is the write surface of IFactory.
type IFactoryWriter interface {
	CreatePool(ctx context.Context, opts *bind.TransactOptions, req *CreatePoolRequest) (core.Transaction, error)
	SetOwner(ctx context.Context, opts *bind.TransactOptions, req *SetOwnerRequest) (core.Transaction, error)
	EnableFeeAmount(ctx context.Context, opts *bind.TransactOptions, req *EnableFeeAmountRequest) (core.Transaction, error)
}

// FactoryWriter implements IFactoryWriter over a Client.
type FactoryWriter struct {
	c rpc.Client
}

// NewFactoryWriter returns a FactoryWriter calling contracts via c.
func NewFactoryWriter(c rpc.Client) *FactoryWriter {
	return &FactoryWriter{
		c: c,
	}
}

// CreatePool sends createPool(tokenA, tokenB, fee) on req.Contract, signed by opts.Signer, and the new pool comes back via ExtractPoolCreated.
func (w *FactoryWriter) CreatePool(ctx context.Context, opts *bind.TransactOptions, req *CreatePoolRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: createPool: %w", err)
	}

	calldata, err := EncodeCreatePool(req.TokenA, req.TokenB, req.Fee)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: createPool: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: createPool: %w", mapFactoryRevertError(err))
	}

	return signed, nil
}

// SetOwner sends setOwner(_owner) on req.Contract, signed by opts.Signer, which must be the owner or it reverts with ErrReverted.
func (w *FactoryWriter) SetOwner(ctx context.Context, opts *bind.TransactOptions, req *SetOwnerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: setOwner: %w", err)
	}

	calldata, err := EncodeSetOwner(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: setOwner: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: setOwner: %w", mapFactoryRevertError(err))
	}

	return signed, nil
}

// EnableFeeAmount sends enableFeeAmount(fee, tickSpacing) on req.Contract, signed by opts.Signer, which must be the owner or it reverts with ErrReverted.
func (w *FactoryWriter) EnableFeeAmount(ctx context.Context, opts *bind.TransactOptions, req *EnableFeeAmountRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv3: enableFeeAmount: %w", err)
	}

	calldata, err := EncodeEnableFeeAmount(req.Fee, req.TickSpacing)
	if err != nil {
		return nil, fmt.Errorf("uniswapv3: enableFeeAmount: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv3: enableFeeAmount: %w", mapFactoryRevertError(err))
	}

	return signed, nil
}
