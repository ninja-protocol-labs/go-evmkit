package staking

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakingWriter = (*StakingWriter)(nil)

// IStakingWriter is the Monad staking delegator write surface: delegate, undelegate, withdraw, compound and claim.
type IStakingWriter interface {
	Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, error)
	Undelegate(ctx context.Context, opts *bind.TransactOptions, req *UndelegateRequest) (core.Transaction, error)
	Compound(ctx context.Context, opts *bind.TransactOptions, req *ValidatorRequest) (core.Transaction, error)
	Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error)
	ClaimRewards(ctx context.Context, opts *bind.TransactOptions, req *ValidatorRequest) (core.Transaction, error)
}

// StakingWriter implements IStakingWriter over a Client.
type StakingWriter struct {
	c rpc.Client
}

// NewStakingWriter returns a StakingWriter sending transactions via c.
func NewStakingWriter(c rpc.Client) *StakingWriter {
	return &StakingWriter{
		c: c,
	}
}

// Delegate stakes req.Amount MON with the validator, active from the next epoch or the one after during the delay period.
func (w *StakingWriter) Delegate(ctx context.Context, opts *bind.TransactOptions, req *DelegateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: delegate: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("staking: delegate: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("staking: delegate: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDelegate(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: delegate: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("staking: delegate: %w", MapRevertError(err))
	}

	return signed, nil
}

// Undelegate moves req.Amount of the sender's stake into withdrawal slot req.WithdrawID, withdrawable once its epoch has passed.
func (w *StakingWriter) Undelegate(ctx context.Context, opts *bind.TransactOptions, req *UndelegateRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: undelegate: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("staking: undelegate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUndelegate(req.ValidatorID, req.Amount, req.WithdrawID)
	if err != nil {
		return nil, fmt.Errorf("staking: undelegate: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("staking: undelegate: %w", MapRevertError(err))
	}

	return signed, nil
}

// Compound restakes the sender's unclaimed rewards with the validator.
func (w *StakingWriter) Compound(ctx context.Context, opts *bind.TransactOptions, req *ValidatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: compound: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("staking: compound: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCompound(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: compound: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("staking: compound: %w", MapRevertError(err))
	}

	return signed, nil
}

// Withdraw pays out the sender's withdrawal in slot req.WithdrawID and frees the slot.
func (w *StakingWriter) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *WithdrawRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: withdraw: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("staking: withdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.ValidatorID, req.WithdrawID)
	if err != nil {
		return nil, fmt.Errorf("staking: withdraw: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("staking: withdraw: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimRewards pays the sender's unclaimed rewards from the validator.
func (w *StakingWriter) ClaimRewards(ctx context.Context, opts *bind.TransactOptions, req *ValidatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: claimRewards: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("staking: claimRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewards(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: claimRewards: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("staking: claimRewards: %w", MapRevertError(err))
	}

	return signed, nil
}
