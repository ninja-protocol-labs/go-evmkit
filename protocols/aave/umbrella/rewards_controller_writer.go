package umbrella

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRewardsControllerWriter = (*RewardsControllerWriter)(nil)

// IRewardsControllerWriter is the user write surface of Umbrella's rewards controller.
type IRewardsControllerWriter interface {
	SetClaimer(ctx context.Context, opts *bind.TransactOptions, req *SetClaimerRequest) (core.Transaction, error)
	ClaimAllRewards(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsRequest) (core.Transaction, error)
	ClaimAllRewardsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsOnBehalfRequest) (core.Transaction, error)
	ClaimAllRewardsPermit(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsPermitRequest) (core.Transaction, error)
	ClaimSelectedRewards(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsRequest) (core.Transaction, error)
	ClaimSelectedRewardsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsOnBehalfRequest) (core.Transaction, error)
	ClaimSelectedRewardsPermit(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsPermitRequest) (core.Transaction, error)
	ClaimAllRewardsForAssets(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsForAssetsRequest) (core.Transaction, error)
	ClaimAllRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsForAssetsOnBehalfRequest) (core.Transaction, error)
	ClaimSelectedRewardsForAssets(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsForAssetsRequest) (core.Transaction, error)
	ClaimSelectedRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsForAssetsOnBehalfRequest) (core.Transaction, error)
}

// RewardsControllerWriter implements IRewardsControllerWriter over a Client.
type RewardsControllerWriter struct {
	c rpc.Client
}

// NewRewardsControllerWriter returns a RewardsControllerWriter calling contracts via c.
func NewRewardsControllerWriter(c rpc.Client) *RewardsControllerWriter {
	return &RewardsControllerWriter{
		c: c,
	}
}

// SetClaimer lets req.Claimer claim opts.Signer's rewards to any receiver, or revokes that when req.Flag is false.
func (w *RewardsControllerWriter) SetClaimer(ctx context.Context, opts *bind.TransactOptions, req *SetClaimerRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: setClaimer: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: setClaimer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetClaimer(req.Claimer, req.Flag)
	if err != nil {
		return nil, fmt.Errorf("umbrella: setClaimer: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: setClaimer: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimAllRewards pays every reward of req.Asset that opts.Signer accrued to req.Receiver.
func (w *RewardsControllerWriter) ClaimAllRewards(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewards: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimAllRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewards(req.Asset, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewards: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimAllRewards: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimAllRewardsOnBehalf pays every reward of req.Asset that req.User accrued to req.Receiver, from a claimer req.User authorized.
func (w *RewardsControllerWriter) ClaimAllRewardsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsOnBehalfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsOnBehalf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimAllRewardsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsOnBehalf(req.Asset, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsOnBehalf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimAllRewardsOnBehalf: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimAllRewardsPermit pays every reward of req.Asset that req.User accrued to req.Receiver, with req.User's signature naming opts.Signer as caller.
func (w *RewardsControllerWriter) ClaimAllRewardsPermit(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimAllRewardsPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsPermit(req.Asset, req.User, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimAllRewardsPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimSelectedRewards pays req.Rewards of req.Asset that opts.Signer accrued to req.Receiver.
func (w *RewardsControllerWriter) ClaimSelectedRewards(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewards: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimSelectedRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewards(req.Asset, req.Rewards, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewards: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimSelectedRewards: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimSelectedRewardsOnBehalf pays req.Rewards of req.Asset that req.User accrued to req.Receiver, from a claimer req.User authorized.
func (w *RewardsControllerWriter) ClaimSelectedRewardsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsOnBehalfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsOnBehalf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsOnBehalf(req.Asset, req.Rewards, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsOnBehalf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimSelectedRewardsOnBehalf: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimSelectedRewardsPermit pays req.Rewards of req.Asset that req.User accrued to req.Receiver, with req.User's signature naming opts.Signer as caller.
func (w *RewardsControllerWriter) ClaimSelectedRewardsPermit(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsPermitRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsPermit: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsPermit(req.Asset, req.Rewards, req.User, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsPermit: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimSelectedRewardsPermit: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimAllRewardsForAssets pays every reward of each of req.Assets that opts.Signer accrued to req.Receiver.
func (w *RewardsControllerWriter) ClaimAllRewardsForAssets(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsForAssetsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsForAssets: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimAllRewardsForAssets: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsForAssets(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsForAssets: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimAllRewardsForAssets: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimAllRewardsForAssetsOnBehalf pays every reward of each of req.Assets that req.User accrued to req.Receiver, from a claimer req.User authorized.
func (w *RewardsControllerWriter) ClaimAllRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimAllRewardsForAssetsOnBehalfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsForAssetsOnBehalf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimAllRewardsForAssetsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsForAssetsOnBehalf(req.Assets, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimAllRewardsForAssetsOnBehalf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimAllRewardsForAssetsOnBehalf: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimSelectedRewardsForAssets pays req.Rewards[i] of req.Assets[i] that opts.Signer accrued to req.Receiver.
func (w *RewardsControllerWriter) ClaimSelectedRewardsForAssets(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsForAssetsRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsForAssets: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsForAssets: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsForAssets(req.Assets, req.Rewards, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsForAssets: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimSelectedRewardsForAssets: %w", MapRevertError(err))
	}

	return signed, nil
}

// ClaimSelectedRewardsForAssetsOnBehalf pays req.Rewards[i] of req.Assets[i] that req.User accrued to req.Receiver, from a claimer req.User authorized.
func (w *RewardsControllerWriter) ClaimSelectedRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.TransactOptions, req *ClaimSelectedRewardsForAssetsOnBehalfRequest) (core.Transaction, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsForAssetsOnBehalf: %w", err)
	}

	if opts != nil && !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsForAssetsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsForAssetsOnBehalf(req.Assets, req.Rewards, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: claimSelectedRewardsForAssetsOnBehalf: %w", err)
	}

	signed, err := bind.Transact(ctx, w.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, fmt.Errorf("umbrella: claimSelectedRewardsForAssetsOnBehalf: %w", MapRevertError(err))
	}

	return signed, nil
}
