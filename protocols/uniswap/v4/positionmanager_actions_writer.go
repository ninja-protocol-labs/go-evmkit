package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPositionManagerActionsWriter = (*PositionManagerActionsWriter)(nil)

// IPositionManagerActionsWriter is the write surface of IPositionManagerActions.
type IPositionManagerActionsWriter interface {
	ModifyLiquidities(ctx context.Context, opts *bind.TransactOptions, req *ModifyLiquiditiesRequest) (core.Transaction, error)
	ModifyLiquiditiesWithoutUnlock(ctx context.Context, opts *bind.TransactOptions, req *ModifyLiquiditiesWithoutUnlockRequest) (core.Transaction, error)
}

// PositionManagerActionsWriter implements IPositionManagerActionsWriter over a Client.
type PositionManagerActionsWriter struct {
	c rpc.Client
}

// NewPositionManagerActionsWriter returns a PositionManagerActionsWriter calling contracts via c.
func NewPositionManagerActionsWriter(c rpc.Client) *PositionManagerActionsWriter {
	return &PositionManagerActionsWriter{
		c: c,
	}
}

// ModifyLiquidities sends modifyLiquidities(abi.encode(actions, params), deadline) on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *PositionManagerActionsWriter) ModifyLiquidities(ctx context.Context, opts *bind.TransactOptions, req *ModifyLiquiditiesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquidities: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquidities: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeModifyLiquidities(req.Actions, req.Params, req.Deadline)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquidities: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: modifyLiquidities: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}

// ModifyLiquiditiesWithoutUnlock sends modifyLiquiditiesWithoutUnlock(actions, params) on req.Contract, signed by opts.Signer with req.NativeAmount (nil sends none) as msg.value, and opts.Value must be nil.
func (w *PositionManagerActionsWriter) ModifyLiquiditiesWithoutUnlock(ctx context.Context, opts *bind.TransactOptions, req *ModifyLiquiditiesWithoutUnlockRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquiditiesWithoutUnlock: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquiditiesWithoutUnlock: %w: value must be nil", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeModifyLiquiditiesWithoutUnlock(req.Actions, req.Params)
	if err != nil {
		return nil, fmt.Errorf("uniswapv4: modifyLiquiditiesWithoutUnlock: %w", err)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.NativeAmount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("uniswapv4: modifyLiquiditiesWithoutUnlock: %w", mapPositionManagerRevertError(err))
	}

	return signed, nil
}
