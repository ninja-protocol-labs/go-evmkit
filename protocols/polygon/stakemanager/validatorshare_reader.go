package stakemanager

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IValidatorShareReader = (*ValidatorShareReader)(nil)

// IValidatorShareReader is the ValidatorShare read surface beyond ERC-20: exchange rates, rewards, unbonds and delegation simulations.
type IValidatorShareReader interface {
	ActiveAmount(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	Delegation(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (bool, error)
	ExchangeRate(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	LiquidRewards(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	RewardPerShare(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	StakeAndRewards(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*StakeAndRewards, error)
	TotalStake(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*TotalStake, error)
	InitialRewardPerShare(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	IsLocked(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (bool, error)
	MinAmount(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	LastRewardPerShare(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	StakeManager(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*types.Address, error)
	StakingLogger(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*types.Address, error)
	UnbondNonce(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error)
	LegacyUnbond(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*Unbond, error)
	Unbond(ctx context.Context, opts *bind.CallOptions, req *UnbondRequest) (*Unbond, error)
	ValidatorID(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	WithdrawExchangeRate(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	WithdrawPool(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	WithdrawShares(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error)
	CallBuyVoucherPOL(ctx context.Context, opts *bind.CallOptions, req *BuyVoucherRequest) (*big.Int, error)
	CallBuyVoucherWithPermit(ctx context.Context, opts *bind.CallOptions, req *BuyVoucherWithPermitRequest) (*big.Int, error)
	CallSellVoucherNewPOL(ctx context.Context, opts *bind.CallOptions, req *SellVoucherRequest) error
	CallUnstakeClaimTokensNewPOL(ctx context.Context, opts *bind.CallOptions, req *UnstakeClaimRequest) error
	CallUnstakeClaimTokensPOL(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) error
	CallWithdrawRewardsPOL(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) error
	CallRestakePOL(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*Restake, error)
	CallRestakeAndStakePOL(ctx context.Context, opts *bind.CallOptions, req *RestakeAndStakeRequest) (*Restake, error)
	CallRestakeAndUnstakePOL(ctx context.Context, opts *bind.CallOptions, req *RestakeAndUnstakeRequest) (*big.Int, error)
	CallTransferPOL(ctx context.Context, opts *bind.CallOptions, req *TransferSharesRequest) (bool, error)
}

// ValidatorShareReader implements IValidatorShareReader over a Client.
type ValidatorShareReader struct {
	c rpc.Client
}

// NewValidatorShareReader returns a ValidatorShareReader calling contracts via c.
func NewValidatorShareReader(c rpc.Client) *ValidatorShareReader {
	return &ValidatorShareReader{
		c: c,
	}
}

// ActiveAmount returns the POL delegated and not unbonding.
func (r *ValidatorShareReader) ActiveAmount(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: activeAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeActiveAmount())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: activeAmount: %w", MapRevertError(err))
	}

	out, err := DecodeActiveAmount(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: activeAmount: %w", err)
	}

	return out, nil
}

// Delegation returns whether the validator accepts new delegations.
func (r *ValidatorShareReader) Delegation(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakemanager: delegation: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDelegation())
	if err != nil {
		return false, fmt.Errorf("stakemanager: delegation: %w", MapRevertError(err))
	}

	out, err := DecodeDelegation(data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: delegation: %w", err)
	}

	return out, nil
}

// ExchangeRate returns the POL per share scaled by ExchangeRatePrecision.
func (r *ValidatorShareReader) ExchangeRate(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: exchangeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeExchangeRate())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: exchangeRate: %w", MapRevertError(err))
	}

	out, err := DecodeExchangeRate(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: exchangeRate: %w", err)
	}

	return out, nil
}

// LiquidRewards returns the delegator's POL reward claimable now.
func (r *ValidatorShareReader) LiquidRewards(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: liquidRewards: %w", err)
	}

	calldata, err := EncodeLiquidRewards(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: liquidRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: liquidRewards: %w", MapRevertError(err))
	}

	out, err := DecodeLiquidRewards(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: liquidRewards: %w", err)
	}

	return out, nil
}

// RewardPerShare returns the reward per share including rewards not yet pulled from the StakeManager, scaled by 1e25.
func (r *ValidatorShareReader) RewardPerShare(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: rewardPerShare: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRewardPerShare())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: rewardPerShare: %w", MapRevertError(err))
	}

	out, err := DecodeRewardPerShare(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: rewardPerShare: %w", err)
	}

	return out, nil
}

// StakeAndRewards returns the POL the delegator's shares are worth and its claimable reward.
func (r *ValidatorShareReader) StakeAndRewards(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*StakeAndRewards, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: stakeAndRewards: %w", err)
	}

	calldata, err := EncodeStakeAndRewards(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakeAndRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakeAndRewards: %w", MapRevertError(err))
	}

	out, err := DecodeStakeAndRewards(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakeAndRewards: %w", err)
	}

	return out, nil
}

// TotalStake returns the POL the delegator's shares are worth and the exchange rate used.
func (r *ValidatorShareReader) TotalStake(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*TotalStake, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: totalStake: %w", err)
	}

	calldata, err := EncodeTotalStake(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalStake: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalStake: %w", MapRevertError(err))
	}

	out, err := DecodeTotalStake(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalStake: %w", err)
	}

	return out, nil
}

// InitialRewardPerShare returns the reward per share at the delegator's last reward sync.
func (r *ValidatorShareReader) InitialRewardPerShare(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: initialRewardPerShare: %w", err)
	}

	calldata, err := EncodeInitialRewardPerShare(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: initialRewardPerShare: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: initialRewardPerShare: %w", MapRevertError(err))
	}

	out, err := DecodeInitialRewardPerShare(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: initialRewardPerShare: %w", err)
	}

	return out, nil
}

// IsLocked returns whether the ValidatorShare is locked, which blocks buying shares.
func (r *ValidatorShareReader) IsLocked(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakemanager: isLocked: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsLocked())
	if err != nil {
		return false, fmt.Errorf("stakemanager: isLocked: %w", MapRevertError(err))
	}

	out, err := DecodeIsLocked(data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: isLocked: %w", err)
	}

	return out, nil
}

