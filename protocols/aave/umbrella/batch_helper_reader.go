package umbrella

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBatchHelperReader = (*BatchHelperReader)(nil)

// IBatchHelperReader is the read surface of UmbrellaBatchHelper, with Call* simulations of every write.
type IBatchHelperReader interface {
	RewardsController(ctx context.Context, opts *bind.CallOptions, req *BatchHelperRequest) (*types.Address, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *BatchHelperRequest) (bool, error)
	CallInitializePath(ctx context.Context, opts *bind.CallOptions, req *InitializePathRequest) error
	CallCooldownPermit(ctx context.Context, opts *bind.CallOptions, req *CooldownPermitRequest) error
	CallClaimRewardsPermit(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsPermitRequest) error
	CallPermit(ctx context.Context, opts *bind.CallOptions, req *BatchPermitRequest) error
	CallDeposit(ctx context.Context, opts *bind.CallOptions, req *BatchDepositRequest) error
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *BatchRedeemRequest) error
	CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error)
}

// BatchHelperReader implements IBatchHelperReader over a Client.
type BatchHelperReader struct {
	c rpc.Client
}

// NewBatchHelperReader returns a BatchHelperReader calling contracts via c.
func NewBatchHelperReader(c rpc.Client) *BatchHelperReader {
	return &BatchHelperReader{
		c: c,
	}
}

// RewardsController returns the rewards controller the helper claims from.
func (r *BatchHelperReader) RewardsController(ctx context.Context, opts *bind.CallOptions, req *BatchHelperRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: rewardsController: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRewardsController())
	if err != nil {
		return nil, fmt.Errorf("umbrella: rewardsController: %w", MapRevertError(err))
	}

	out, err := DecodeRewardsController(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: rewardsController: %w", err)
	}

	return out, nil
}

// Paused reports whether the helper's user calls are paused.
func (r *BatchHelperReader) Paused(ctx context.Context, opts *bind.CallOptions, req *BatchHelperRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("umbrella: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("umbrella: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("umbrella: paused: %w", err)
	}

	return out, nil
}

// CallInitializePath simulates InitializePath, which returns nothing, so a nil error means it would succeed.
func (r *BatchHelperReader) CallInitializePath(ctx context.Context, opts *bind.CallOptions, req *InitializePathRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callInitializePath: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callInitializePath: %w: opts.From is unset, and the helper is called as the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callInitializePath: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInitializePath(req.StakeTokens)
	if err != nil {
		return fmt.Errorf("umbrella: callInitializePath: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callInitializePath: %w", MapRevertError(err))
	}

	return nil
}

// CallCooldownPermit simulates CooldownPermit, which returns nothing, so a nil error means it would succeed.
func (r *BatchHelperReader) CallCooldownPermit(ctx context.Context, opts *bind.CallOptions, req *CooldownPermitRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callCooldownPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callCooldownPermit: %w: opts.From is unset, and the cooldown runs for the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callCooldownPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownPermit(req.StakeToken, req.Deadline, req.Signature)
	if err != nil {
		return fmt.Errorf("umbrella: callCooldownPermit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callCooldownPermit: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimRewardsPermit simulates ClaimRewardsPermit, which returns nothing, so a nil error means it would succeed.
func (r *BatchHelperReader) CallClaimRewardsPermit(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsPermitRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callClaimRewardsPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callClaimRewardsPermit: %w: opts.From is unset, and the claim runs for the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callClaimRewardsPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewardsPermit(req.StakeToken, req.Rewards, req.Deadline, req.Signature, req.Restake)
	if err != nil {
		return fmt.Errorf("umbrella: callClaimRewardsPermit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callClaimRewardsPermit: %w", MapRevertError(err))
	}

	return nil
}

// CallPermit simulates Permit, which swallows a failed permit, so a nil error says nothing about the signature.
func (r *BatchHelperReader) CallPermit(ctx context.Context, opts *bind.CallOptions, req *BatchPermitRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callPermit: %w: opts.From is unset, and the permit owner is the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchPermit(req.Token, req.Value, req.Deadline, req.Signature)
	if err != nil {
		return fmt.Errorf("umbrella: callPermit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callPermit: %w", MapRevertError(err))
	}

	return nil
}

// CallDeposit simulates Deposit, which returns nothing, so a nil error means it would succeed.
func (r *BatchHelperReader) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *BatchDepositRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callDeposit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callDeposit: %w: opts.From is unset, and the helper would pull the edge token from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callDeposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchDeposit(req.StakeToken, req.EdgeToken, req.Value)
	if err != nil {
		return fmt.Errorf("umbrella: callDeposit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callDeposit: %w", MapRevertError(err))
	}

	return nil
}

// CallRedeem simulates Redeem, which returns nothing, so a nil error means it would succeed.
func (r *BatchHelperReader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *BatchRedeemRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callRedeem: %w: opts.From is unset, and the helper would redeem the zero address's shares", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchRedeem(req.StakeToken, req.EdgeToken, req.Value)
	if err != nil {
		return fmt.Errorf("umbrella: callRedeem: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callRedeem: %w", MapRevertError(err))
	}

	return nil
}

// CallMulticall simulates Multicall and returns each call's return data.
func (r *BatchHelperReader) CallMulticall(ctx context.Context, opts *bind.CallOptions, req *MulticallRequest) ([][]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callMulticall: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callMulticall: %w: opts.From is unset, and every call runs as the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callMulticall: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callMulticall: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callMulticall: %w", MapRevertError(err))
	}

	out, err := DecodeMulticall(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callMulticall: %w", err)
	}

	return out, nil
}
