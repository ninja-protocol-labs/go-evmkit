package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IProtocolFeesWriter = (*ProtocolFeesWriter)(nil)

// IProtocolFeesWriter is the write surface of IProtocolFees.
type IProtocolFeesWriter interface {
	SetProtocolFee(ctx context.Context, opts *bind.TransactOptions, req *SetProtocolFeeRequest) (core.Transaction, error)
	SetProtocolFeeController(ctx context.Context, opts *bind.TransactOptions, req *SetProtocolFeeControllerRequest) (core.Transaction, error)
	CollectProtocolFees(ctx context.Context, opts *bind.TransactOptions, req *CollectProtocolFeesRequest) (core.Transaction, error)
}

// ProtocolFeesWriter implements IProtocolFeesWriter over a Client.
type ProtocolFeesWriter struct {
	c rpc.Client
}

// NewProtocolFeesWriter returns a ProtocolFeesWriter calling contracts via c.
func NewProtocolFeesWriter(c rpc.Client) *ProtocolFeesWriter {
	return &ProtocolFeesWriter{
		c: c,
	}
}

// SetProtocolFee sends setProtocolFee(key, newProtocolFee) on req.Contract, signed by opts.Signer, which must be the protocol fee controller or it reverts with ErrInvalidCaller.
func (w *ProtocolFeesWriter) SetProtocolFee(ctx context.Context, opts *bind.TransactOptions, req *SetProtocolFeeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: setProtocolFee: %w", err)
	}

	calldata, err := EncodeSetProtocolFee(req.Key, req.NewProtocolFee)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: setProtocolFee: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: setProtocolFee: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// SetProtocolFeeController sends setProtocolFeeController(controller) on req.Contract, signed by opts.Signer, which must be the owner or it reverts.
func (w *ProtocolFeesWriter) SetProtocolFeeController(ctx context.Context, opts *bind.TransactOptions, req *SetProtocolFeeControllerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: setProtocolFeeController: %w", err)
	}

	calldata, err := EncodeSetProtocolFeeController(req.Controller)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: setProtocolFeeController: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: setProtocolFeeController: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}

// CollectProtocolFees sends collectProtocolFees(recipient, currency, amount) on req.Contract, signed by opts.Signer, which must be the protocol fee controller or it reverts with ErrInvalidCaller.
func (w *ProtocolFeesWriter) CollectProtocolFees(ctx context.Context, opts *bind.TransactOptions, req *CollectProtocolFeesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: collectProtocolFees: %w", err)
	}

	calldata, err := EncodeCollectProtocolFees(req.Recipient, req.Currency, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: collectProtocolFees: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: collectProtocolFees: %w", mapPoolManagerRevertError(err))
	}

	return signed, nil
}
