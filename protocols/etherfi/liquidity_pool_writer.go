package etherfi

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ILiquidityPoolWriter = (*LiquidityPoolWriter)(nil)

// ILiquidityPoolWriter is the write surface of ILiquidityPool.
type ILiquidityPoolWriter interface {
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error)
	RequestWithdraw(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawRequest) (core.Transaction, error)
	RequestWithdrawWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawWithPermitRequest) (core.Transaction, error)
}

// LiquidityPoolWriter implements ILiquidityPoolWriter over a Client.
type LiquidityPoolWriter struct {
	c rpc.Client
}

// NewLiquidityPoolWriter returns a LiquidityPoolWriter calling contracts via c.
func NewLiquidityPoolWriter(c rpc.Client) *LiquidityPoolWriter {
	return &LiquidityPoolWriter{
		c: c,
	}
}

// Deposit stakes req.Amount sent as msg.value and mints its eETH to opts.Signer, so opts.Value must be nil.
func (w *LiquidityPoolWriter) Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: deposit: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("etherfi: deposit: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("etherfi: deposit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := encodeDepositRequest(req)
	if err != nil {
		return nil, fmt.Errorf("etherfi: deposit: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: deposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestWithdraw moves req.Amount eETH from opts.Signer, which must have approved the pool, into escrow and mints the request NFT to req.Recipient.
func (w *LiquidityPoolWriter) RequestWithdraw(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: requestWithdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: requestWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdraw(req.Recipient, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: requestWithdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: requestWithdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestWithdrawWithPermit submits req.Permit for the pool, ignoring its failure, then requests the withdrawal like RequestWithdraw.
func (w *LiquidityPoolWriter) RequestWithdrawWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: requestWithdrawWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: requestWithdrawWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawWithPermit(req.Recipient, req.Amount, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("etherfi: requestWithdrawWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("etherfi: requestWithdrawWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}
