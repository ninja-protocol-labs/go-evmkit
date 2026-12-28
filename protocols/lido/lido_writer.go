package lido

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ILidoWriter = (*LidoWriter)(nil)

// ILidoWriter is the write surface of ILido.
type ILidoWriter interface {
	Submit(ctx context.Context, opts *bind.TransactOptions, req *SubmitRequest) (core.Transaction, error)
	TransferShares(ctx context.Context, opts *bind.TransactOptions, req *TransferSharesRequest) (core.Transaction, error)
	TransferSharesFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferSharesFromRequest) (core.Transaction, error)
}

// LidoWriter implements ILidoWriter over a Client.
type LidoWriter struct {
	c rpc.Client
}

// NewLidoWriter returns a LidoWriter calling contracts via c.
func NewLidoWriter(c rpc.Client) *LidoWriter {
	return &LidoWriter{
		c: c,
	}
}

// Submit stakes req.Amount sent as msg.value and mints stETH shares to opts.Signer, so opts.Value must be nil.
func (w *LidoWriter) Submit(ctx context.Context, opts *bind.TransactOptions, req *SubmitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: submit: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("lido: submit: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("lido: submit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeSubmit(req.Referral)
	if err != nil {
		return nil, fmt.Errorf("lido: submit: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: submit: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferShares moves req.SharesAmount shares from opts.Signer to req.Recipient, emitting TransferShares and a stETH Transfer.
func (w *LidoWriter) TransferShares(ctx context.Context, opts *bind.TransactOptions, req *TransferSharesRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: transferShares: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: transferShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferShares(req.Recipient, req.SharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: transferShares: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: transferShares: %w", MapRevertError(err))
	}

	return signed, nil
}

// TransferSharesFrom moves req.SharesAmount shares from req.Sender to req.Recipient, spending opts.Signer's stETH allowance worth those shares.
func (w *LidoWriter) TransferSharesFrom(ctx context.Context, opts *bind.TransactOptions, req *TransferSharesFromRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferSharesFrom(req.Sender, req.Recipient, req.SharesAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: transferSharesFrom: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: transferSharesFrom: %w", MapRevertError(err))
	}

	return signed, nil
}
