package weth

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWETHWriter = (*WETHWriter)(nil)

// IWETHWriter is the write surface of IWETH.
type IWETHWriter interface {
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
}

// WETHWriter implements IWETHWriter over a Client.
type WETHWriter struct {
	c rpc.Client
}

// NewWETHWriter returns a WETHWriter calling contracts via c.
func NewWETHWriter(c rpc.Client) *WETHWriter {
	return &WETHWriter{
		c: c,
	}
}

// Deposit sends deposit() on req.Contract with msg.value set to req.Amount, signed by opts.Signer, and opts.Value must be nil.
func (w *WETHWriter) Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("weth: deposit: %w", err)
	}

	if opts != nil && opts.Value != nil {
		return nil, fmt.Errorf("weth: deposit: %w: value must be nil", bind.ErrInvalidOptions)
	}

	var txOpts *bind.TransactOptions
	if opts != nil {
		o := *opts
		o.Value = req.Amount
		txOpts = &o
	}

	signed, err := bind.Transact(ctx, w.c, txOpts, req.Contract, EncodeDeposit())
	if err != nil {
		return signed, fmt.Errorf("weth: deposit: %w", err)
	}

	return signed, nil
}

// Withdraw sends withdraw(amount) on req.Contract, signed by opts.Signer, unwrapping req.Amount back to native.
func (w *WETHWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("weth: withdraw: %w", err)
	}

	calldata, err := EncodeWithdraw(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("weth: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("weth: withdraw: %w", err)
	}

	return signed, nil
}
