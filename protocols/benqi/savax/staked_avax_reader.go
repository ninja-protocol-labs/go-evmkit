package savax

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakedAvaxReader = (*StakedAvaxReader)(nil)

// IStakedAvaxReader is the sAVAX read surface beyond ERC-20: the exchange rate, the withdrawal queue and unlock requests, plus staker simulations.
type IStakedAvaxReader interface {
	CooldownPeriod(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	FundedWithdrawalAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	LegacyExpiryThreshold(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	MigrationRate(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	MintingPaused(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (bool, error)
	OutstandingWithdrawalAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	IsPaused(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (bool, error)
	PooledAvaxByShares(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error)
	ProtocolRewardShare(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	ProtocolRewardShareRecipient(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*types.Address, error)
	SharesByPooledAvax(ctx context.Context, opts *bind.CallOptions, req *AvaxAmountRequest) (*big.Int, error)
	StakerCount(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	TotalPooledAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	TotalPooledAvaxCap(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	TotalShares(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	TotalWithdrawalAvaxClaimed(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	TotalWithdrawalAvaxRequested(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	UnlockRequestCount(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (*big.Int, error)
	UnlockRequest(ctx context.Context, opts *bind.CallOptions, req *UserIndexRequest) (*UnlockRequest, error)
	WithdrawableAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error)
	WithdrawalRequests(ctx context.Context, opts *bind.CallOptions, req *WithdrawalRequestsRequest) ([]WithdrawalRequest, error)
	CallSubmit(ctx context.Context, opts *bind.CallOptions, req *SubmitRequest) (*big.Int, error)
	CallRequestUnlock(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) error
	CallRedeemAll(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) error
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) error
	CallRedeemAllOverdueShares(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) error
	CallRedeemOverdueShares(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) error
}

// StakedAvaxReader implements IStakedAvaxReader over a Client.
type StakedAvaxReader struct {
	c rpc.Client
}

// NewStakedAvaxReader returns a StakedAvaxReader calling contracts via c.
func NewStakedAvaxReader(c rpc.Client) *StakedAvaxReader {
	return &StakedAvaxReader{
		c: c,
	}
}

// CooldownPeriod returns the seconds an unlock request waits before it can be redeemed.
func (r *StakedAvaxReader) CooldownPeriod(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: cooldownPeriod: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCooldownPeriod())
	if err != nil {
		return nil, fmt.Errorf("savax: cooldownPeriod: %w", MapRevertError(err))
	}

	out, err := DecodeCooldownPeriod(data)
	if err != nil {
		return nil, fmt.Errorf("savax: cooldownPeriod: %w", err)
	}

	return out, nil
}

// FundedWithdrawalAvax returns the cumulative withdrawal AVAX covered by claims plus the contract balance, which a request's cumulativeEnd must not pass.
func (r *StakedAvaxReader) FundedWithdrawalAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: fundedWithdrawalAvax: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFundedWithdrawalAvax())
	if err != nil {
		return nil, fmt.Errorf("savax: fundedWithdrawalAvax: %w", MapRevertError(err))
	}

	out, err := DecodeFundedWithdrawalAvax(data)
	if err != nil {
		return nil, fmt.Errorf("savax: fundedWithdrawalAvax: %w", err)
	}

	return out, nil
}

// LegacyExpiryThreshold returns the timestamp before which unpriced legacy unlock requests count as expired.
func (r *StakedAvaxReader) LegacyExpiryThreshold(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: legacyExpiryThreshold: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLegacyExpiryThreshold())
	if err != nil {
		return nil, fmt.Errorf("savax: legacyExpiryThreshold: %w", MapRevertError(err))
	}

	out, err := DecodeLegacyExpiryThreshold(data)
	if err != nil {
		return nil, fmt.Errorf("savax: legacyExpiryThreshold: %w", err)
	}

	return out, nil
}

// MigrationRate returns the AVAX per share, scaled by 1e18, that prices legacy unlock requests made after the threshold.
func (r *StakedAvaxReader) MigrationRate(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: migrationRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMigrationRate())
	if err != nil {
		return nil, fmt.Errorf("savax: migrationRate: %w", MapRevertError(err))
	}

	out, err := DecodeMigrationRate(data)
	if err != nil {
		return nil, fmt.Errorf("savax: migrationRate: %w", err)
	}

	return out, nil
}

// MintingPaused returns whether submit is paused.
func (r *StakedAvaxReader) MintingPaused(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("savax: mintingPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMintingPaused())
	if err != nil {
		return false, fmt.Errorf("savax: mintingPaused: %w", MapRevertError(err))
	}

	out, err := DecodeMintingPaused(data)
	if err != nil {
		return false, fmt.Errorf("savax: mintingPaused: %w", err)
	}

	return out, nil
}

// OutstandingWithdrawalAvax returns the withdrawal AVAX requested and not yet claimed.
func (r *StakedAvaxReader) OutstandingWithdrawalAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: outstandingWithdrawalAvax: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeOutstandingWithdrawalAvax())
	if err != nil {
		return nil, fmt.Errorf("savax: outstandingWithdrawalAvax: %w", MapRevertError(err))
	}

	out, err := DecodeOutstandingWithdrawalAvax(data)
	if err != nil {
		return nil, fmt.Errorf("savax: outstandingWithdrawalAvax: %w", err)
	}

	return out, nil
}

// IsPaused returns whether the contract is paused, which blocks submits, unlocks, redeems and transfers.
func (r *StakedAvaxReader) IsPaused(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("savax: isPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsPaused())
	if err != nil {
		return false, fmt.Errorf("savax: isPaused: %w", MapRevertError(err))
	}

	out, err := DecodeIsPaused(data)
	if err != nil {
		return false, fmt.Errorf("savax: isPaused: %w", err)
	}

	return out, nil
}

// PooledAvaxByShares returns the AVAX wei the shares are worth.
func (r *StakedAvaxReader) PooledAvaxByShares(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: pooledAvaxByShares: %w", err)
	}

	calldata, err := EncodePooledAvaxByShares(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("savax: pooledAvaxByShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("savax: pooledAvaxByShares: %w", MapRevertError(err))
	}

	out, err := DecodePooledAvaxByShares(data)
	if err != nil {
		return nil, fmt.Errorf("savax: pooledAvaxByShares: %w", err)
	}

	return out, nil
}

// ProtocolRewardShare returns the protocol cut of accrued rewards, scaled by 1e18.
func (r *StakedAvaxReader) ProtocolRewardShare(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: protocolRewardShare: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolRewardShare())
	if err != nil {
		return nil, fmt.Errorf("savax: protocolRewardShare: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolRewardShare(data)
	if err != nil {
		return nil, fmt.Errorf("savax: protocolRewardShare: %w", err)
	}

	return out, nil
}

// ProtocolRewardShareRecipient returns the receiver of the protocol reward cut.
func (r *StakedAvaxReader) ProtocolRewardShareRecipient(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: protocolRewardShareRecipient: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtocolRewardShareRecipient())
	if err != nil {
		return nil, fmt.Errorf("savax: protocolRewardShareRecipient: %w", MapRevertError(err))
	}

	out, err := DecodeProtocolRewardShareRecipient(data)
	if err != nil {
		return nil, fmt.Errorf("savax: protocolRewardShareRecipient: %w", err)
	}

	return out, nil
}

// SharesByPooledAvax returns the sAVAX shares the AVAX amount buys, reverting when it rounds to zero.
func (r *StakedAvaxReader) SharesByPooledAvax(ctx context.Context, opts *bind.CallOptions, req *AvaxAmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: sharesByPooledAvax: %w", err)
	}

	calldata, err := EncodeSharesByPooledAvax(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("savax: sharesByPooledAvax: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("savax: sharesByPooledAvax: %w", MapRevertError(err))
	}

	out, err := DecodeSharesByPooledAvax(data)
	if err != nil {
		return nil, fmt.Errorf("savax: sharesByPooledAvax: %w", err)
	}

	return out, nil
}

// StakerCount returns the number of addresses holding shares.
func (r *StakedAvaxReader) StakerCount(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: stakerCount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakerCount())
	if err != nil {
		return nil, fmt.Errorf("savax: stakerCount: %w", MapRevertError(err))
	}

	out, err := DecodeStakerCount(data)
	if err != nil {
		return nil, fmt.Errorf("savax: stakerCount: %w", err)
	}

	return out, nil
}

// TotalPooledAvax returns the AVAX backing the shares, excluding queued withdrawals.
func (r *StakedAvaxReader) TotalPooledAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: totalPooledAvax: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalPooledAvax())
	if err != nil {
		return nil, fmt.Errorf("savax: totalPooledAvax: %w", MapRevertError(err))
	}

	out, err := DecodeTotalPooledAvax(data)
	if err != nil {
		return nil, fmt.Errorf("savax: totalPooledAvax: %w", err)
	}

	return out, nil
}

// TotalPooledAvaxCap returns the cap on totalPooledAvax that submit must stay under.
func (r *StakedAvaxReader) TotalPooledAvaxCap(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: totalPooledAvaxCap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalPooledAvaxCap())
	if err != nil {
		return nil, fmt.Errorf("savax: totalPooledAvaxCap: %w", MapRevertError(err))
	}

	out, err := DecodeTotalPooledAvaxCap(data)
	if err != nil {
		return nil, fmt.Errorf("savax: totalPooledAvaxCap: %w", err)
	}

	return out, nil
}

// TotalShares returns the sAVAX shares in existence.
func (r *StakedAvaxReader) TotalShares(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: totalShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalShares())
	if err != nil {
		return nil, fmt.Errorf("savax: totalShares: %w", MapRevertError(err))
	}

	out, err := DecodeTotalShares(data)
	if err != nil {
		return nil, fmt.Errorf("savax: totalShares: %w", err)
	}

	return out, nil
}

