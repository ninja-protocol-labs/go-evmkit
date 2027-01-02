package umbrella

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRewardsControllerReader = (*RewardsControllerReader)(nil)

// IRewardsControllerReader is the user read surface of Umbrella's rewards controller, with Call* simulations of every write.
type IRewardsControllerReader interface {
	MaxRewardsLength(ctx context.Context, opts *bind.CallOptions, req *RewardsControllerRequest) (*big.Int, error)
	GetAllAssets(ctx context.Context, opts *bind.CallOptions, req *RewardsControllerRequest) ([]types.Address, error)
	GetAllRewards(ctx context.Context, opts *bind.CallOptions, req *RewardsAssetRequest) ([]types.Address, error)
	GetAssetData(ctx context.Context, opts *bind.CallOptions, req *RewardsAssetRequest) (*AssetData, error)
	GetAssetAndRewardsData(ctx context.Context, opts *bind.CallOptions, req *RewardsAssetRequest) (*AssetAndRewardsData, error)
	GetRewardData(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*RewardData, error)
	GetEmissionData(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*EmissionData, error)
	CalculateCurrentEmission(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*big.Int, error)
	CalculateCurrentEmissionScaled(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*big.Int, error)
	CalculateRewardIndex(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*big.Int, error)
	GetUserDataByAsset(ctx context.Context, opts *bind.CallOptions, req *UserAssetRequest) ([]UserRewardData, error)
	CalculateCurrentUserRewards(ctx context.Context, opts *bind.CallOptions, req *UserAssetRequest) ([]RewardAmount, error)
	GetUserDataByReward(ctx context.Context, opts *bind.CallOptions, req *UserRewardRequest) (*UserData, error)
	CalculateCurrentUserReward(ctx context.Context, opts *bind.CallOptions, req *UserRewardRequest) (*big.Int, error)
	IsClaimerAuthorized(ctx context.Context, opts *bind.CallOptions, req *IsClaimerAuthorizedRequest) (bool, error)
	Nonces(ctx context.Context, opts *bind.CallOptions, req *RewardsNoncesRequest) (*big.Int, error)
	CallSetClaimer(ctx context.Context, opts *bind.CallOptions, req *SetClaimerRequest) error
	CallClaimAllRewards(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsRequest) ([]RewardAmount, error)
	CallClaimAllRewardsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsOnBehalfRequest) ([]RewardAmount, error)
	CallClaimAllRewardsPermit(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsPermitRequest) ([]RewardAmount, error)
	CallClaimSelectedRewards(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsRequest) ([]*big.Int, error)
	CallClaimSelectedRewardsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsOnBehalfRequest) ([]*big.Int, error)
	CallClaimSelectedRewardsPermit(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsPermitRequest) ([]*big.Int, error)
	CallClaimAllRewardsForAssets(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsForAssetsRequest) ([][]RewardAmount, error)
	CallClaimAllRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsForAssetsOnBehalfRequest) ([][]RewardAmount, error)
	CallClaimSelectedRewardsForAssets(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsForAssetsRequest) ([][]*big.Int, error)
	CallClaimSelectedRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsForAssetsOnBehalfRequest) ([][]*big.Int, error)
}

// RewardsControllerReader implements IRewardsControllerReader over a Client.
type RewardsControllerReader struct {
	c rpc.Client
}

// NewRewardsControllerReader returns a RewardsControllerReader calling contracts via c.
func NewRewardsControllerReader(c rpc.Client) *RewardsControllerReader {
	return &RewardsControllerReader{
		c: c,
	}
}

// MaxRewardsLength returns the most rewards one asset can carry.
func (r *RewardsControllerReader) MaxRewardsLength(ctx context.Context, opts *bind.CallOptions, req *RewardsControllerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: maxRewardsLength: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxRewardsLength())
	if err != nil {
		return nil, fmt.Errorf("umbrella: maxRewardsLength: %w", MapRevertError(err))
	}

	out, err := DecodeMaxRewardsLength(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: maxRewardsLength: %w", err)
	}

	return out, nil
}

// GetAllAssets returns every stake token the controller tracks.
func (r *RewardsControllerReader) GetAllAssets(ctx context.Context, opts *bind.CallOptions, req *RewardsControllerRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getAllAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetAllAssets())
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAllAssets: %w", MapRevertError(err))
	}

	out, err := DecodeGetAllAssets(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAllAssets: %w", err)
	}

	return out, nil
}

