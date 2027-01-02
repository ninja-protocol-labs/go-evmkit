package safetymodule

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
)

var _ IStakedTokenReader = (*StakedTokenReader)(nil)

// IStakedTokenReader is the Safety Module read surface of IStakedTokenV3, with Call* simulations of every write.
type IStakedTokenReader interface {
	StakedToken(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Address, error)
	RewardToken(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Address, error)
	RewardsVault(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Address, error)
	UnstakeWindow(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error)
	DistributionEnd(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error)
	LowerBound(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error)
	GetCooldownSeconds(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error)
	GetExchangeRate(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error)
	GetMaxSlashablePercentage(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error)
	InPostSlashingPeriod(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (bool, error)
	PreviewStake(ctx context.Context, opts *bind.CallOptions, req *PreviewStakeRequest) (*big.Int, error)
	PreviewRedeem(ctx context.Context, opts *bind.CallOptions, req *PreviewRedeemRequest) (*big.Int, error)
	GetTotalRewardsBalance(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)
	StakerRewardsToClaim(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)
	StakersCooldowns(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*CooldownSnapshot, error)
	Assets(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*AssetData, error)
	GetUserAssetData(ctx context.Context, opts *bind.CallOptions, req *UserAssetDataRequest) (*big.Int, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error)
	DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Hash, error)
	CallStake(ctx context.Context, opts *bind.CallOptions, req *StakeRequest) error
	CallStakeWithPermit(ctx context.Context, opts *bind.CallOptions, req *StakeWithPermitRequest) error
	CallCooldown(ctx context.Context, opts *bind.CallOptions, req *CooldownRequest) error
	CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) error
	CallClaimRewards(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsRequest) error
	CallClaimRewardsAndRedeem(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsAndRedeemRequest) error
}

// StakedTokenReader implements IStakedTokenReader over a Client.
type StakedTokenReader struct {
	c rpc.Client
}

// NewStakedTokenReader returns a StakedTokenReader calling contracts via c.
func NewStakedTokenReader(c rpc.Client) *StakedTokenReader {
	return &StakedTokenReader{
		c: c,
	}
}

// StakedTokenV3 returns the token Stake pulls and Redeem pays, AAVE for stkAAVE.
func (r *StakedTokenReader) StakedToken(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: stakedToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStakedToken())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakedToken: %w", MapRevertError(err))
	}

	out, err := DecodeStakedToken(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakedToken: %w", err)
	}

	return out, nil
}

// RewardToken returns the token ClaimRewards pays.
func (r *StakedTokenReader) RewardToken(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: rewardToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRewardToken())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: rewardToken: %w", MapRevertError(err))
	}

	out, err := DecodeRewardToken(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: rewardToken: %w", err)
	}

	return out, nil
}

// RewardsVault returns the account claims are paid from, so a drained or unapproved vault makes claims revert.
func (r *StakedTokenReader) RewardsVault(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: rewardsVault: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRewardsVault())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: rewardsVault: %w", MapRevertError(err))
	}

	out, err := DecodeRewardsVault(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: rewardsVault: %w", err)
	}

	return out, nil
}

// UnstakeWindow returns the seconds Redeem stays open once the cooldown ends.
func (r *StakedTokenReader) UnstakeWindow(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: unstakeWindow: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnstakeWindow())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: unstakeWindow: %w", MapRevertError(err))
	}

	out, err := DecodeUnstakeWindow(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: unstakeWindow: %w", err)
	}

	return out, nil
}

// DistributionEnd returns the Unix time rewards stop accruing.
func (r *StakedTokenReader) DistributionEnd(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: distributionEnd: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDistributionEnd())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: distributionEnd: %w", MapRevertError(err))
	}

	out, err := DecodeDistributionEnd(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: distributionEnd: %w", err)
	}

	return out, nil
}

// LowerBound returns the one whole staked token a slash must leave in the module.
func (r *StakedTokenReader) LowerBound(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: lowerBound: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLowerBound())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: lowerBound: %w", MapRevertError(err))
	}

	out, err := DecodeLowerBound(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: lowerBound: %w", err)
	}

	return out, nil
}

// GetCooldownSeconds returns the wait between Cooldown and the unstake window.
func (r *StakedTokenReader) GetCooldownSeconds(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: getCooldownSeconds: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCooldownSeconds())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getCooldownSeconds: %w", MapRevertError(err))
	}

	out, err := DecodeGetCooldownSeconds(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getCooldownSeconds: %w", err)
	}

	return out, nil
}

