package rocketpool

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositPoolWriter = (*DepositPoolWriter)(nil)

// IDepositPoolWriter is the write surface of IDepositPool.
type IDepositPoolWriter interface {
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error)
}

// DepositPoolWriter implements IDepositPoolWriter over a Client.
type DepositPoolWriter struct {
	c rpc.Client
}

// NewDepositPoolWriter returns a DepositPoolWriter calling contracts via c.
func NewDepositPoolWriter(c rpc.Client) *DepositPoolWriter {
	return &DepositPoolWriter{
		c: c,
	}
}

// Deposit stakes req.Amount sent as msg.value and mints rETH for it less the deposit fee to opts.Signer, so opts.Value must be nil.
func (w *DepositPoolWriter) Deposit(ctx context.Context, opts *bind.TransactOptions, req *DepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("rocketpool: deposit: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("rocketpool: deposit: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("rocketpool: deposit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, EncodeDeposit())
	if err != nil {
		return signed, fmt.Errorf("rocketpool: deposit: %w", MapRevertError(err))
	}

	return signed, nil
}