// GetAllRewards returns the reward tokens req.Asset pays.
func (r *RewardsControllerReader) GetAllRewards(ctx context.Context, opts *bind.CallOptions, req *RewardsAssetRequest) ([]types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getAllRewards: %w", err)
	}

	calldata, err := EncodeGetAllRewards(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAllRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAllRewards: %w", MapRevertError(err))
	}

	out, err := DecodeGetAllRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAllRewards: %w", err)
	}

	return out, nil
}

// GetAssetData returns req.Asset's target liquidity and last update, a zero target meaning the asset is not set up.
func (r *RewardsControllerReader) GetAssetData(ctx context.Context, opts *bind.CallOptions, req *RewardsAssetRequest) (*AssetData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getAssetData: %w", err)
	}

	calldata, err := EncodeGetAssetData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAssetData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAssetData: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetData(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAssetData: %w", err)
	}

	return out, nil
}

// GetAssetAndRewardsData returns req.Asset's data with every reward it pays.
func (r *RewardsControllerReader) GetAssetAndRewardsData(ctx context.Context, opts *bind.CallOptions, req *RewardsAssetRequest) (*AssetAndRewardsData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getAssetAndRewardsData: %w", err)
	}

	calldata, err := EncodeGetAssetAndRewardsData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAssetAndRewardsData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAssetAndRewardsData: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetAndRewardsData(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getAssetAndRewardsData: %w", err)
	}

	return out, nil
}

// GetRewardData returns req.Reward's index, emission cap and distribution end on req.Asset.
func (r *RewardsControllerReader) GetRewardData(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*RewardData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getRewardData: %w", err)
	}

	calldata, err := EncodeGetRewardData(req.Asset, req.Reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getRewardData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getRewardData: %w", MapRevertError(err))
	}

	out, err := DecodeGetRewardData(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getRewardData: %w", err)
	}

	return out, nil
}

// GetEmissionData returns the emission curve req.Reward follows on req.Asset.
func (r *RewardsControllerReader) GetEmissionData(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*EmissionData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getEmissionData: %w", err)
	}

	calldata, err := EncodeGetEmissionData(req.Asset, req.Reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getEmissionData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getEmissionData: %w", MapRevertError(err))
	}

	out, err := DecodeGetEmissionData(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getEmissionData: %w", err)
	}

	return out, nil
}

// CalculateCurrentEmission returns the req.Reward paid per second across req.Asset now, zero after the distribution end.
func (r *RewardsControllerReader) CalculateCurrentEmission(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmission: %w", err)
	}

	calldata, err := EncodeCalculateCurrentEmission(req.Asset, req.Reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmission: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmission: %w", MapRevertError(err))
	}

	out, err := DecodeCalculateCurrentEmission(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmission: %w", err)
	}

	return out, nil
}

// CalculateCurrentEmissionScaled returns CalculateCurrentEmission scaled by the reward's decimals, as the index math uses it.
func (r *RewardsControllerReader) CalculateCurrentEmissionScaled(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmissionScaled: %w", err)
	}

	calldata, err := EncodeCalculateCurrentEmissionScaled(req.Asset, req.Reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmissionScaled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmissionScaled: %w", MapRevertError(err))
	}

	out, err := DecodeCalculateCurrentEmissionScaled(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentEmissionScaled: %w", err)
	}

	return out, nil
}

// CalculateRewardIndex returns req.Reward's index on req.Asset as of now.
func (r *RewardsControllerReader) CalculateRewardIndex(ctx context.Context, opts *bind.CallOptions, req *AssetRewardRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: calculateRewardIndex: %w", err)
	}

	calldata, err := EncodeCalculateRewardIndex(req.Asset, req.Reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateRewardIndex: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateRewardIndex: %w", MapRevertError(err))
	}

	out, err := DecodeCalculateRewardIndex(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateRewardIndex: %w", err)
	}

	return out, nil
}

// GetUserDataByAsset returns req.User's stored index and accrued amount for every reward of req.Asset.
func (r *RewardsControllerReader) GetUserDataByAsset(ctx context.Context, opts *bind.CallOptions, req *UserAssetRequest) ([]UserRewardData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByAsset: %w", err)
	}

	calldata, err := EncodeGetUserDataByAsset(req.Asset, req.User)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByAsset: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserDataByAsset(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByAsset: %w", err)
	}

	return out, nil
}

// CalculateCurrentUserRewards returns what claiming every reward of req.Asset would pay req.User now.
func (r *RewardsControllerReader) CalculateCurrentUserRewards(ctx context.Context, opts *bind.CallOptions, req *UserAssetRequest) ([]RewardAmount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserRewards: %w", err)
	}

	calldata, err := EncodeCalculateCurrentUserRewards(req.Asset, req.User)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserRewards: %w", MapRevertError(err))
	}

	out, err := DecodeCalculateCurrentUserRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserRewards: %w", err)
	}

	return out, nil
}

