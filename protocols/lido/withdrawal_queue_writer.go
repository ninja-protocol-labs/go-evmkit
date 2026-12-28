package lido

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawalQueueWriter = (*WithdrawalQueueWriter)(nil)

// IWithdrawalQueueWriter is the write surface of IWithdrawalQueue.
type IWithdrawalQueueWriter interface {
	RequestWithdrawals(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsRequest) (core.Transaction, error)
	RequestWithdrawalsWstETH(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsRequest) (core.Transaction, error)
	RequestWithdrawalsWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsWithPermitRequest) (core.Transaction, error)
	RequestWithdrawalsWstETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsWithPermitRequest) (core.Transaction, error)
	ClaimWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawalRequest) (core.Transaction, error)
	ClaimWithdrawals(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawalsRequest) (core.Transaction, error)
	ClaimWithdrawalsTo(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawalsToRequest) (core.Transaction, error)
}

// WithdrawalQueueWriter implements IWithdrawalQueueWriter over a Client.
type WithdrawalQueueWriter struct {
	c rpc.Client
}

// NewWithdrawalQueueWriter returns a WithdrawalQueueWriter calling contracts via c.
func NewWithdrawalQueueWriter(c rpc.Client) *WithdrawalQueueWriter {
	return &WithdrawalQueueWriter{
		c: c,
	}
}

// RequestWithdrawals pulls each amount of stETH from opts.Signer, which needs a stETH allowance to req.Contract, and mints one unstETH NFT per request to req.Owner.
func (w *WithdrawalQueueWriter) RequestWithdrawals(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawals(req.Amounts, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawals: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: requestWithdrawals: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestWithdrawalsWstETH pulls each amount of wstETH from opts.Signer, which needs a wstETH allowance to req.Contract, unwraps it and queues the stETH.
func (w *WithdrawalQueueWriter) RequestWithdrawalsWstETH(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawalsWstETH(req.Amounts, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: requestWithdrawalsWstETH: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestWithdrawalsWithPermit submits req.Permit on stETH for opts.Signer and then requests like RequestWithdrawals in one transaction.
func (w *WithdrawalQueueWriter) RequestWithdrawalsWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawalsWithPermit(req.Amounts, req.Owner, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: requestWithdrawalsWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// RequestWithdrawalsWstETHWithPermit submits req.Permit on wstETH for opts.Signer and then requests like RequestWithdrawalsWstETH in one transaction.
func (w *WithdrawalQueueWriter) RequestWithdrawalsWstETHWithPermit(ctx context.Context, opts *bind.TransactOptions, req *RequestWithdrawalsWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestWithdrawalsWstETHWithPermit(req.Amounts, req.Owner, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: requestWithdrawalsWstETHWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimWithdrawal claims one finalized request of opts.Signer, burning its NFT and sending the ETH to it; the on-chain hint search can run out of gas on a long checkpoint list.
func (w *WithdrawalQueueWriter) ClaimWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawalRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: claimWithdrawal: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: claimWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithdrawal(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("lido: claimWithdrawal: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: claimWithdrawal: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimWithdrawals claims finalized requests of opts.Signer with their hints, burning the NFTs and sending the ETH to it.
func (w *WithdrawalQueueWriter) ClaimWithdrawals(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawalsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: claimWithdrawals: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: claimWithdrawals: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithdrawals(req.RequestIDs, req.Hints)
	if err != nil {
		return nil, fmt.Errorf("lido: claimWithdrawals: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: claimWithdrawals: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimWithdrawalsTo claims finalized requests of opts.Signer like ClaimWithdrawals but sends the ETH to req.Recipient.
func (w *WithdrawalQueueWriter) ClaimWithdrawalsTo(ctx context.Context, opts *bind.TransactOptions, req *ClaimWithdrawalsToRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: claimWithdrawalsTo: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: claimWithdrawalsTo: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimWithdrawalsTo(req.RequestIDs, req.Hints, req.Recipient)
	if err != nil {
		return nil, fmt.Errorf("lido: claimWithdrawalsTo: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("lido: claimWithdrawalsTo: %w", MapRevertError(err))
	}

	return signed, nil
}
