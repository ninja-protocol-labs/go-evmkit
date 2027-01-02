package kelp

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositPoolWriter = (*DepositPoolWriter)(nil)

// IDepositPoolWriter is the LRTDepositPool write surface: ETH and LST deposits.
type IDepositPoolWriter interface {
	DepositETH(ctx context.Context, opts *bind.TransactOptions, req *DepositETHRequest) (core.Transaction, error)
	DepositAsset(ctx context.Context, opts *bind.TransactOptions, req *DepositAssetRequest) (core.Transaction, error)
}

// DepositPoolWriter implements IDepositPoolWriter over a Client.
type DepositPoolWriter struct {
	c rpc.Client
}

// NewDepositPoolWriter returns a DepositPoolWriter sending transactions via c.
func NewDepositPoolWriter(c rpc.Client) *DepositPoolWriter {
	return &DepositPoolWriter{
		c: c,
	}
}

// DepositETH deposits req.Amount ETH and mints rsETH at the oracle price.
func (w *DepositPoolWriter) DepositETH(ctx context.Context, opts *bind.TransactOptions, req *DepositETHRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: depositETH: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("kelp: depositETH: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("kelp: depositETH: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDepositETH(req.MinRSETHAmountExpected, req.ReferralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: depositETH: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kelp: depositETH: %w", MapRevertError(err))
	}

	return signed, nil
}

// DepositAsset pulls req.Amount of an LST and mints rsETH at the oracle prices, so approve the pool first.
func (w *DepositPoolWriter) DepositAsset(ctx context.Context, opts *bind.TransactOptions, req *DepositAssetRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: depositAsset: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kelp: depositAsset: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositAsset(req.Asset, req.Amount, req.MinRSETHAmountExpected, req.ReferralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: depositAsset: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kelp: depositAsset: %w", MapRevertError(err))
	}

	return signed, nil
}
