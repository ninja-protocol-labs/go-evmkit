package kinetiq

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakingManagerWriter = (*StakingManagerWriter)(nil)

// IStakingManagerWriter is the StakingManager staker write surface: stake, queue and confirm withdrawals, and instant unstake.
type IStakingManagerWriter interface {
	Stake(ctx context.Context, opts *bind.TransactOptions, req *StakeRequest) (core.Transaction, error)
	StakeToValidator(ctx context.Context, opts *bind.TransactOptions, req *StakeToValidatorRequest) (core.Transaction, error)
	QueueWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *QueueWithdrawalRequest) (core.Transaction, error)
	ConfirmWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *ConfirmWithdrawalRequest) (core.Transaction, error)
	BatchConfirmWithdrawals(ctx context.Context, opts *bind.TransactOptions, req *BatchConfirmWithdrawalsRequest) (core.Transaction, error)
	InstantUnstake(ctx context.Context, opts *bind.TransactOptions, req *InstantUnstakeRequest) (core.Transaction, error)
}

// StakingManagerWriter implements IStakingManagerWriter over a Client.
type StakingManagerWriter struct {
	c rpc.Client
}

// NewStakingManagerWriter returns a StakingManagerWriter sending transactions via c.
func NewStakingManagerWriter(c rpc.Client) *StakingManagerWriter {
	return &StakingManagerWriter{
		c: c,
	}
}

// Stake stakes req.Amount HYPE with the current delegation and mints kHYPE at the accountant's rate.
func (w *StakingManagerWriter) Stake(ctx context.Context, opts *bind.TransactOptions, req *StakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: stake: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("kinetiq: stake: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("kinetiq: stake: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, EncodeStake())
	if err != nil {
		return signed, fmt.Errorf("kinetiq: stake: %w", MapRevertError(err))
	}

	return signed, nil
}

// StakeToValidator stakes req.Amount HYPE with req.Validator and mints kHYPE at the accountant's rate.
func (w *StakingManagerWriter) StakeToValidator(ctx context.Context, opts *bind.TransactOptions, req *StakeToValidatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: stakeToValidator: %w", err)
	}

	if opts == nil {
		return nil, fmt.Errorf("kinetiq: stakeToValidator: %w: options are nil", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("kinetiq: stakeToValidator: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeStakeToValidator(req.Validator)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: stakeToValidator: %w", err)
	}

	o := *opts
	o.Value = req.Amount
	signed, err := bind.Transact(ctx, w.c, &o, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kinetiq: stakeToValidator: %w", MapRevertError(err))
	}

	return signed, nil
}

// QueueWithdrawal pulls req.Amount kHYPE and queues its HYPE value, less the unstake fee, under the sender's next withdrawal ID.
func (w *StakingManagerWriter) QueueWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *QueueWithdrawalRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: queueWithdrawal: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kinetiq: queueWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeQueueWithdrawal(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: queueWithdrawal: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kinetiq: queueWithdrawal: %w", MapRevertError(err))
	}

	return signed, nil
}

// ConfirmWithdrawal burns the queued kHYPE and pays the HYPE once the withdrawal delay has passed.
func (w *StakingManagerWriter) ConfirmWithdrawal(ctx context.Context, opts *bind.TransactOptions, req *ConfirmWithdrawalRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: confirmWithdrawal: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kinetiq: confirmWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeConfirmWithdrawal(req.WithdrawalID)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: confirmWithdrawal: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kinetiq: confirmWithdrawal: %w", MapRevertError(err))
	}

	return signed, nil
}

// BatchConfirmWithdrawals confirms every claimable withdrawal in req.WithdrawalIDs and skips the rest.
func (w *StakingManagerWriter) BatchConfirmWithdrawals(ctx context.Context, opts *bind.TransactOptions, req *BatchConfirmWithdrawalsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: batchConfirmWithdrawals: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kinetiq: batchConfirmWithdrawals: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchConfirmWithdrawals(req.WithdrawalIDs)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: batchConfirmWithdrawals: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kinetiq: batchConfirmWithdrawals: %w", MapRevertError(err))
	}

	return signed, nil
}

// InstantUnstake swaps req.Amount kHYPE for HYPE from the instant unstake buffer at its fee.
func (w *StakingManagerWriter) InstantUnstake(ctx context.Context, opts *bind.TransactOptions, req *InstantUnstakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstake: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("kinetiq: instantUnstake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInstantUnstake(req.Amount, req.MinHYPEOut)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("kinetiq: instantUnstake: %w", MapRevertError(err))
	}

	return signed, nil
}
