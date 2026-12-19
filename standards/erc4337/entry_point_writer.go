package erc4337

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IEntryPointWriter = (*EntryPointWriter)(nil)

// IEntryPointWriter is the write surface of IEntryPoint.
type IEntryPointWriter interface {
	HandleOps(ctx context.Context, opts *bind.TransactOptions, req *HandleOpsRequest) (core.Transaction, error)
	HandleAggregatedOps(ctx context.Context, opts *bind.TransactOptions, req *HandleAggregatedOpsRequest) (core.Transaction, error)
	DepositTo(ctx context.Context, opts *bind.TransactOptions, req *DepositToRequest) (core.Transaction, error)
	AddStake(ctx context.Context, opts *bind.TransactOptions, req *AddStakeRequest) (core.Transaction, error)
	UnlockStake(ctx context.Context, opts *bind.TransactOptions, req *EntryPointRequest) (core.Transaction, error)
	WithdrawStake(ctx context.Context, opts *bind.TransactOptions, req *WithdrawStakeRequest) (core.Transaction, error)
	WithdrawTo(ctx context.Context, opts *bind.TransactOptions, req *WithdrawToRequest) (core.Transaction, error)
	IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *IncrementNonceRequest) (core.Transaction, error)
}

// EntryPointWriter implements IEntryPointWriter over a Client.
type EntryPointWriter struct {
	c rpc.Client
}

// NewEntryPointWriter returns an EntryPointWriter calling contracts via c.
func NewEntryPointWriter(c rpc.Client) *EntryPointWriter {
	return &EntryPointWriter{
		c: c,
	}
}

// HandleOps sends a bundle as opts.Signer, and an EIP-7702 op's first delegation needs opts' builder to carry the sender's authorization (tx.NewSetCodeBuilder).
func (w *EntryPointWriter) HandleOps(ctx context.Context, opts *bind.TransactOptions, req *HandleOpsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: handleOps: %w", err)
	}

	calldata, err := EncodeHandleOps(req.Ops, req.Beneficiary)
	if err != nil {
		return nil, fmt.Errorf("erc4337: handleOps: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: handleOps: %w", MapRevertError(err))
	}

	return signed, nil
}

// HandleAggregatedOps sends a bundle whose ops are grouped by signature aggregator.
func (w *EntryPointWriter) HandleAggregatedOps(ctx context.Context, opts *bind.TransactOptions, req *HandleAggregatedOpsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: handleAggregatedOps: %w", err)
	}

	calldata, err := EncodeHandleAggregatedOps(req.OpsPerAggregator, req.Beneficiary)
	if err != nil {
		return nil, fmt.Errorf("erc4337: handleAggregatedOps: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: handleAggregatedOps: %w", MapRevertError(err))
	}

	return signed, nil
}

// DepositTo adds opts' value to req.Account's deposit.
func (w *EntryPointWriter) DepositTo(ctx context.Context, opts *bind.TransactOptions, req *DepositToRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: depositTo: %w", err)
	}

	calldata, err := EncodeDepositTo(req.Account)
	if err != nil {
		return nil, fmt.Errorf("erc4337: depositTo: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: depositTo: %w", MapRevertError(err))
	}

	return signed, nil
}

// AddStake adds opts' value to opts.Signer's stake and sets its unstake delay.
func (w *EntryPointWriter) AddStake(ctx context.Context, opts *bind.TransactOptions, req *AddStakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: addStake: %w", err)
	}

	calldata, err := EncodeAddStake(req.UnstakeDelaySec)
	if err != nil {
		return nil, fmt.Errorf("erc4337: addStake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: addStake: %w", MapRevertError(err))
	}

	return signed, nil
}

// UnlockStake starts opts.Signer's unstake delay, after which WithdrawStake works.
func (w *EntryPointWriter) UnlockStake(ctx context.Context, opts *bind.TransactOptions, req *EntryPointRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: unlockStake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeUnlockStake())
	if err != nil {
		return signed, fmt.Errorf("erc4337: unlockStake: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawStake sends opts.Signer's whole unlocked stake to req.WithdrawAddress.
func (w *EntryPointWriter) WithdrawStake(ctx context.Context, opts *bind.TransactOptions, req *WithdrawStakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: withdrawStake: %w", err)
	}

	calldata, err := EncodeWithdrawStake(req.WithdrawAddress)
	if err != nil {
		return nil, fmt.Errorf("erc4337: withdrawStake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: withdrawStake: %w", MapRevertError(err))
	}

	return signed, nil
}

// WithdrawTo sends req.WithdrawAmount of opts.Signer's deposit to req.WithdrawAddress.
func (w *EntryPointWriter) WithdrawTo(ctx context.Context, opts *bind.TransactOptions, req *WithdrawToRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: withdrawTo: %w", err)
	}

	calldata, err := EncodeWithdrawTo(req.WithdrawAddress, req.WithdrawAmount)
	if err != nil {
		return nil, fmt.Errorf("erc4337: withdrawTo: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: withdrawTo: %w", MapRevertError(err))
	}

	return signed, nil
}

// IncrementNonce moves opts.Signer's own sequence for req.Key, e.g. to invalidate a signed op.
func (w *EntryPointWriter) IncrementNonce(ctx context.Context, opts *bind.TransactOptions, req *IncrementNonceRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: incrementNonce: %w", err)
	}

	calldata, err := EncodeIncrementNonce(req.Key)
	if err != nil {
		return nil, fmt.Errorf("erc4337: incrementNonce: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("erc4337: incrementNonce: %w", MapRevertError(err))
	}

	return signed, nil
}