// MinAmount returns the smallest reward withdrawRewardsPOL and restakePOL act on.
func (r *ValidatorShareReader) MinAmount(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: minAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinAmount())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: minAmount: %w", MapRevertError(err))
	}

	out, err := DecodeMinAmount(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: minAmount: %w", err)
	}

	return out, nil
}

// LastRewardPerShare returns the reward per share at the last sync, scaled by 1e25.
func (r *ValidatorShareReader) LastRewardPerShare(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: lastRewardPerShare: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLastRewardPerShare())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: lastRewardPerShare: %w", MapRevertError(err))
	}

	out, err := DecodeLastRewardPerShare(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: lastRewardPerShare: %w", err)
	}

	return out, nil
}

// StakeManager returns the StakeManager this ValidatorShare belongs to.
func (r *ValidatorShareReader) StakeManager(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: stakeManager: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakeManager())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakeManager: %w", MapRevertError(err))
	}

	out, err := DecodeStakeManager(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakeManager: %w", err)
	}

	return out, nil
}

// StakingLogger returns the StakingInfo logger this ValidatorShare emits through.
func (r *ValidatorShareReader) StakingLogger(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: stakingLogger: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakingLogger())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakingLogger: %w", MapRevertError(err))
	}

	out, err := DecodeStakingLogger(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: stakingLogger: %w", err)
	}

	return out, nil
}

// UnbondNonce returns the delegator's latest unbond nonce, zero if it never unbonded.
func (r *ValidatorShareReader) UnbondNonce(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: unbondNonce: %w", err)
	}

	calldata, err := EncodeUnbondNonce(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unbondNonce: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unbondNonce: %w", MapRevertError(err))
	}

	out, err := DecodeUnbondNonce(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unbondNonce: %w", err)
	}

	return out, nil
}