// GetExchangeRate returns the shares per 1e18 staked token, which only a slash or returnFunds moves.
func (r *StakedTokenReader) GetExchangeRate(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: getExchangeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetExchangeRate())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getExchangeRate: %w", MapRevertError(err))
	}

	out, err := DecodeGetExchangeRate(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getExchangeRate: %w", err)
	}

	return out, nil
}

// GetMaxSlashablePercentage returns the largest share of the module one slash may take, in basis points.
func (r *StakedTokenReader) GetMaxSlashablePercentage(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: getMaxSlashablePercentage: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetMaxSlashablePercentage())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getMaxSlashablePercentage: %w", MapRevertError(err))
	}

	out, err := DecodeGetMaxSlashablePercentage(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getMaxSlashablePercentage: %w", err)
	}

	return out, nil
}

// InPostSlashingPeriod reports whether a slash is unsettled, when Stake reverts with ErrSlashingOngoing and Redeem needs no cooldown.
func (r *StakedTokenReader) InPostSlashingPeriod(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("safetymodule: inPostSlashingPeriod: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeInPostSlashingPeriod())
	if err != nil {
		return false, fmt.Errorf("safetymodule: inPostSlashingPeriod: %w", MapRevertError(err))
	}

	out, err := DecodeInPostSlashingPeriod(data)
	if err != nil {
		return false, fmt.Errorf("safetymodule: inPostSlashingPeriod: %w", err)
	}

	return out, nil
}

// PreviewStake returns the shares Stake of req.Assets mints at the current exchange rate.
func (r *StakedTokenReader) PreviewStake(ctx context.Context, opts *bind.CallOptions, req *PreviewStakeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: previewStake: %w", err)
	}

	calldata, err := EncodePreviewStake(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: previewStake: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: previewStake: %w", MapRevertError(err))
	}

	out, err := DecodePreviewStake(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: previewStake: %w", err)
	}

	return out, nil
}

// PreviewRedeem returns the staked token Redeem of req.Shares pays at the current exchange rate.
func (r *StakedTokenReader) PreviewRedeem(ctx context.Context, opts *bind.CallOptions, req *PreviewRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: previewRedeem: %w", err)
	}

	calldata, err := EncodePreviewRedeem(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: previewRedeem: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: previewRedeem: %w", MapRevertError(err))
	}

	out, err := DecodePreviewRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: previewRedeem: %w", err)
	}

	return out, nil
}

// GetTotalRewardsBalance returns the rewards req.Account could claim now, stored plus accrued.
func (r *StakedTokenReader) GetTotalRewardsBalance(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: getTotalRewardsBalance: %w", err)
	}

	calldata, err := EncodeGetTotalRewardsBalance(req.Account)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getTotalRewardsBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getTotalRewardsBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalRewardsBalance(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getTotalRewardsBalance: %w", err)
	}

	return out, nil
}

// StakerRewardsToClaim returns only the rewards stored at req.Account's last balance change, without what accrued since.
func (r *StakedTokenReader) StakerRewardsToClaim(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: stakerRewardsToClaim: %w", err)
	}

	calldata, err := EncodeStakerRewardsToClaim(req.Account)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakerRewardsToClaim: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakerRewardsToClaim: %w", MapRevertError(err))
	}

	out, err := DecodeStakerRewardsToClaim(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakerRewardsToClaim: %w", err)
	}

	return out, nil
}

// StakersCooldowns returns req.Account's cooldown snapshot; place it with CooldownSnapshot.Status.
func (r *StakedTokenReader) StakersCooldowns(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*CooldownSnapshot, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: stakersCooldowns: %w", err)
	}

	calldata, err := EncodeStakersCooldowns(req.Account)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakersCooldowns: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakersCooldowns: %w", MapRevertError(err))
	}

	out, err := DecodeStakersCooldowns(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: stakersCooldowns: %w", err)
	}

	return out, nil
}

// Assets returns the reward emission and global index of req.Asset, the module's own address for its stakers.
func (r *StakedTokenReader) Assets(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*AssetData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: assets: %w", err)
	}

	calldata, err := EncodeAssets(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: assets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: assets: %w", MapRevertError(err))
	}

	out, err := DecodeAssets(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: assets: %w", err)
	}

	return out, nil
}

// GetUserAssetData returns req.User's reward index for req.Asset at their last update.
func (r *StakedTokenReader) GetUserAssetData(ctx context.Context, opts *bind.CallOptions, req *UserAssetDataRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: getUserAssetData: %w", err)
	}

	calldata, err := EncodeGetUserAssetData(req.User, req.Asset)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getUserAssetData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getUserAssetData: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserAssetData(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: getUserAssetData: %w", err)
	}

	return out, nil
}

