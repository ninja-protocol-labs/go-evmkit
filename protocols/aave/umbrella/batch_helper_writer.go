package umbrella

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IBatchHelperWriter = (*BatchHelperWriter)(nil)

// IBatchHelperWriter is the user write surface of UmbrellaBatchHelper.
type IBatchHelperWriter interface {
	InitializePath(ctx context.Context, opts *bind.TransactOptions, req *InitializePathRequest) (core.Transaction, error)
	CooldownPermit(ctx context.Context, opts *bind.TransactOptions, req *CooldownPermitRequest) (core.Transaction, error)
	ClaimRewardsPermit(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsPermitRequest) (core.Transaction, error)
	Permit(ctx context.Context, opts *bind.TransactOptions, req *BatchPermitRequest) (core.Transaction, error)
	Deposit(ctx context.Context, opts *bind.TransactOptions, req *BatchDepositRequest) (core.Transaction, error)
	Redeem(ctx context.Context, opts *bind.TransactOptions, req *BatchRedeemRequest) (core.Transaction, error)
	Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, error)
}

// BatchHelperWriter implements IBatchHelperWriter over a Client.
type BatchHelperWriter struct {
	c rpc.Client
}

// NewBatchHelperWriter returns a BatchHelperWriter calling contracts via c.
func NewBatchHelperWriter(c rpc.Client) *BatchHelperWriter {
	return &BatchHelperWriter{
		c: c,
	}
}

// InitializePath caches the routes of req.StakeTokens, which every other helper call also does on first use.
func (w *BatchHelperWriter) InitializePath(ctx context.Context, opts *bind.TransactOptions, req *InitializePathRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: initializePath: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: initializePath: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInitializePath(req.StakeTokens)
	if err != nil {
		return nil, fmt.Errorf("umbrella: initializePath: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: initializePath: %w", MapRevertError(err))
	}

	return signed, nil
}

// CooldownPermit starts opts.Signer's cooldown on req.StakeToken through the helper, the signature naming the helper as caller.
func (w *BatchHelperWriter) CooldownPermit(ctx context.Context, opts *bind.TransactOptions, req *CooldownPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: cooldownPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: cooldownPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCooldownPermit(req.StakeToken, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: cooldownPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: cooldownPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimRewardsPermit claims req.Rewards for opts.Signer and, with req.Restake, stakes those the helper can route back into req.StakeToken.
func (w *BatchHelperWriter) ClaimRewardsPermit(ctx context.Context, opts *bind.TransactOptions, req *ClaimRewardsPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimRewardsPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimRewardsPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewardsPermit(req.StakeToken, req.Rewards, req.Deadline, req.Signature, req.Restake)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimRewardsPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimRewardsPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Permit submits opts.Signer's ERC-2612 permit to the helper on req.Token, ignoring a failed one, so it belongs in a Multicall before Deposit or Redeem.
func (w *BatchHelperWriter) Permit(ctx context.Context, opts *bind.TransactOptions, req *BatchPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: permit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: permit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchPermit(req.Token, req.Value, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: permit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: permit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Deposit pulls req.Value of req.EdgeToken from opts.Signer, wraps it as needed and stakes it into req.StakeToken for opts.Signer.
func (w *BatchHelperWriter) Deposit(ctx context.Context, opts *bind.TransactOptions, req *BatchDepositRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: deposit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: deposit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchDeposit(req.StakeToken, req.EdgeToken, req.Value)
	if err != nil {
		return nil, fmt.Errorf("umbrella: deposit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: deposit: %w", MapRevertError(err))
	}

	return signed, nil
}

// Redeem redeems req.Value shares of opts.Signer, who must allow the helper those shares, and pays them out as req.EdgeToken.
func (w *BatchHelperWriter) Redeem(ctx context.Context, opts *bind.TransactOptions, req *BatchRedeemRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: redeem: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: redeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchRedeem(req.StakeToken, req.EdgeToken, req.Value)
	if err != nil {
		return nil, fmt.Errorf("umbrella: redeem: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: redeem: %w", MapRevertError(err))
	}

	return signed, nil
}

// Multicall runs req.Calls on the helper in one transaction as opts.Signer, reverting all of them if one reverts.
func (w *BatchHelperWriter) Multicall(ctx context.Context, opts *bind.TransactOptions, req *MulticallRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: multicall: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: multicall: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeMulticall(req.Calls)
	if err != nil {
		return nil, fmt.Errorf("umbrella: multicall: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: multicall: %w", MapRevertError(err))
	}

	return signed, nil
}
