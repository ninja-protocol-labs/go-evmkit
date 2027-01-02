package kelp

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWithdrawalManagerReader = (*WithdrawalManagerReader)(nil)

// IWithdrawalManagerReader is the LRTWithdrawalManager read surface: minimums, the queue cursors, quotes, user withdrawals, and withdrawal simulations.
type IWithdrawalManagerReader interface {
	WithdrawalDelayBlocks(ctx context.Context, opts *bind.CallOptions, req *WithdrawalManagerRequest) (*big.Int, error)
	MinRSETHAmountToWithdraw(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	NextUnusedNonce(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	NextLockedNonce(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	UnlockedWithdrawalsCount(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	AssetsCommitted(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	AvailableAssetAmount(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	ExpectedAssetAmount(ctx context.Context, opts *bind.CallOptions, req *AssetAmountRequest) (*big.Int, error)
	IsInstantWithdrawalEnabled(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (bool, error)
	InstantWithdrawalFee(ctx context.Context, opts *bind.CallOptions, req *WithdrawalManagerRequest) (*big.Int, error)
	HasUnlockedWithdrawals(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (bool, error)
	UserAssociatedNonces(ctx context.Context, opts *bind.CallOptions, req *UserAssetRequest) (*NonceRange, error)
	UserWithdrawal(ctx context.Context, opts *bind.CallOptions, req *UserWithdrawalIndexRequest) (*UserWithdrawal, error)
	Withdrawal(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*Withdrawal, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *WithdrawalManagerRequest) (bool, error)
	CallInitiateWithdrawal(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) error
	CallCompleteWithdrawal(ctx context.Context, opts *bind.CallOptions, req *CompleteWithdrawalRequest) error
	CallInstantWithdrawal(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) error
}

// WithdrawalManagerReader implements IWithdrawalManagerReader over a Client.
type WithdrawalManagerReader struct {
	c rpc.Client
}

// NewWithdrawalManagerReader returns a WithdrawalManagerReader calling contracts via c.
func NewWithdrawalManagerReader(c rpc.Client) *WithdrawalManagerReader {
	return &WithdrawalManagerReader{
		c: c,
	}
}

// WithdrawalDelayBlocks returns the blocks a withdrawal waits after it is unlocked, on top of the operator unlocking the queue.
func (r *WithdrawalManagerReader) WithdrawalDelayBlocks(ctx context.Context, opts *bind.CallOptions, req *WithdrawalManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: withdrawalDelayBlocks: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawalDelayBlocks())
	if err != nil {
		return nil, fmt.Errorf("kelp: withdrawalDelayBlocks: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawalDelayBlocks(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: withdrawalDelayBlocks: %w", err)
	}

	return out, nil
}

// MinRSETHAmountToWithdraw returns the smallest rsETH amount a withdrawal to Asset takes.
func (r *WithdrawalManagerReader) MinRSETHAmountToWithdraw(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: minRSETHAmountToWithdraw: %w", err)
	}

	calldata, err := EncodeMinRSETHAmountToWithdraw(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: minRSETHAmountToWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: minRSETHAmountToWithdraw: %w", MapRevertError(err))
	}

	out, err := DecodeMinRSETHAmountToWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: minRSETHAmountToWithdraw: %w", err)
	}

	return out, nil
}

// NextUnusedNonce returns the nonce the next withdrawal of Asset gets.
func (r *WithdrawalManagerReader) NextUnusedNonce(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: nextUnusedNonce: %w", err)
	}

	calldata, err := EncodeNextUnusedNonce(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: nextUnusedNonce: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: nextUnusedNonce: %w", MapRevertError(err))
	}

	out, err := DecodeNextUnusedNonce(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: nextUnusedNonce: %w", err)
	}

	return out, nil
}

// NextLockedNonce returns the first nonce of Asset the operator has not unlocked, so lower nonces are claimable.
func (r *WithdrawalManagerReader) NextLockedNonce(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: nextLockedNonce: %w", err)
	}

	calldata, err := EncodeNextLockedNonce(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: nextLockedNonce: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: nextLockedNonce: %w", MapRevertError(err))
	}

	out, err := DecodeNextLockedNonce(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: nextLockedNonce: %w", err)
	}

	return out, nil
}

// UnlockedWithdrawalsCount returns the unlocked withdrawals of Asset not yet claimed.
func (r *WithdrawalManagerReader) UnlockedWithdrawalsCount(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: unlockedWithdrawalsCount: %w", err)
	}

	calldata, err := EncodeUnlockedWithdrawalsCount(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: unlockedWithdrawalsCount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: unlockedWithdrawalsCount: %w", MapRevertError(err))
	}

	out, err := DecodeUnlockedWithdrawalsCount(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: unlockedWithdrawalsCount: %w", err)
	}

	return out, nil
}

// AssetsCommitted returns the Asset promised to open withdrawals.
func (r *WithdrawalManagerReader) AssetsCommitted(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: assetsCommitted: %w", err)
	}

	calldata, err := EncodeAssetsCommitted(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetsCommitted: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetsCommitted: %w", MapRevertError(err))
	}

	out, err := DecodeAssetsCommitted(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetsCommitted: %w", err)
	}

	return out, nil
}

// AvailableAssetAmount returns the Asset a new withdrawal can still claim, deposits less commitments.
func (r *WithdrawalManagerReader) AvailableAssetAmount(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: availableAssetAmount: %w", err)
	}

	calldata, err := EncodeAvailableAssetAmount(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: availableAssetAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: availableAssetAmount: %w", MapRevertError(err))
	}

	out, err := DecodeAvailableAssetAmount(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: availableAssetAmount: %w", err)
	}

	return out, nil
}

