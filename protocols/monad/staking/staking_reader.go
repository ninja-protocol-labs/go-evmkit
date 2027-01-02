package staking

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakingReader = (*StakingReader)(nil)

// IStakingReader is the Monad staking read surface: epochs, validators, delegator positions, withdrawals and paged sets, plus delegator simulations.
type IStakingReader interface {
	Epoch(ctx context.Context, opts *bind.CallOptions, req *StakingRequest) (*Epoch, error)
	ProposerValidatorID(ctx context.Context, opts *bind.CallOptions, req *StakingRequest) (uint64, error)
	Validator(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*Validator, error)
	Delegator(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*Delegator, error)
	Withdrawal(ctx context.Context, opts *bind.CallOptions, req *WithdrawalIDRequest) (*Withdrawal, error)
	ConsensusValidatorSet(ctx context.Context, opts *bind.CallOptions, req *ValidatorSetRequest) (*ValidatorSetPage, error)
	SnapshotValidatorSet(ctx context.Context, opts *bind.CallOptions, req *ValidatorSetRequest) (*ValidatorSetPage, error)
	ExecutionValidatorSet(ctx context.Context, opts *bind.CallOptions, req *ValidatorSetRequest) (*ValidatorSetPage, error)
	Delegations(ctx context.Context, opts *bind.CallOptions, req *DelegationsRequest) (*DelegationsPage, error)
	Delegators(ctx context.Context, opts *bind.CallOptions, req *DelegatorsRequest) (*DelegatorsPage, error)
	CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error
	CallUndelegate(ctx context.Context, opts *bind.CallOptions, req *UndelegateRequest) error
	CallCompound(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) error
	CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) error
	CallClaimRewards(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) error
}

// StakingReader implements IStakingReader over a Client.
type StakingReader struct {
	c rpc.Client
}

// NewStakingReader returns a StakingReader calling the precompile via c.
func NewStakingReader(c rpc.Client) *StakingReader {
	return &StakingReader{
		c: c,
	}
}

// Epoch returns the current staking epoch and whether the next validator set is already snapshotted.
func (r *StakingReader) Epoch(ctx context.Context, opts *bind.CallOptions, req *StakingRequest) (*Epoch, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: epoch: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEpoch())
	if err != nil {
		return nil, fmt.Errorf("staking: epoch: %w", MapRevertError(err))
	}

	out, err := DecodeEpoch(data)
	if err != nil {
		return nil, fmt.Errorf("staking: epoch: %w", err)
	}

	return out, nil
}

// ProposerValidatorID returns the ID of the validator that proposed the block the call runs in.
func (r *StakingReader) ProposerValidatorID(ctx context.Context, opts *bind.CallOptions, req *StakingRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("staking: proposerValidatorID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProposerValidatorID())
	if err != nil {
		return 0, fmt.Errorf("staking: proposerValidatorID: %w", MapRevertError(err))
	}

	out, err := DecodeProposerValidatorID(data)
	if err != nil {
		return 0, fmt.Errorf("staking: proposerValidatorID: %w", err)
	}

	return out, nil
}

// Validator returns the validator's auth address, status flags, stake, commission and reward state in the execution, consensus and snapshot views.
func (r *StakingReader) Validator(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*Validator, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: validator: %w", err)
	}

	calldata, err := EncodeValidator(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: validator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: validator: %w", MapRevertError(err))
	}

	out, err := DecodeValidator(data)
	if err != nil {
		return nil, fmt.Errorf("staking: validator: %w", err)
	}

	return out, nil
}

// Delegator returns the delegator's active and pending stake with the validator and its unclaimed rewards.
func (r *StakingReader) Delegator(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*Delegator, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: delegator: %w", err)
	}

	calldata, err := EncodeDelegator(req.ValidatorID, req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("staking: delegator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: delegator: %w", MapRevertError(err))
	}

	out, err := DecodeDelegator(data)
	if err != nil {
		return nil, fmt.Errorf("staking: delegator: %w", err)
	}

	return out, nil
}