// TotalWithdrawalAvaxClaimed returns the withdrawal AVAX redeemed so far.
func (r *StakedAvaxReader) TotalWithdrawalAvaxClaimed(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: totalWithdrawalAvaxClaimed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalWithdrawalAvaxClaimed())
	if err != nil {
		return nil, fmt.Errorf("savax: totalWithdrawalAvaxClaimed: %w", MapRevertError(err))
	}

	out, err := DecodeTotalWithdrawalAvaxClaimed(data)
	if err != nil {
		return nil, fmt.Errorf("savax: totalWithdrawalAvaxClaimed: %w", err)
	}

	return out, nil
}

// TotalWithdrawalAvaxRequested returns the withdrawal AVAX ever queued, the running cumulativeEnd.
func (r *StakedAvaxReader) TotalWithdrawalAvaxRequested(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: totalWithdrawalAvaxRequested: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalWithdrawalAvaxRequested())
	if err != nil {
		return nil, fmt.Errorf("savax: totalWithdrawalAvaxRequested: %w", MapRevertError(err))
	}

	out, err := DecodeTotalWithdrawalAvaxRequested(data)
	if err != nil {
		return nil, fmt.Errorf("savax: totalWithdrawalAvaxRequested: %w", err)
	}

	return out, nil
}

// UnlockRequestCount returns the number of unlock requests the user has open.
func (r *StakedAvaxReader) UnlockRequestCount(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: unlockRequestCount: %w", err)
	}

	calldata, err := EncodeUnlockRequestCount(req.User)
	if err != nil {
		return nil, fmt.Errorf("savax: unlockRequestCount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("savax: unlockRequestCount: %w", MapRevertError(err))
	}

	out, err := DecodeUnlockRequestCount(data)
	if err != nil {
		return nil, fmt.Errorf("savax: unlockRequestCount: %w", err)
	}

	return out, nil
}