// ExpectedAssetAmount returns the Asset that Amount rsETH is worth at the oracle prices.
func (r *WithdrawalManagerReader) ExpectedAssetAmount(ctx context.Context, opts *bind.CallOptions, req *AssetAmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: expectedAssetAmount: %w", err)
	}

	calldata, err := EncodeExpectedAssetAmount(req.Asset, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("kelp: expectedAssetAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: expectedAssetAmount: %w", MapRevertError(err))
	}

	out, err := DecodeExpectedAssetAmount(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: expectedAssetAmount: %w", err)
	}

	return out, nil
}

// IsInstantWithdrawalEnabled returns whether instant withdrawal to Asset is on.
func (r *WithdrawalManagerReader) IsInstantWithdrawalEnabled(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: isInstantWithdrawalEnabled: %w", err)
	}

	calldata, err := EncodeIsInstantWithdrawalEnabled(req.Asset)
	if err != nil {
		return false, fmt.Errorf("kelp: isInstantWithdrawalEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("kelp: isInstantWithdrawalEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeIsInstantWithdrawalEnabled(data)
	if err != nil {
		return false, fmt.Errorf("kelp: isInstantWithdrawalEnabled: %w", err)
	}

	return out, nil
}

// InstantWithdrawalFee returns the instant withdrawal fee in basis points of the asset paid.
func (r *WithdrawalManagerReader) InstantWithdrawalFee(ctx context.Context, opts *bind.CallOptions, req *WithdrawalManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: instantWithdrawalFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeInstantWithdrawalFee())
	if err != nil {
		return nil, fmt.Errorf("kelp: instantWithdrawalFee: %w", MapRevertError(err))
	}

	out, err := DecodeInstantWithdrawalFee(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: instantWithdrawalFee: %w", err)
	}

	return out, nil
}

// HasUnlockedWithdrawals returns whether any unlocked withdrawal of Asset awaits its claim.
func (r *WithdrawalManagerReader) HasUnlockedWithdrawals(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: hasUnlockedWithdrawals: %w", err)
	}

	calldata, err := EncodeHasUnlockedWithdrawals(req.Asset)
	if err != nil {
		return false, fmt.Errorf("kelp: hasUnlockedWithdrawals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("kelp: hasUnlockedWithdrawals: %w", MapRevertError(err))
	}

	out, err := DecodeHasUnlockedWithdrawals(data)
	if err != nil {
		return false, fmt.Errorf("kelp: hasUnlockedWithdrawals: %w", err)
	}

	return out, nil
}