// LegacyUnbond returns the delegator's unbond from the pre-nonce sellVoucher, which blocks buying shares until claimed.
func (r *ValidatorShareReader) LegacyUnbond(ctx context.Context, opts *bind.CallOptions, req *DelegatorRequest) (*Unbond, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: legacyUnbond: %w", err)
	}

	calldata, err := EncodeLegacyUnbond(req.Delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: legacyUnbond: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: legacyUnbond: %w", MapRevertError(err))
	}

	out, err := DecodeLegacyUnbond(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: legacyUnbond: %w", err)
	}

	return out, nil
}

// Unbond returns the shares and withdrawEpoch of one unbond, zero once claimed.
func (r *ValidatorShareReader) Unbond(ctx context.Context, opts *bind.CallOptions, req *UnbondRequest) (*Unbond, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: unbond: %w", err)
	}

	calldata, err := EncodeUnbond(req.Delegator, req.Nonce)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unbond: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unbond: %w", MapRevertError(err))
	}

	out, err := DecodeUnbond(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: unbond: %w", err)
	}

	return out, nil
}

// ValidatorID returns the validator ID this ValidatorShare belongs to.
func (r *ValidatorShareReader) ValidatorID(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeValidatorID())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorID: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorID(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorID: %w", err)
	}

	return out, nil
}

// WithdrawExchangeRate returns the POL per unbonding share scaled by ExchangeRatePrecision.
func (r *ValidatorShareReader) WithdrawExchangeRate(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawExchangeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawExchangeRate())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawExchangeRate: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawExchangeRate(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawExchangeRate: %w", err)
	}

	return out, nil
}

// WithdrawPool returns the POL waiting in unbonds.
func (r *ValidatorShareReader) WithdrawPool(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawPool())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawPool: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawPool(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawPool: %w", err)
	}

	return out, nil
}

// WithdrawShares returns the unbonding shares over WithdrawPool.
func (r *ValidatorShareReader) WithdrawShares(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawShares: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawShares())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawShares: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawShares(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawShares: %w", err)
	}

	return out, nil
}

// CallBuyVoucherPOL simulates BuyVoucherPOL from opts.From and returns its decoded result.
func (r *ValidatorShareReader) CallBuyVoucherPOL(ctx context.Context, opts *bind.CallOptions, req *BuyVoucherRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherPOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherPOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyVoucherPOL(req.Amount, req.MinSharesToMint)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherPOL: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherPOL: %w", MapRevertError(err))
	}

	out, err := DecodeBuyVoucherPOL(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherPOL: %w", err)
	}

	return out, nil
}

