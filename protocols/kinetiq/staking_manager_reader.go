package kinetiq

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakingManagerReader = (*StakingManagerReader)(nil)

// IStakingManagerReader is the StakingManager read surface: limits, delays, fees, totals, pause flags and withdrawals, plus staker simulations.
type IStakingManagerReader interface {
	MinStakeAmount(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	MaxStakeAmount(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	MinWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	StakingLimit(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	WithdrawalDelay(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	QuickWithdrawalDelay(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	UnstakeFeeRate(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	TotalStaked(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	TotalClaimed(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	TotalQueuedWithdrawals(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	HYPEBuffer(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	TargetBuffer(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error)
	StakingPaused(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (bool, error)
	WithdrawalPaused(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (bool, error)
	WhitelistEnabled(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (bool, error)
	IsWhitelisted(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (bool, error)
	NextWithdrawalID(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (*big.Int, error)
	WithdrawalRequest(ctx context.Context, opts *bind.CallOptions, req *WithdrawalIDRequest) (*WithdrawalRequest, error)
	InstantUnstakePool(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*types.Address, error)
	StakingAccountant(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*types.Address, error)
	Token(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*types.Address, error)
	CallStake(ctx context.Context, opts *bind.CallOptions, req *StakeRequest) error
	CallStakeToValidator(ctx context.Context, opts *bind.CallOptions, req *StakeToValidatorRequest) error
	CallQueueWithdrawal(ctx context.Context, opts *bind.CallOptions, req *QueueWithdrawalRequest) error
	CallConfirmWithdrawal(ctx context.Context, opts *bind.CallOptions, req *ConfirmWithdrawalRequest) error
	CallBatchConfirmWithdrawals(ctx context.Context, opts *bind.CallOptions, req *BatchConfirmWithdrawalsRequest) error
	CallInstantUnstake(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakeRequest) error
}

// StakingManagerReader implements IStakingManagerReader over a Client.
type StakingManagerReader struct {
	c rpc.Client
}

// NewStakingManagerReader returns a StakingManagerReader calling contracts via c.
func NewStakingManagerReader(c rpc.Client) *StakingManagerReader {
	return &StakingManagerReader{
		c: c,
	}
}

// MinStakeAmount returns the smallest stake in HYPE wei.
func (r *StakingManagerReader) MinStakeAmount(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: minStakeAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinStakeAmount())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: minStakeAmount: %w", MapRevertError(err))
	}

	out, err := DecodeMinStakeAmount(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: minStakeAmount: %w", err)
	}

	return out, nil
}

// MaxStakeAmount returns the largest single stake in HYPE wei, 0 for no cap.
func (r *StakingManagerReader) MaxStakeAmount(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: maxStakeAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxStakeAmount())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: maxStakeAmount: %w", MapRevertError(err))
	}

	out, err := DecodeMaxStakeAmount(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: maxStakeAmount: %w", err)
	}

	return out, nil
}

// MinWithdrawalAmount returns the smallest kHYPE amount a withdrawal or instant unstake takes.
func (r *StakingManagerReader) MinWithdrawalAmount(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: minWithdrawalAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinWithdrawalAmount())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: minWithdrawalAmount: %w", MapRevertError(err))
	}

	out, err := DecodeMinWithdrawalAmount(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: minWithdrawalAmount: %w", err)
	}

	return out, nil
}

// StakingLimit returns the cap on net staked HYPE, 0 for none.
func (r *StakingManagerReader) StakingLimit(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: stakingLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakingLimit())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: stakingLimit: %w", MapRevertError(err))
	}

	out, err := DecodeStakingLimit(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: stakingLimit: %w", err)
	}

	return out, nil
}

// WithdrawalDelay returns the seconds a queued withdrawal waits before it can be confirmed.
func (r *StakingManagerReader) WithdrawalDelay(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalDelay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawalDelay())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalDelay: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawalDelay(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalDelay: %w", err)
	}

	return out, nil
}

// QuickWithdrawalDelay returns the shorter wait for a withdrawal the buffer covered in full.
func (r *StakingManagerReader) QuickWithdrawalDelay(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: quickWithdrawalDelay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeQuickWithdrawalDelay())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: quickWithdrawalDelay: %w", MapRevertError(err))
	}

	out, err := DecodeQuickWithdrawalDelay(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: quickWithdrawalDelay: %w", err)
	}

	return out, nil
}

// UnstakeFeeRate returns the queued withdrawal fee in basis points of the kHYPE amount.
func (r *StakingManagerReader) UnstakeFeeRate(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: unstakeFeeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnstakeFeeRate())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: unstakeFeeRate: %w", MapRevertError(err))
	}

	out, err := DecodeUnstakeFeeRate(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: unstakeFeeRate: %w", err)
	}

	return out, nil
}

// TotalStaked returns the HYPE ever staked through the manager.
func (r *StakingManagerReader) TotalStaked(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: totalStaked: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalStaked())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalStaked: %w", MapRevertError(err))
	}

	out, err := DecodeTotalStaked(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalStaked: %w", err)
	}

	return out, nil
}

