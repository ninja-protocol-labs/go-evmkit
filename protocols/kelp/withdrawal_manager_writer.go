package kelp

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawalManagerWriter = (*WithdrawalManagerWriter)(nil)

// IWithdrawalManagerWriter is the LRTWithdrawalManager write surface: queue, claim and instant withdrawals.
type IWithdrawalManagerWriter interface {
	InitiateWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
	CompleteWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *CompleteWithdrawalRequest) (core.Transaction, error)
	InstantWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
}

// WithdrawalManagerWriter implements IWithdrawalManagerWriter over a Client.
type WithdrawalManagerWriter struct {
	c rpc.Client
}

// NewWithdrawalManagerWriter returns a WithdrawalManagerWriter sending transactions via c.
func NewWithdrawalManagerWriter(c rpc.Client) *WithdrawalManagerWriter {
	return &WithdrawalManagerWriter{
		c: c,
	}
}

// InitiateWithdrawal pulls req.RSETHAmount rsETH and queues its Asset value at today's oracle prices, so approve the manager first.
func (w *WithdrawalManagerWriter) InitiateWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: initiateWithdrawal: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kelp: initiateWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInitiateWithdrawal(req.Asset, req.RSETHAmount, req.ReferralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: initiateWithdrawal: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kelp: initiateWithdrawal: %w", MapRevertError(err))
	}

	return signed, nil
}

// CompleteWithdrawal pays the sender's oldest withdrawal of req.Asset once the operator has unlocked it.
func (w *WithdrawalManagerWriter) CompleteWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *CompleteWithdrawalRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: completeWithdrawal: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kelp: completeWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCompleteWithdrawal(req.Asset, req.ReferralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: completeWithdrawal: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kelp: completeWithdrawal: %w", MapRevertError(err))
	}

	return signed, nil
}

// InstantWithdrawal burns req.RSETHAmount rsETH for Asset from the unstaking vault at the instant fee, where enabled.
func (w *WithdrawalManagerWriter) InstantWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: instantWithdrawal: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kelp: instantWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInstantWithdrawal(req.Asset, req.RSETHAmount, req.ReferralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: instantWithdrawal: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kelp: instantWithdrawal: %w", MapRevertError(err))
	}

	return signed, nil
}
