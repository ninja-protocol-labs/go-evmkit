package umbrella

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeTokenWriter = (*StakeTokenWriter)(nil)

// IStakeTokenWriter is the UmbrellaStakeToken write surface beyond ERC-4626 and ERC-2612.
type IStakeTokenWriter interface {
	Cooldown(ctx context.Context, opts *bind.TransactOptions, req *CooldownRequest) (core.Transaction, error)
	CooldownOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *CooldownOnBehalfOfRequest) (core.Transaction, error)
	CooldownWithPermit(ctx context.Context, opts *bind.TransactOptions, req *CooldownWithPermitRequest) (core.Transaction, error)
	SetCooldownOperator(ctx context.Context, opts *bind.TransactOptions, req *SetCooldownOperatorRequest) (core.Transaction, error)
	DepositWithPermit(ctx context.Context, opts *bind.TransactOptions, req *DepositWithPermitRequest) (core.Transaction, error)
}

// StakeTokenWriter implements IStakeTokenWriter over a Client.
type StakeTokenWriter struct {
	c rpc.Client
}

// NewStakeTokenWriter returns a StakeTokenWriter calling contracts via c.
func NewStakeTokenWriter(c rpc.Client) *StakeTokenWriter {
	return &StakeTokenWriter{
		c: c,
	}
}

// Cooldown starts a cooldown over opts.Signer's whole share balance, replacing any earlier one.
func (w *StakeTokenWriter) Cooldown(ctx context.Context, opts *bind.TransactOptions, req *CooldownRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: cooldown: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: cooldown: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata := EncodeCooldown()

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: cooldown: %w", MapRevertError(err))
	}

	return signed, nil
}

// CooldownOnBehalfOf starts req.Owner's cooldown from an operator req.Owner approved, reverting with ErrNotApprovedForCooldown otherwise.
func (w *StakeTokenWriter) CooldownOnBehalfOf(ctx context.Context, opts *bind.TransactOptions, req *CooldownOnBehalfOfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: cooldownOnBehalfOf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: cooldownOnBehalfOf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownOnBehalfOf(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("umbrella: cooldownOnBehalfOf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: cooldownOnBehalfOf: %w", MapRevertError(err))
	}

	return signed, nil
}

// CooldownWithPermit starts req.User's cooldown with req.User's CooldownWithPermit signature naming opts.Signer as caller.
func (w *StakeTokenWriter) CooldownWithPermit(ctx context.Context, opts *bind.TransactOptions, req *CooldownWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: cooldownWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: cooldownWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownWithPermit(req.User, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: cooldownWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: cooldownWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// SetCooldownOperator lets req.Operator start opts.Signer's cooldowns, or revokes that when req.Flag is false.
func (w *StakeTokenWriter) SetCooldownOperator(ctx context.Context, opts *bind.TransactOptions, req *SetCooldownOperatorRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: setCooldownOperator: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: setCooldownOperator: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetCooldownOperator(req.Operator, req.Flag)
	if err != nil {
		return nil, fmt.Errorf("umbrella: setCooldownOperator: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: setCooldownOperator: %w", MapRevertError(err))
	}

	return signed, nil
}

// DepositWithPermit deposits req.Assets for req.Receiver with a permit instead of an approve; a failed permit is ignored, so it then reverts on the allowance.
func (w *StakeTokenWriter) DepositWithPermit(ctx context.Context, opts *bind.TransactOptions, req *DepositWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: depositWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: depositWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositWithPermit(req.Assets, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: depositWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: depositWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}