// TotalClaimed returns the HYPE paid out by confirmed withdrawals and instant unstakes.
func (r *StakingManagerReader) TotalClaimed(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: totalClaimed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalClaimed())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalClaimed: %w", MapRevertError(err))
	}

	out, err := DecodeTotalClaimed(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalClaimed: %w", err)
	}

	return out, nil
}

// TotalQueuedWithdrawals returns the HYPE queued for withdrawal and not yet confirmed.
func (r *StakingManagerReader) TotalQueuedWithdrawals(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: totalQueuedWithdrawals: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalQueuedWithdrawals())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalQueuedWithdrawals: %w", MapRevertError(err))
	}

	out, err := DecodeTotalQueuedWithdrawals(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: totalQueuedWithdrawals: %w", err)
	}

	return out, nil
}

// HYPEBuffer returns the HYPE the manager holds back from delegation to serve withdrawals.
func (r *StakingManagerReader) HYPEBuffer(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: hypeBuffer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeHYPEBuffer())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: hypeBuffer: %w", MapRevertError(err))
	}

	out, err := DecodeHYPEBuffer(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: hypeBuffer: %w", err)
	}

	return out, nil
}

// TargetBuffer returns the buffer size the manager refills to.
func (r *StakingManagerReader) TargetBuffer(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: targetBuffer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTargetBuffer())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: targetBuffer: %w", MapRevertError(err))
	}

	out, err := DecodeTargetBuffer(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: targetBuffer: %w", err)
	}

	return out, nil
}

// StakingPaused returns whether staking is paused.
func (r *StakingManagerReader) StakingPaused(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kinetiq: stakingPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakingPaused())
	if err != nil {
		return false, fmt.Errorf("kinetiq: stakingPaused: %w", MapRevertError(err))
	}

	out, err := DecodeStakingPaused(data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: stakingPaused: %w", err)
	}

	return out, nil
}

// WithdrawalPaused returns whether withdrawals and instant unstakes are paused.
func (r *StakingManagerReader) WithdrawalPaused(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kinetiq: withdrawalPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawalPaused())
	if err != nil {
		return false, fmt.Errorf("kinetiq: withdrawalPaused: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawalPaused(data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: withdrawalPaused: %w", err)
	}

	return out, nil
}

// WhitelistEnabled returns whether only whitelisted addresses may stake and withdraw.
func (r *StakingManagerReader) WhitelistEnabled(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kinetiq: whitelistEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWhitelistEnabled())
	if err != nil {
		return false, fmt.Errorf("kinetiq: whitelistEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeWhitelistEnabled(data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: whitelistEnabled: %w", err)
	}

	return out, nil
}

// IsWhitelisted returns whether the user is on the whitelist.
func (r *StakingManagerReader) IsWhitelisted(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kinetiq: isWhitelisted: %w", err)
	}

	calldata, err := EncodeIsWhitelisted(req.User)
	if err != nil {
		return false, fmt.Errorf("kinetiq: isWhitelisted: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("kinetiq: isWhitelisted: %w", MapRevertError(err))
	}

	out, err := DecodeIsWhitelisted(data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: isWhitelisted: %w", err)
	}

	return out, nil
}

// NextWithdrawalID returns the ID the user's next queued withdrawal gets, which is also the count so far.
func (r *StakingManagerReader) NextWithdrawalID(ctx context.Context, opts *bind.CallOptions, req *UserRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: nextWithdrawalID: %w", err)
	}

	calldata, err := EncodeNextWithdrawalID(req.User)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: nextWithdrawalID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: nextWithdrawalID: %w", MapRevertError(err))
	}

	out, err := DecodeNextWithdrawalID(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: nextWithdrawalID: %w", err)
	}

	return out, nil
}

// WithdrawalRequest returns the user's queued withdrawal, all zero once confirmed.
func (r *StakingManagerReader) WithdrawalRequest(ctx context.Context, opts *bind.CallOptions, req *WithdrawalIDRequest) (*WithdrawalRequest, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalRequest: %w", err)
	}

	calldata, err := EncodeWithdrawalRequest(req.User, req.WithdrawalID)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalRequest: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalRequest: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawalRequest(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: withdrawalRequest: %w", err)
	}

	return out, nil
}

// InstantUnstakePool returns the InstantUnstakePool, the zero address when instant unstake is off.
func (r *StakingManagerReader) InstantUnstakePool(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakePool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeInstantUnstakePool())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakePool: %w", MapRevertError(err))
	}

	out, err := DecodeInstantUnstakePool(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakePool: %w", err)
	}

	return out, nil
}