// CallBuyVoucherWithPermit simulates BuyVoucherWithPermit from opts.From and returns its decoded result.
func (r *ValidatorShareReader) CallBuyVoucherWithPermit(ctx context.Context, opts *bind.CallOptions, req *BuyVoucherWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherWithPermit: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBuyVoucherWithPermit(req.Amount, req.MinSharesToMint, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeBuyVoucherWithPermit(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callBuyVoucherWithPermit: %w", err)
	}

	return out, nil
}

// CallSellVoucherNewPOL simulates SellVoucherNewPOL from opts.From and returns nil when it would succeed.
func (r *ValidatorShareReader) CallSellVoucherNewPOL(ctx context.Context, opts *bind.CallOptions, req *SellVoucherRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakemanager: callSellVoucherNewPOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakemanager: callSellVoucherNewPOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakemanager: callSellVoucherNewPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSellVoucherNewPOL(req.ClaimAmount, req.MaximumSharesToBurn)
	if err != nil {
		return fmt.Errorf("stakemanager: callSellVoucherNewPOL: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("stakemanager: callSellVoucherNewPOL: %w", MapRevertError(err))
	}

	return nil
}

// CallUnstakeClaimTokensNewPOL simulates UnstakeClaimTokensNewPOL from opts.From and returns nil when it would succeed.
func (r *ValidatorShareReader) CallUnstakeClaimTokensNewPOL(ctx context.Context, opts *bind.CallOptions, req *UnstakeClaimRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensNewPOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensNewPOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensNewPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnstakeClaimTokensNewPOL(req.UnbondNonce)
	if err != nil {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensNewPOL: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensNewPOL: %w", MapRevertError(err))
	}

	return nil
}

// CallUnstakeClaimTokensPOL simulates UnstakeClaimTokensPOL from opts.From and returns nil when it would succeed.
func (r *ValidatorShareReader) CallUnstakeClaimTokensPOL(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensPOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensPOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnstakeClaimTokensPOL()); err != nil {
		return fmt.Errorf("stakemanager: callUnstakeClaimTokensPOL: %w", MapRevertError(err))
	}

	return nil
}

// CallWithdrawRewardsPOL simulates WithdrawRewardsPOL from opts.From and returns nil when it would succeed.
func (r *ValidatorShareReader) CallWithdrawRewardsPOL(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakemanager: callWithdrawRewardsPOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakemanager: callWithdrawRewardsPOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakemanager: callWithdrawRewardsPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawRewardsPOL()); err != nil {
		return fmt.Errorf("stakemanager: callWithdrawRewardsPOL: %w", MapRevertError(err))
	}

	return nil
}

// CallRestakePOL simulates RestakePOL from opts.From and returns its decoded result.
func (r *ValidatorShareReader) CallRestakePOL(ctx context.Context, opts *bind.CallOptions, req *ValidatorShareRequest) (*Restake, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakePOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("stakemanager: callRestakePOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: callRestakePOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRestakePOL())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakePOL: %w", MapRevertError(err))
	}

	out, err := DecodeRestakePOL(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakePOL: %w", err)
	}

	return out, nil
}

// CallRestakeAndStakePOL simulates RestakeAndStakePOL from opts.From and returns its decoded result.
func (r *ValidatorShareReader) CallRestakeAndStakePOL(ctx context.Context, opts *bind.CallOptions, req *RestakeAndStakeRequest) (*Restake, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndStakePOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("stakemanager: callRestakeAndStakePOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: callRestakeAndStakePOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRestakeAndStakePOL(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndStakePOL: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndStakePOL: %w", MapRevertError(err))
	}

	out, err := DecodeRestakeAndStakePOL(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndStakePOL: %w", err)
	}

	return out, nil
}

// CallRestakeAndUnstakePOL simulates RestakeAndUnstakePOL from opts.From and returns its decoded result.
func (r *ValidatorShareReader) CallRestakeAndUnstakePOL(ctx context.Context, opts *bind.CallOptions, req *RestakeAndUnstakeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndUnstakePOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("stakemanager: callRestakeAndUnstakePOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("stakemanager: callRestakeAndUnstakePOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRestakeAndUnstakePOL(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndUnstakePOL: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndUnstakePOL: %w", MapRevertError(err))
	}

	out, err := DecodeRestakeAndUnstakePOL(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: callRestakeAndUnstakePOL: %w", err)
	}

	return out, nil
}

// CallTransferPOL simulates TransferPOL from opts.From and returns its decoded result.
func (r *ValidatorShareReader) CallTransferPOL(ctx context.Context, opts *bind.CallOptions, req *TransferSharesRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakemanager: callTransferPOL: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return false, fmt.Errorf("stakemanager: callTransferPOL: %w: opts.From is unset, and ValidatorShare acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return false, fmt.Errorf("stakemanager: callTransferPOL: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeTransferPOL(req.To, req.Value)
	if err != nil {
		return false, fmt.Errorf("stakemanager: callTransferPOL: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("stakemanager: callTransferPOL: %w", MapRevertError(err))
	}

	out, err := DecodeTransferPOL(data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: callTransferPOL: %w", err)
	}

	return out, nil
}