// Nonces returns req.Account's permit nonce through _nonces, which also works on the AAVE token for StakeWithPermit.
func (r *StakedTokenReader) Nonces(ctx context.Context, opts *bind.CallOptions, req *AccountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: nonces: %w", err)
	}

	calldata, err := EncodeNonces(req.Account)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeNonces(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: nonces: %w", err)
	}

	return out, nil
}

// DomainSeparator returns the EIP-712 domain separator permits on req.Contract are signed under.
func (r *StakedTokenReader) DomainSeparator(ctx context.Context, opts *bind.CallOptions, req *StakedTokenRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("safetymodule: domainSeparator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, erc2612.EncodeDomainSeparator())
	if err != nil {
		return nil, fmt.Errorf("safetymodule: domainSeparator: %w", MapRevertError(err))
	}

	b, err := erc2612.DecodeDomainSeparator(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: domainSeparator: %w", err)
	}

	return types.NewHashFromBytes(b), nil
}

// CallStake simulates Stake, which returns nothing, so a nil error means it would succeed.
func (r *StakedTokenReader) CallStake(ctx context.Context, opts *bind.CallOptions, req *StakeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("safetymodule: callStake: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("safetymodule: callStake: %w: opts.From is unset, and the module would pull the staked token from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("safetymodule: callStake: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeStake(req.To, req.Amount)
	if err != nil {
		return fmt.Errorf("safetymodule: callStake: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("safetymodule: callStake: %w", MapRevertError(err))
	}

	return nil
}

// CallStakeWithPermit simulates StakeWithPermit, which returns nothing, so a nil error means it would succeed.
func (r *StakedTokenReader) CallStakeWithPermit(ctx context.Context, opts *bind.CallOptions, req *StakeWithPermitRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("safetymodule: callStakeWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("safetymodule: callStakeWithPermit: %w: opts.From is unset, and the permit signer must be the sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("safetymodule: callStakeWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeStakeWithPermit(req.Amount, req.Deadline, req.Signature)
	if err != nil {
		return fmt.Errorf("safetymodule: callStakeWithPermit: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("safetymodule: callStakeWithPermit: %w", MapRevertError(err))
	}

	return nil
}

// CallCooldown simulates Cooldown, which returns nothing, so a nil error means it would succeed.
func (r *StakedTokenReader) CallCooldown(ctx context.Context, opts *bind.CallOptions, req *CooldownRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("safetymodule: callCooldown: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("safetymodule: callCooldown: %w: opts.From is unset, and the zero address holds no shares to cool down", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("safetymodule: callCooldown: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCooldown()); err != nil {
		return fmt.Errorf("safetymodule: callCooldown: %w", MapRevertError(err))
	}

	return nil
}

// CallRedeem simulates Redeem, which returns nothing, so a nil error means it would succeed.
func (r *StakedTokenReader) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *RedeemRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("safetymodule: callRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("safetymodule: callRedeem: %w: opts.From is unset, and the zero address holds no cooldown to redeem", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("safetymodule: callRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedeem(req.To, req.Amount)
	if err != nil {
		return fmt.Errorf("safetymodule: callRedeem: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("safetymodule: callRedeem: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimRewards simulates ClaimRewards, which returns nothing, so a nil error means it would succeed.
func (r *StakedTokenReader) CallClaimRewards(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("safetymodule: callClaimRewards: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("safetymodule: callClaimRewards: %w: opts.From is unset, and the zero address holds no rewards to claim", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("safetymodule: callClaimRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewards(req.To, req.Amount)
	if err != nil {
		return fmt.Errorf("safetymodule: callClaimRewards: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("safetymodule: callClaimRewards: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimRewardsAndRedeem simulates ClaimRewardsAndRedeem, which returns nothing, so a nil error means it would succeed.
func (r *StakedTokenReader) CallClaimRewardsAndRedeem(ctx context.Context, opts *bind.CallOptions, req *ClaimRewardsAndRedeemRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("safetymodule: callClaimRewardsAndRedeem: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("safetymodule: callClaimRewardsAndRedeem: %w: opts.From is unset, and the zero address holds no rewards or cooldown", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("safetymodule: callClaimRewardsAndRedeem: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimRewardsAndRedeem(req.To, req.ClaimAmount, req.RedeemAmount)
	if err != nil {
		return fmt.Errorf("safetymodule: callClaimRewardsAndRedeem: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("safetymodule: callClaimRewardsAndRedeem: %w", MapRevertError(err))
	}

	return nil
}