// StakingAccountant returns the StakingAccountant that prices kHYPE.
func (r *StakingManagerReader) StakingAccountant(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: stakingAccountant: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakingAccountant())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: stakingAccountant: %w", MapRevertError(err))
	}

	out, err := DecodeStakingAccountant(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: stakingAccountant: %w", err)
	}

	return out, nil
}

// Token returns the kHYPE token the manager mints.
func (r *StakingManagerReader) Token(ctx context.Context, opts *bind.CallOptions, req *StakingManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: token: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: token: %w", MapRevertError(err))
	}

	out, err := DecodeToken(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: token: %w", err)
	}

	return out, nil
}

// CallStake simulates Stake from opts.From with msg.value set to req.Amount, so opts.Value must be nil.
func (r *StakingManagerReader) CallStake(ctx context.Context, opts *bind.CallOptions, req *StakeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kinetiq: callStake: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kinetiq: callStake: %w: opts.From is unset, and StakingManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return fmt.Errorf("kinetiq: callStake: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	if _, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, EncodeStake()); err != nil {
		return fmt.Errorf("kinetiq: callStake: %w", MapRevertError(err))
	}

	return nil
}

// CallStakeToValidator simulates StakeToValidator from opts.From with msg.value set to req.Amount, so opts.Value must be nil.
func (r *StakingManagerReader) CallStakeToValidator(ctx context.Context, opts *bind.CallOptions, req *StakeToValidatorRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kinetiq: callStakeToValidator: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kinetiq: callStakeToValidator: %w: opts.From is unset, and StakingManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return fmt.Errorf("kinetiq: callStakeToValidator: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeStakeToValidator(req.Validator)
	if err != nil {
		return fmt.Errorf("kinetiq: callStakeToValidator: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, calldata); err != nil {
		return fmt.Errorf("kinetiq: callStakeToValidator: %w", MapRevertError(err))
	}

	return nil
}

// CallQueueWithdrawal simulates QueueWithdrawal from opts.From and returns nil when it would succeed.
func (r *StakingManagerReader) CallQueueWithdrawal(ctx context.Context, opts *bind.CallOptions, req *QueueWithdrawalRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kinetiq: callQueueWithdrawal: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kinetiq: callQueueWithdrawal: %w: opts.From is unset, and StakingManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kinetiq: callQueueWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeQueueWithdrawal(req.Amount)
	if err != nil {
		return fmt.Errorf("kinetiq: callQueueWithdrawal: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kinetiq: callQueueWithdrawal: %w", MapRevertError(err))
	}

	return nil
}

// CallConfirmWithdrawal simulates ConfirmWithdrawal from opts.From and returns nil when it would succeed.
func (r *StakingManagerReader) CallConfirmWithdrawal(ctx context.Context, opts *bind.CallOptions, req *ConfirmWithdrawalRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kinetiq: callConfirmWithdrawal: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kinetiq: callConfirmWithdrawal: %w: opts.From is unset, and StakingManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kinetiq: callConfirmWithdrawal: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeConfirmWithdrawal(req.WithdrawalID)
	if err != nil {
		return fmt.Errorf("kinetiq: callConfirmWithdrawal: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kinetiq: callConfirmWithdrawal: %w", MapRevertError(err))
	}

	return nil
}

// CallBatchConfirmWithdrawals simulates BatchConfirmWithdrawals from opts.From and returns nil when it would succeed.
func (r *StakingManagerReader) CallBatchConfirmWithdrawals(ctx context.Context, opts *bind.CallOptions, req *BatchConfirmWithdrawalsRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kinetiq: callBatchConfirmWithdrawals: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kinetiq: callBatchConfirmWithdrawals: %w: opts.From is unset, and StakingManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kinetiq: callBatchConfirmWithdrawals: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBatchConfirmWithdrawals(req.WithdrawalIDs)
	if err != nil {
		return fmt.Errorf("kinetiq: callBatchConfirmWithdrawals: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kinetiq: callBatchConfirmWithdrawals: %w", MapRevertError(err))
	}

	return nil
}

// CallInstantUnstake simulates InstantUnstake from opts.From and returns nil when it would succeed.
func (r *StakingManagerReader) CallInstantUnstake(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kinetiq: callInstantUnstake: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kinetiq: callInstantUnstake: %w: opts.From is unset, and StakingManager acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kinetiq: callInstantUnstake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeInstantUnstake(req.Amount, req.MinHYPEOut)
	if err != nil {
		return fmt.Errorf("kinetiq: callInstantUnstake: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kinetiq: callInstantUnstake: %w", MapRevertError(err))
	}

	return nil
}