// GetUserDataByReward returns req.User's stored index and accrued amount of req.Reward on req.Asset.
func (r *RewardsControllerReader) GetUserDataByReward(ctx context.Context, opts *bind.CallOptions, req *UserRewardRequest) (*UserData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByReward: %w", err)
	}

	calldata, err := EncodeGetUserDataByReward(req.Asset, req.Reward, req.User)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByReward: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByReward: %w", MapRevertError(err))
	}

	out, err := DecodeGetUserDataByReward(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: getUserDataByReward: %w", err)
	}

	return out, nil
}

// CalculateCurrentUserReward returns what claiming req.Reward of req.Asset would pay req.User now.
func (r *RewardsControllerReader) CalculateCurrentUserReward(ctx context.Context, opts *bind.CallOptions, req *UserRewardRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserReward: %w", err)
	}

	calldata, err := EncodeCalculateCurrentUserReward(req.Asset, req.Reward, req.User)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserReward: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserReward: %w", MapRevertError(err))
	}

	out, err := DecodeCalculateCurrentUserReward(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: calculateCurrentUserReward: %w", err)
	}

	return out, nil
}

// IsClaimerAuthorized reports whether req.Claimer may claim req.User's rewards.
func (r *RewardsControllerReader) IsClaimerAuthorized(ctx context.Context, opts *bind.CallOptions, req *IsClaimerAuthorizedRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("umbrella: isClaimerAuthorized: %w", err)
	}

	calldata, err := EncodeIsClaimerAuthorized(req.User, req.Claimer)
	if err != nil {
		return false, fmt.Errorf("umbrella: isClaimerAuthorized: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("umbrella: isClaimerAuthorized: %w", MapRevertError(err))
	}

	out, err := DecodeIsClaimerAuthorized(data)
	if err != nil {
		return false, fmt.Errorf("umbrella: isClaimerAuthorized: %w", err)
	}

	return out, nil
}

// Nonces returns the nonce req.Owner's next claim permit must carry.
func (r *RewardsControllerReader) Nonces(ctx context.Context, opts *bind.CallOptions, req *RewardsNoncesRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: nonces: %w", err)
	}

	calldata, err := EncodeRewardsNonces(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("umbrella: nonces: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: nonces: %w", MapRevertError(err))
	}

	out, err := DecodeRewardsNonces(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: nonces: %w", err)
	}

	return out, nil
}

// CallSetClaimer simulates SetClaimer, which returns nothing, so a nil error means it would succeed.
func (r *RewardsControllerReader) CallSetClaimer(ctx context.Context, opts *bind.CallOptions, req *SetClaimerRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("umbrella: callSetClaimer: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("umbrella: callSetClaimer: %w: opts.From is unset, and the claimer would be set for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("umbrella: callSetClaimer: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeSetClaimer(req.Claimer, req.Flag)
	if err != nil {
		return fmt.Errorf("umbrella: callSetClaimer: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("umbrella: callSetClaimer: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimAllRewards simulates ClaimAllRewards and returns what it would pay.
func (r *RewardsControllerReader) CallClaimAllRewards(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsRequest) ([]RewardAmount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewards: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimAllRewards: %w: opts.From is unset, and the zero address has no rewards to claim", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimAllRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewards(req.Asset, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewards: %w", MapRevertError(err))
	}

	out, err := DecodeClaimAllRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewards: %w", err)
	}

	return out, nil
}

// CallClaimAllRewardsOnBehalf simulates ClaimAllRewardsOnBehalf and returns what it would pay.
func (r *RewardsControllerReader) CallClaimAllRewardsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsOnBehalfRequest) ([]RewardAmount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsOnBehalf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsOnBehalf: %w: opts.From is unset, and the claimer check would run against the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsOnBehalf(req.Asset, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsOnBehalf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsOnBehalf: %w", MapRevertError(err))
	}

	out, err := DecodeClaimAllRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsOnBehalf: %w", err)
	}

	return out, nil
}

// CallClaimAllRewardsPermit simulates ClaimAllRewardsPermit and returns what it would pay.
func (r *RewardsControllerReader) CallClaimAllRewardsPermit(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsPermitRequest) ([]RewardAmount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsPermit: %w: opts.From is unset, and the signature names the sender as caller", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsPermit(req.Asset, req.User, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsPermit: %w", MapRevertError(err))
	}

	out, err := DecodeClaimAllRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsPermit: %w", err)
	}

	return out, nil
}

