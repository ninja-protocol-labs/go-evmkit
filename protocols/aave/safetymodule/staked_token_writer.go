package safetymodule

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakedTokenWriter = (*StakedTokenWriter)(nil)

// IStakedTokenWriter is the Safety Module write surface of IStakedTokenV3.
type IStakedTokenWriter interface {
	Stake(ctx context.Context, opts *bind.TransactOptions, req *StakeRequest) (core.Transaction, error)
	StakeWithPermit(ctx context.Context, opts *bind.TransactOptions, req *StakeWithPermitRequest) (core.Transaction, error)
	Cooldown(ctx context.Context, opts *bind.TransactOptions, req *CooldownRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error)
	ClaimRewards(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsRequest) (core.Transaction, error)
	ClaimRewardsAndRedeem(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsAndRedeemRequest) (core.Transaction, error)
}

// StakedTokenWriter implements IStakedTokenWriter over a Client.
type StakedTokenWriter struct {
	c rpc.Client
}

// NewStakedTokenWriter returns a StakedTokenWriter calling contracts via c.
func NewStakedTokenWriter(c rpc.Client) *StakedTokenWriter {
	return &StakedTokenWriter{
		c: c,
	}
}

// Stake pulls req.Amount of the staked token from opts.Signer, after an ERC-20 approve of Contract, and mints the shares to req.To.
func (w *StakedTokenWriter) Stake(ctx context.Context, opts *bind.TransactOptions, req *StakeRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: stake: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: stake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeStake(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stake: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("safetymodule: stake: %w", MapRevertError(err))
	}

	return signed, nil
}

// StakeWithPermit stakes req.Amount for opts.Signer with a permit instead of an approve; a failed permit is ignored, so it then reverts on the allowance.
func (w *StakedTokenWriter) StakeWithPermit(ctx context.Context, opts *bind.TransactOptions, req *StakeWithPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: stakeWithPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: stakeWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeStakeWithPermit(req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakeWithPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("safetymodule: stakeWithPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Cooldown snapshots opts.Signer's whole balance and starts the cooldown, restarting any earlier one.
func (w *StakedTokenWriter) Cooldown(ctx context.Context, opts *bind.TransactOptions, req *CooldownRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: cooldown: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: cooldown: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, EncodeCooldown())
	if err != nil {
		return signed, fmt.Errorf("safetymodule: cooldown: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redeem burns up to req.Amount of opts.Signer's cooled-down shares and pays the staked token to req.To, only inside the unstake window.
func (w *StakedTokenWriter) Redeem(ctx context.Context, opts *bind.TransactOptions, req *RedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: redeem: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: redeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedeem(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("safetymodule: redeem: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimRewards pays up to req.Amount of opts.Signer's rewards from the rewards vault to req.To.
func (w *StakedTokenWriter) ClaimRewards(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: claimRewards: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: claimRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewards(req.To, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: claimRewards: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("safetymodule: claimRewards: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimRewardsAndRedeem claims then redeems in one transaction, with both steps' rules.
func (w *StakedTokenWriter) ClaimRewardsAndRedeem(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsAndRedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: claimRewardsAndRedeem: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("safetymodule: claimRewardsAndRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewardsAndRedeem(req.To, req.ClaimAmount, req.RedeemAmount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: claimRewardsAndRedeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("safetymodule: claimRewardsAndRedeem: %w", MapRevertError(err))
	}

	return signed, nil
}
