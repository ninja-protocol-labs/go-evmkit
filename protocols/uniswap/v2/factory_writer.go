package v2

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
	CreatePair(ctx context.Context, opts *bind.TransactOptions, req *CreatePairRequest) (core.Transaction, error)
	SetFeeTo(ctx context.Context, opts *bind.TransactOptions, req *SetFeeToRequest) (core.Transaction, error)
	SetFeeToSetter(ctx context.Context, opts *bind.TransactOptions, req *SetFeeToSetterRequest) (core.Transaction, error)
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

// CreatePair sends createPair(tokenA, tokenB) on req.Contract, signed by opts.Signer, and the new pair comes back via ExtractPairCreated.
func (w *FactoryWriter) CreatePair(ctx context.Context, opts *bind.TransactOptions, req *CreatePairRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: createPair: %w", err)
	}

	calldata, err := EncodeCreatePair(req.TokenA, req.TokenB)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: createPair: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: createPair: %w", mapFactoryRevertError(err))
	}

	return signed, nil
}

// SetFeeTo sends setFeeTo(feeTo) on req.Contract, signed by opts.Signer, which must be the feeToSetter or it reverts with ErrForbidden.
func (w *FactoryWriter) SetFeeTo(ctx context.Context, opts *bind.TransactOptions, req *SetFeeToRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: setFeeTo: %w", err)
	}

	calldata, err := EncodeSetFeeTo(req.FeeTo)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: setFeeTo: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: setFeeTo: %w", mapFactoryRevertError(err))
	}

	return signed, nil
}

// SetFeeToSetter sends setFeeToSetter(feeToSetter) on req.Contract, signed by opts.Signer, which must be the feeToSetter or it reverts with ErrForbidden.
func (w *FactoryWriter) SetFeeToSetter(ctx context.Context, opts *bind.TransactOptions, req *SetFeeToSetterRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv2: setFeeToSetter: %w", err)
	}

	calldata, err := EncodeSetFeeToSetter(req.FeeToSetter)
	if err != nil {
		return nil, fmt.Errorf("uniswapv2: setFeeToSetter: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv2: setFeeToSetter: %w", mapFactoryRevertError(err))
	}

	return signed, nil
}