// UserAssociatedNonces returns the bounds of the User's withdrawal queue for Asset.
func (r *WithdrawalManagerReader) UserAssociatedNonces(ctx context.Context, opts *bind.CallOptions, req *UserAssetRequest) (*NonceRange, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: userAssociatedNonces: %w", err)
	}

	calldata, err := EncodeUserAssociatedNonces(req.Asset, req.User)
	if err != nil {
		return nil, fmt.Errorf("kelp: userAssociatedNonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: userAssociatedNonces: %w", MapRevertError(err))
	}

	out, err := DecodeUserAssociatedNonces(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: userAssociatedNonces: %w", err)
	}

	return out, nil
}

// UserWithdrawal returns the User's Index-th open withdrawal of Asset.
func (r *WithdrawalManagerReader) UserWithdrawal(ctx context.Context, opts *bind.CallOptions, req *UserWithdrawalIndexRequest) (*UserWithdrawal, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: userWithdrawal: %w", err)
	}

	calldata, err := EncodeUserWithdrawal(req.Asset, req.User, req.Index)
	if err != nil {
		return nil, fmt.Errorf("kelp: userWithdrawal: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: userWithdrawal: %w", MapRevertError(err))
	}

	out, err := DecodeUserWithdrawal(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: userWithdrawal: %w", err)
	}

	return out, nil
}

// Withdrawal returns the withdrawal stored under RequestID.
func (r *WithdrawalManagerReader) Withdrawal(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*Withdrawal, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: withdrawal: %w", err)
	}

	calldata, err := EncodeWithdrawal(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("kelp: withdrawal: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: withdrawal: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawal(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: withdrawal: %w", err)
	}

	return out, nil
}

// Paused returns whether the contract is paused.
func (r *WithdrawalManagerReader) Paused(ctx context.Context, opts *bind.CallOptions, req *WithdrawalManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("kelp: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("kelp: paused: %w", err)
	}

	return out, nil
}

// CallInitiateWithdrawal simulates InitiateWithdrawal from opts.From and returns nil when it would succeed.
func (r *WithdrawalManagerReader) CallInitiateWithdrawal(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kelp: callInitiateWithdrawal: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kelp: callInitiateWithdrawal: %w: opts.From is unset, and LRTWithdrawalManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kelp: callInitiateWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInitiateWithdrawal(req.Asset, req.RSETHAmount, req.ReferralID)
	if err != nil {
		return fmt.Errorf("kelp: callInitiateWithdrawal: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kelp: callInitiateWithdrawal: %w", MapRevertError(err))
	}

	return nil
}

// CallCompleteWithdrawal simulates CompleteWithdrawal from opts.From and returns nil when it would succeed.
func (r *WithdrawalManagerReader) CallCompleteWithdrawal(ctx context.Context, opts *bind.CallOptions, req *CompleteWithdrawalRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kelp: callCompleteWithdrawal: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kelp: callCompleteWithdrawal: %w: opts.From is unset, and LRTWithdrawalManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kelp: callCompleteWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeCompleteWithdrawal(req.Asset, req.ReferralID)
	if err != nil {
		return fmt.Errorf("kelp: callCompleteWithdrawal: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kelp: callCompleteWithdrawal: %w", MapRevertError(err))
	}

	return nil
}

// CallInstantWithdrawal simulates InstantWithdrawal from opts.From and returns nil when it would succeed.
func (r *WithdrawalManagerReader) CallInstantWithdrawal(ctx context.Context, opts *bind.CallOptions, req *WithdrawRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kelp: callInstantWithdrawal: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kelp: callInstantWithdrawal: %w: opts.From is unset, and LRTWithdrawalManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kelp: callInstantWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInstantWithdrawal(req.Asset, req.RSETHAmount, req.ReferralID)
	if err != nil {
		return fmt.Errorf("kelp: callInstantWithdrawal: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kelp: callInstantWithdrawal: %w", MapRevertError(err))
	}

	return nil
}