// UnlockRequest returns when the unlock request started and the shares it queued.
func (r *StakedAvaxReader) UnlockRequest(ctx context.Context, opts *bind.CallOptions, req *UserIndexRequest) (*UnlockRequest, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: unlockRequest: %w", err)
	}

	calldata, err := EncodeUnlockRequest(req.User, req.Index)
	if err != nil {
		return nil, fmt.Errorf("savax: unlockRequest: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("savax: unlockRequest: %w", MapRevertError(err))
	}

	out, err := DecodeUnlockRequest(data)
	if err != nil {
		return nil, fmt.Errorf("savax: unlockRequest: %w", err)
	}

	return out, nil
}

// WithdrawableAvax returns the contract balance above outstanding withdrawals.
func (r *StakedAvaxReader) WithdrawableAvax(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: withdrawableAvax: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawableAvax())
	if err != nil {
		return nil, fmt.Errorf("savax: withdrawableAvax: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawableAvax(data)
	if err != nil {
		return nil, fmt.Errorf("savax: withdrawableAvax: %w", err)
	}

	return out, nil
}

// WithdrawalRequests returns the user's unlock requests with their AVAX amounts and cumulative funding ends.
func (r *StakedAvaxReader) WithdrawalRequests(ctx context.Context, opts *bind.CallOptions, req *WithdrawalRequestsRequest) ([]WithdrawalRequest, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: withdrawalRequests: %w", err)
	}

	calldata, err := EncodeWithdrawalRequests(req.User, req.From, req.To)
	if err != nil {
		return nil, fmt.Errorf("savax: withdrawalRequests: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("savax: withdrawalRequests: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawalRequests(data)
	if err != nil {
		return nil, fmt.Errorf("savax: withdrawalRequests: %w", err)
	}

	return out, nil
}

// CallSubmit simulates Submit with msg.value set to req.Amount, so opts.Value must be nil, and returns its decoded result.
func (r *StakedAvaxReader) CallSubmit(ctx context.Context, opts *bind.CallOptions, req *SubmitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("savax: callSubmit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("savax: callSubmit: %w: opts.From is unset, and StakedAvax acts for msg.sender", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("savax: callSubmit: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	data, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, EncodeSubmit())
	if err != nil {
		return nil, fmt.Errorf("savax: callSubmit: %w", MapRevertError(err))
	}

	out, err := DecodeSubmit(data)
	if err != nil {
		return nil, fmt.Errorf("savax: callSubmit: %w", err)
	}

	return out, nil
}

// CallRequestUnlock simulates RequestUnlock from opts.From and returns nil when it would succeed.
func (r *StakedAvaxReader) CallRequestUnlock(ctx context.Context, opts *bind.CallOptions, req *SharesRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("savax: callRequestUnlock: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("savax: callRequestUnlock: %w: opts.From is unset, and StakedAvax acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("savax: callRequestUnlock: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRequestUnlock(req.Shares)
	if err != nil {
		return fmt.Errorf("savax: callRequestUnlock: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("savax: callRequestUnlock: %w", MapRevertError(err))
	}

	return nil
}

// CallRedeemAll simulates RedeemAll from opts.From and returns nil when it would succeed.
func (r *StakedAvaxReader) CallRedeemAll(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("savax: callRedeemAll: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("savax: callRedeemAll: %w: opts.From is unset, and StakedAvax acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("savax: callRedeemAll: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRedeemAll()); err != nil {
		return fmt.Errorf("savax: callRedeemAll: %w", MapRevertError(err))
	}

	return nil
}

// CallRedeem simulates Redeem from opts.From and returns nil when it would succeed.
func (r *StakedAvaxReader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("savax: callRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("savax: callRedeem: %w: opts.From is unset, and StakedAvax acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("savax: callRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedeem(req.UnlockIndex)
	if err != nil {
		return fmt.Errorf("savax: callRedeem: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("savax: callRedeem: %w", MapRevertError(err))
	}

	return nil
}

// CallRedeemAllOverdueShares simulates RedeemAllOverdueShares from opts.From and returns nil when it would succeed.
func (r *StakedAvaxReader) CallRedeemAllOverdueShares(ctx context.Context, opts *bind.CallOptions, req *StakedAvaxRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("savax: callRedeemAllOverdueShares: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("savax: callRedeemAllOverdueShares: %w: opts.From is unset, and StakedAvax acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("savax: callRedeemAllOverdueShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRedeemAllOverdueShares()); err != nil {
		return fmt.Errorf("savax: callRedeemAllOverdueShares: %w", MapRevertError(err))
	}

	return nil
}

// CallRedeemOverdueShares simulates RedeemOverdueShares from opts.From and returns nil when it would succeed.
func (r *StakedAvaxReader) CallRedeemOverdueShares(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("savax: callRedeemOverdueShares: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("savax: callRedeemOverdueShares: %w: opts.From is unset, and StakedAvax acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("savax: callRedeemOverdueShares: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedeemOverdueShares(req.UnlockIndex)
	if err != nil {
		return fmt.Errorf("savax: callRedeemOverdueShares: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("savax: callRedeemOverdueShares: %w", MapRevertError(err))
	}

	return nil
}