// Withdrawal returns the delegator's pending withdrawal in the slot and the epoch after which it pays out.
func (r *StakingReader) Withdrawal(ctx context.Context, opts *bind.CallOptions, req *WithdrawalIDRequest) (*Withdrawal, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: withdrawal: %w", err)
	}

	calldata, err := EncodeWithdrawal(req.ValidatorID, req.Delegator, req.WithdrawID)
	if err != nil {
		return nil, fmt.Errorf("staking: withdrawal: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: withdrawal: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawal(data)
	if err != nil {
		return nil, fmt.Errorf("staking: withdrawal: %w", err)
	}

	return out, nil
}

// ConsensusValidatorSet returns a page of the validator set that runs consensus this epoch.
func (r *StakingReader) ConsensusValidatorSet(ctx context.Context, opts *bind.CallOptions, req *ValidatorSetRequest) (*ValidatorSetPage, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: consensusValidatorSet: %w", err)
	}

	calldata, err := EncodeConsensusValidatorSet(req.StartIndex)
	if err != nil {
		return nil, fmt.Errorf("staking: consensusValidatorSet: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: consensusValidatorSet: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorSetPage(data)
	if err != nil {
		return nil, fmt.Errorf("staking: consensusValidatorSet: %w", err)
	}

	return out, nil
}

// SnapshotValidatorSet returns a page of the validator set snapshotted for the next epoch.
func (r *StakingReader) SnapshotValidatorSet(ctx context.Context, opts *bind.CallOptions, req *ValidatorSetRequest) (*ValidatorSetPage, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: snapshotValidatorSet: %w", err)
	}

	calldata, err := EncodeSnapshotValidatorSet(req.StartIndex)
	if err != nil {
		return nil, fmt.Errorf("staking: snapshotValidatorSet: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: snapshotValidatorSet: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorSetPage(data)
	if err != nil {
		return nil, fmt.Errorf("staking: snapshotValidatorSet: %w", err)
	}

	return out, nil
}

// ExecutionValidatorSet returns a page of the validators with enough stake to join the next snapshot.
func (r *StakingReader) ExecutionValidatorSet(ctx context.Context, opts *bind.CallOptions, req *ValidatorSetRequest) (*ValidatorSetPage, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: executionValidatorSet: %w", err)
	}

	calldata, err := EncodeExecutionValidatorSet(req.StartIndex)
	if err != nil {
		return nil, fmt.Errorf("staking: executionValidatorSet: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: executionValidatorSet: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorSetPage(data)
	if err != nil {
		return nil, fmt.Errorf("staking: executionValidatorSet: %w", err)
	}

	return out, nil
}

// Delegations returns a page of the validators the delegator stakes with.
func (r *StakingReader) Delegations(ctx context.Context, opts *bind.CallOptions, req *DelegationsRequest) (*DelegationsPage, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: delegations: %w", err)
	}

	calldata, err := EncodeDelegations(req.Delegator, req.StartValidatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: delegations: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: delegations: %w", MapRevertError(err))
	}

	out, err := DecodeDelegations(data)
	if err != nil {
		return nil, fmt.Errorf("staking: delegations: %w", err)
	}

	return out, nil
}

// Delegators returns a page of the validator's delegators.
func (r *StakingReader) Delegators(ctx context.Context, opts *bind.CallOptions, req *DelegatorsRequest) (*DelegatorsPage, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("staking: delegators: %w", err)
	}

	calldata, err := EncodeDelegators(req.ValidatorID, req.StartDelegator)
	if err != nil {
		return nil, fmt.Errorf("staking: delegators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("staking: delegators: %w", MapRevertError(err))
	}

	out, err := DecodeDelegators(data)
	if err != nil {
		return nil, fmt.Errorf("staking: delegators: %w", err)
	}

	return out, nil
}

// CallDelegate simulates Delegate from opts.From with msg.value set to req.Amount, so opts.Value must be nil.
func (r *StakingReader) CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("staking: callDelegate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("staking: callDelegate: %w: opts.From is unset, and the staking precompile acts for msg.sender", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return fmt.Errorf("staking: callDelegate: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDelegate(req.ValidatorID)
	if err != nil {
		return fmt.Errorf("staking: callDelegate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, calldata); err != nil {
		return fmt.Errorf("staking: callDelegate: %w", MapRevertError(err))
	}

	return nil
}

// CallUndelegate simulates Undelegate from opts.From and returns nil when it would succeed.
func (r *StakingReader) CallUndelegate(ctx context.Context, opts *bind.CallOptions, req *UndelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("staking: callUndelegate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("staking: callUndelegate: %w: opts.From is unset, and the staking precompile acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("staking: callUndelegate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUndelegate(req.ValidatorID, req.Amount, req.WithdrawID)
	if err != nil {
		return fmt.Errorf("staking: callUndelegate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("staking: callUndelegate: %w", MapRevertError(err))
	}

	return nil
}

// CallCompound simulates Compound from opts.From and returns nil when it would succeed.
func (r *StakingReader) CallCompound(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("staking: callCompound: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("staking: callCompound: %w: opts.From is unset, and the staking precompile acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("staking: callCompound: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCompound(req.ValidatorID)
	if err != nil {
		return fmt.Errorf("staking: callCompound: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("staking: callCompound: %w", MapRevertError(err))
	}

	return nil
}

// CallWithdraw simulates Withdraw from opts.From and returns nil when it would succeed.
func (r *StakingReader) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("staking: callWithdraw: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("staking: callWithdraw: %w: opts.From is unset, and the staking precompile acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("staking: callWithdraw: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdraw(req.ValidatorID, req.WithdrawID)
	if err != nil {
		return fmt.Errorf("staking: callWithdraw: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("staking: callWithdraw: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimRewards simulates ClaimRewards from opts.From and returns nil when it would succeed.
func (r *StakingReader) CallClaimRewards(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("staking: callClaimRewards: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("staking: callClaimRewards: %w: opts.From is unset, and the staking precompile acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("staking: callClaimRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewards(req.ValidatorID)
	if err != nil {
		return fmt.Errorf("staking: callClaimRewards: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("staking: callClaimRewards: %w", MapRevertError(err))
	}

	return nil
}