// CallClaimSelectedRewards simulates ClaimSelectedRewards and returns the amount it would pay of each reward.
func (r *RewardsControllerReader) CallClaimSelectedRewards(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewards: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewards: %w: opts.From is unset, and the zero address has no rewards to claim", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewards: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewards(req.Asset, req.Rewards, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewards: %w", MapRevertError(err))
	}

	out, err := DecodeClaimSelectedRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewards: %w", err)
	}

	return out, nil
}

// CallClaimSelectedRewardsOnBehalf simulates ClaimSelectedRewardsOnBehalf and returns the amount it would pay of each reward.
func (r *RewardsControllerReader) CallClaimSelectedRewardsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsOnBehalfRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsOnBehalf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsOnBehalf: %w: opts.From is unset, and the claimer check would run against the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsOnBehalf(req.Asset, req.Rewards, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsOnBehalf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsOnBehalf: %w", MapRevertError(err))
	}

	out, err := DecodeClaimSelectedRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsOnBehalf: %w", err)
	}

	return out, nil
}

// CallClaimSelectedRewardsPermit simulates ClaimSelectedRewardsPermit and returns the amount it would pay of each reward.
func (r *RewardsControllerReader) CallClaimSelectedRewardsPermit(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsPermitRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsPermit: %w: opts.From is unset, and the signature names the sender as caller", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsPermit(req.Asset, req.Rewards, req.User, req.Receiver, req.Deadline, req.Signature)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsPermit: %w", MapRevertError(err))
	}

	out, err := DecodeClaimSelectedRewards(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsPermit: %w", err)
	}

	return out, nil
}

// CallClaimAllRewardsForAssets simulates ClaimAllRewardsForAssets and returns what it would pay per asset.
func (r *RewardsControllerReader) CallClaimAllRewardsForAssets(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsForAssetsRequest) ([][]RewardAmount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssets: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssets: %w: opts.From is unset, and the zero address has no rewards to claim", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssets: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsForAssets(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssets: %w", MapRevertError(err))
	}

	out, err := DecodeClaimAllRewardsForAssets(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssets: %w", err)
	}

	return out, nil
}

// CallClaimAllRewardsForAssetsOnBehalf simulates ClaimAllRewardsForAssetsOnBehalf and returns what it would pay per asset.
func (r *RewardsControllerReader) CallClaimAllRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimAllRewardsForAssetsOnBehalfRequest) ([][]RewardAmount, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssetsOnBehalf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssetsOnBehalf: %w: opts.From is unset, and the claimer check would run against the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssetsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimAllRewardsForAssetsOnBehalf(req.Assets, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssetsOnBehalf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssetsOnBehalf: %w", MapRevertError(err))
	}

	out, err := DecodeClaimAllRewardsForAssets(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimAllRewardsForAssetsOnBehalf: %w", err)
	}

	return out, nil
}

// CallClaimSelectedRewardsForAssets simulates ClaimSelectedRewardsForAssets and returns the amounts it would pay per asset.
func (r *RewardsControllerReader) CallClaimSelectedRewardsForAssets(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsForAssetsRequest) ([][]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssets: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssets: %w: opts.From is unset, and the zero address has no rewards to claim", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssets: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsForAssets(req.Assets, req.Rewards, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssets: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssets: %w", MapRevertError(err))
	}

	out, err := DecodeClaimSelectedRewardsForAssets(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssets: %w", err)
	}

	return out, nil
}

// CallClaimSelectedRewardsForAssetsOnBehalf simulates ClaimSelectedRewardsForAssetsOnBehalf and returns the amounts it would pay per asset.
func (r *RewardsControllerReader) CallClaimSelectedRewardsForAssetsOnBehalf(ctx context.Context, opts *bind.CallOptions, req *ClaimSelectedRewardsForAssetsOnBehalfRequest) ([][]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssetsOnBehalf: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssetsOnBehalf: %w: opts.From is unset, and the claimer check would run against the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssetsOnBehalf: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimSelectedRewardsForAssetsOnBehalf(req.Assets, req.Rewards, req.User, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssetsOnBehalf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssetsOnBehalf: %w", MapRevertError(err))
	}

	out, err := DecodeClaimSelectedRewardsForAssets(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: callClaimSelectedRewardsForAssetsOnBehalf: %w", err)
	}

	return out, nil
}
