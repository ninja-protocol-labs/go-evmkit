package ethregistrar

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IETHRegistrarWriter = (*ETHRegistrarWriter)(nil)

// IETHRegistrarWriter is the write surface of IETHRegistrar.
type IETHRegistrarWriter interface {
	Commit(ctx context.Context, opts *bind.TransactOptions, req *CommitmentRequest) (core.Transaction, error)
	Register(ctx context.Context, opts *bind.TransactOptions, req *RegisterRequest) (core.Transaction, error)
	Renew(ctx context.Context, opts *bind.TransactOptions, req *RenewRequest) (core.Transaction, error)
	RenewBatch(ctx context.Context, opts *bind.TransactOptions, req *RenewBatchRequest) (core.Transaction, error)
}

// ETHRegistrarWriter implements IETHRegistrarWriter over a Client.
type ETHRegistrarWriter struct {
	c rpc.Client
}

// NewETHRegistrarWriter returns an ETHRegistrarWriter calling contracts via c.
func NewETHRegistrarWriter(c rpc.Client) *ETHRegistrarWriter {
	return &ETHRegistrarWriter{
		c: c,
	}
}

// Commit records req.Commitment, which register may consume after MIN_COMMITMENT_AGE and before MAX_COMMITMENT_AGE.
func (w *ETHRegistrarWriter) Commit(ctx context.Context, opts *bind.TransactOptions, req *CommitmentRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: commit: %w", err)
	}

	calldata, err := EncodeCommit(req.Commitment)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: commit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethregistrar: commit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Register consumes the commitment of req.Registration and registers the name, pulling base + premium of req.PaymentToken from the sender.
func (w *ETHRegistrarWriter) Register(ctx context.Context, opts *bind.TransactOptions, req *RegisterRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: register: %w", err)
	}

	calldata, err := EncodeRegister(req.Registration, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: register: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethregistrar: register: %w", MapRevertError(err))
	}

	return signed, nil
}

// Renew extends req.RenewData.Label by its duration, pulling the renew price of req.PaymentToken from the sender.
func (w *ETHRegistrarWriter) Renew(ctx context.Context, opts *bind.TransactOptions, req *RenewRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: renew: %w", err)
	}

	calldata, err := EncodeRenew(req.RenewData, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: renew: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethregistrar: renew: %w", MapRevertError(err))
	}

	return signed, nil
}

// RenewBatch renews every entry of req.RenewData, pulling their summed price of req.PaymentToken in one transfer.
func (w *ETHRegistrarWriter) RenewBatch(ctx context.Context, opts *bind.TransactOptions, req *RenewBatchRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: renewBatch: %w", err)
	}

	calldata, err := EncodeRenewBatch(req.RenewData, req.PaymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: renewBatch: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("ethregistrar: renewBatch: %w", MapRevertError(err))
	}

	return signed, nil
}
