package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var (
	assetDataTuple  = abi.Tuple(abi.Uint256, abi.Uint256)
	rewardDataTuple = abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Uint256)
	userDataTuple   = abi.Tuple(abi.Uint256, abi.Uint256)
	signatureTuple  = abi.Tuple(abi.Uint8, abi.Bytes32, abi.Bytes32)
	rewardsList     = abi.Slice(abi.Address)
	amountsList     = abi.Slice(abi.Uint256)
)

// Function signatures from Umbrella's IRewardsController that users call, admin configuration left out.
var (
	maxRewardsLengthFn                      = abi.NewFunction("MAX_REWARDS_LENGTH", nil, abi.NewTypes(abi.Uint256))
	getAllAssetsFn                          = abi.NewFunction("getAllAssets", nil, abi.NewTypes(rewardsList))
	getAllRewardsFn                         = abi.NewFunction("getAllRewards", abi.NewTypes(abi.Address), abi.NewTypes(rewardsList))
	getAssetDataFn                          = abi.NewFunction("getAssetData", abi.NewTypes(abi.Address), abi.NewTypes(assetDataTuple))
	getRewardDataFn                         = abi.NewFunction("getRewardData", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(rewardDataTuple))
	getAssetAndRewardsDataFn                = abi.NewFunction("getAssetAndRewardsData", abi.NewTypes(abi.Address), abi.NewTypes(assetDataTuple, abi.Slice(rewardDataTuple)))
	getEmissionDataFn                       = abi.NewFunction("getEmissionData", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)))
	getUserDataByAssetFn                    = abi.NewFunction("getUserDataByAsset", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(rewardsList, abi.Slice(userDataTuple)))
	getUserDataByRewardFn                   = abi.NewFunction("getUserDataByReward", abi.NewTypes(abi.Address, abi.Address, abi.Address), abi.NewTypes(userDataTuple))
	calculateCurrentEmissionFn              = abi.NewFunction("calculateCurrentEmission", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	calculateCurrentEmissionScaledFn        = abi.NewFunction("calculateCurrentEmissionScaled", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	calculateRewardIndexFn                  = abi.NewFunction("calculateRewardIndex", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	calculateCurrentUserRewardFn            = abi.NewFunction("calculateCurrentUserReward", abi.NewTypes(abi.Address, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	calculateCurrentUserRewardsFn           = abi.NewFunction("calculateCurrentUserRewards", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(rewardsList, amountsList))
	isClaimerAuthorizedFn                   = abi.NewFunction("isClaimerAuthorized", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
	rewardsNoncesFn                         = abi.NewFunction("nonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	setClaimerFn                            = abi.NewFunction("setClaimer", abi.NewTypes(abi.Address, abi.Bool), nil)
	claimAllRewardsFn                       = abi.NewFunction("claimAllRewards", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(rewardsList, amountsList))
	claimAllRewardsOnBehalfFn               = abi.NewFunction("claimAllRewardsOnBehalf", abi.NewTypes(abi.Address, abi.Address, abi.Address), abi.NewTypes(rewardsList, amountsList))
	claimAllRewardsPermitFn                 = abi.NewFunction("claimAllRewardsPermit", abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Uint256, signatureTuple), abi.NewTypes(rewardsList, amountsList))
	claimSelectedRewardsFn                  = abi.NewFunction("claimSelectedRewards", abi.NewTypes(abi.Address, rewardsList, abi.Address), abi.NewTypes(amountsList))
	claimSelectedRewardsOnBehalfFn          = abi.NewFunction("claimSelectedRewardsOnBehalf", abi.NewTypes(abi.Address, rewardsList, abi.Address, abi.Address), abi.NewTypes(amountsList))
	claimSelectedRewardsPermitFn            = abi.NewFunction("claimSelectedRewardsPermit", abi.NewTypes(abi.Address, rewardsList, abi.Address, abi.Address, abi.Uint256, signatureTuple), abi.NewTypes(amountsList))
	claimAllRewardsForAssetsFn              = abi.NewFunction("claimAllRewards", abi.NewTypes(rewardsList, abi.Address), abi.NewTypes(abi.Slice(rewardsList), abi.Slice(amountsList)))
	claimAllRewardsForAssetsOnBehalfFn      = abi.NewFunction("claimAllRewardsOnBehalf", abi.NewTypes(rewardsList, abi.Address, abi.Address), abi.NewTypes(abi.Slice(rewardsList), abi.Slice(amountsList)))
	claimSelectedRewardsForAssetsFn         = abi.NewFunction("claimSelectedRewards", abi.NewTypes(rewardsList, abi.Slice(rewardsList), abi.Address), abi.NewTypes(abi.Slice(amountsList)))
	claimSelectedRewardsForAssetsOnBehalfFn = abi.NewFunction("claimSelectedRewardsOnBehalf", abi.NewTypes(rewardsList, abi.Slice(rewardsList), abi.Address, abi.Address), abi.NewTypes(abi.Slice(amountsList)))
)

// EncodeMaxRewardsLength returns the calldata for MAX_REWARDS_LENGTH().
func EncodeMaxRewardsLength() []byte {
	return maxRewardsLengthFn.SelectorBytes()
}

// DecodeMaxRewardsLength decodes the return data of MAX_REWARDS_LENGTH, the most rewards one asset can carry.
func DecodeMaxRewardsLength(data []byte) (*big.Int, error) {
	out, err := maxRewardsLengthFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeMaxRewardsLength: %w", err)
	}
	return out, nil
}

// EncodeGetAllAssets returns the calldata for getAllAssets().
func EncodeGetAllAssets() []byte {
	return getAllAssetsFn.SelectorBytes()
}

// DecodeGetAllAssets decodes the return data of getAllAssets, the stake tokens the controller tracks.
func DecodeGetAllAssets(data []byte) ([]types.Address, error) {
	elems, err := getAllAssetsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAllAssets: %w", err)
	}
	out, err := decodeAddresses(elems)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAllAssets: %w", err)
	}
	return out, nil
}

// EncodeGetAllRewards returns the calldata for getAllRewards(asset).
func EncodeGetAllRewards(asset *types.Address) ([]byte, error) {
	data, err := getAllRewardsFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetAllRewards: %w", err)
	}
	return data, nil
}

// DecodeGetAllRewards decodes the return data of getAllRewards, the reward tokens asset pays.
func DecodeGetAllRewards(data []byte) ([]types.Address, error) {
	elems, err := getAllRewardsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAllRewards: %w", err)
	}
	out, err := decodeAddresses(elems)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAllRewards: %w", err)
	}
	return out, nil
}

// EncodeGetAssetData returns the calldata for getAssetData(asset).
func EncodeGetAssetData(asset *types.Address) ([]byte, error) {
	data, err := getAssetDataFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetAssetData: %w", err)
	}
	return data, nil
}

// DecodeGetAssetData decodes the return data of getAssetData into an AssetData.
func DecodeGetAssetData(data []byte) (*AssetData, error) {
	vals, err := getAssetDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAssetData: %w", err)
	}
	out, err := decodeAssetData(vals)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAssetData: %w", err)
	}
	return out, nil
}

// EncodeGetRewardData returns the calldata for getRewardData(asset, reward).
func EncodeGetRewardData(asset, reward *types.Address) ([]byte, error) {
	data, err := getRewardDataFn.EncodeCall(asset, reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetRewardData: %w", err)
	}
	return data, nil
}

// DecodeGetRewardData decodes the return data of getRewardData into a RewardData.
func DecodeGetRewardData(data []byte) (*RewardData, error) {
	vals, err := getRewardDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetRewardData: %w", err)
	}
	out, err := decodeRewardData(vals)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetRewardData: %w", err)
	}
	return out, nil
}

// EncodeGetAssetAndRewardsData returns the calldata for getAssetAndRewardsData(asset).
func EncodeGetAssetAndRewardsData(asset *types.Address) ([]byte, error) {
	data, err := getAssetAndRewardsDataFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetAssetAndRewardsData: %w", err)
	}
	return data, nil
}

// DecodeGetAssetAndRewardsData decodes the return data of getAssetAndRewardsData into an AssetAndRewardsData.
func DecodeGetAssetAndRewardsData(data []byte) (*AssetAndRewardsData, error) {
	vals, err := getAssetAndRewardsDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: %d return values, not 2", len(vals))
	}
	fields, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: unexpected decoded type for asset: %T", vals[0])
	}
	asset, err := decodeAssetData(fields)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: asset: %w", err)
	}
	elems, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: unexpected decoded type for rewards: %T", vals[1])
	}
	rewards := make([]RewardData, len(elems))
	for i, e := range elems {
		f, ok := e.([]any)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: rewards[%d]: unexpected decoded type: %T", i, e)
		}
		reward, err := decodeRewardData(f)
		if err != nil {
			return nil, fmt.Errorf("umbrella: decodeGetAssetAndRewardsData: rewards[%d]: %w", i, err)
		}
		rewards[i] = *reward
	}
	return NewAssetAndRewardsData(asset, rewards), nil
}

// EncodeGetEmissionData returns the calldata for getEmissionData(asset, reward).
func EncodeGetEmissionData(asset, reward *types.Address) ([]byte, error) {
	data, err := getEmissionDataFn.EncodeCall(asset, reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetEmissionData: %w", err)
	}
	return data, nil
}

// DecodeGetEmissionData decodes the return data of getEmissionData into an EmissionData.
func DecodeGetEmissionData(data []byte) (*EmissionData, error) {
	vals, err := getEmissionDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetEmissionData: %w", err)
	}
	if len(vals) != 4 {
		return nil, fmt.Errorf("umbrella: decodeGetEmissionData: %d fields, not 4", len(vals))
	}
	targetLiquidity, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetEmissionData: unexpected decoded type for targetLiquidity: %T", vals[0])
	}
	targetLiquidityExcess, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetEmissionData: unexpected decoded type for targetLiquidityExcess: %T", vals[1])
	}
	maxEmission, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetEmissionData: unexpected decoded type for maxEmission: %T", vals[2])
	}
	flatEmission, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetEmissionData: unexpected decoded type for flatEmission: %T", vals[3])
	}
	return NewEmissionData(targetLiquidity, targetLiquidityExcess, maxEmission, flatEmission), nil
}

// EncodeGetUserDataByAsset returns the calldata for getUserDataByAsset(asset, user).
func EncodeGetUserDataByAsset(asset, user *types.Address) ([]byte, error) {
	data, err := getUserDataByAssetFn.EncodeCall(asset, user)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetUserDataByAsset: %w", err)
	}
	return data, nil
}

// DecodeGetUserDataByAsset decodes the return data of getUserDataByAsset, one UserRewardData per reward of the asset.
func DecodeGetUserDataByAsset(data []byte) ([]UserRewardData, error) {
	vals, err := getUserDataByAssetFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: %d return values, not 2", len(vals))
	}
	rewardElems, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: unexpected decoded type for rewards: %T", vals[0])
	}
	dataElems, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: unexpected decoded type for userData: %T", vals[1])
	}
	if len(rewardElems) != len(dataElems) {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: %d rewards, but %d user data entries", len(rewardElems), len(dataElems))
	}
	out := make([]UserRewardData, len(rewardElems))
	for i := range rewardElems {
		reward, ok := rewardElems[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: rewards[%d]: unexpected decoded type: %T", i, rewardElems[i])
		}
		f, ok := dataElems[i].([]any)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: userData[%d]: unexpected decoded type: %T", i, dataElems[i])
		}
		user, err := decodeUserData(f)
		if err != nil {
			return nil, fmt.Errorf("umbrella: decodeGetUserDataByAsset: userData[%d]: %w", i, err)
		}
		out[i] = *NewUserRewardData(reward, user.Index, user.Accrued)
	}
	return out, nil
}

// EncodeGetUserDataByReward returns the calldata for getUserDataByReward(asset, reward, user).
func EncodeGetUserDataByReward(asset, reward, user *types.Address) ([]byte, error) {
	data, err := getUserDataByRewardFn.EncodeCall(asset, reward, user)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetUserDataByReward: %w", err)
	}
	return data, nil
}

// DecodeGetUserDataByReward decodes the return data of getUserDataByReward into a UserData.
func DecodeGetUserDataByReward(data []byte) (*UserData, error) {
	vals, err := getUserDataByRewardFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByReward: %w", err)
	}
	out, err := decodeUserData(vals)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetUserDataByReward: %w", err)
	}
	return out, nil
}

// EncodeCalculateCurrentEmission returns the calldata for calculateCurrentEmission(asset, reward).
func EncodeCalculateCurrentEmission(asset, reward *types.Address) ([]byte, error) {
	data, err := calculateCurrentEmissionFn.EncodeCall(asset, reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCalculateCurrentEmission: %w", err)
	}
	return data, nil
}

// DecodeCalculateCurrentEmission decodes the return data of calculateCurrentEmission, the reward paid per second now.
func DecodeCalculateCurrentEmission(data []byte) (*big.Int, error) {
	out, err := calculateCurrentEmissionFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeCalculateCurrentEmission: %w", err)
	}
	return out, nil
}

// EncodeCalculateCurrentEmissionScaled returns the calldata for calculateCurrentEmissionScaled(asset, reward).
func EncodeCalculateCurrentEmissionScaled(asset, reward *types.Address) ([]byte, error) {
	data, err := calculateCurrentEmissionScaledFn.EncodeCall(asset, reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCalculateCurrentEmissionScaled: %w", err)
	}
	return data, nil
}

// DecodeCalculateCurrentEmissionScaled decodes the return data of calculateCurrentEmissionScaled, the emission per second scaled by the reward's decimals.
func DecodeCalculateCurrentEmissionScaled(data []byte) (*big.Int, error) {
	out, err := calculateCurrentEmissionScaledFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeCalculateCurrentEmissionScaled: %w", err)
	}
	return out, nil
}

// EncodeCalculateRewardIndex returns the calldata for calculateRewardIndex(asset, reward).
func EncodeCalculateRewardIndex(asset, reward *types.Address) ([]byte, error) {
	data, err := calculateRewardIndexFn.EncodeCall(asset, reward)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCalculateRewardIndex: %w", err)
	}
	return data, nil
}

// DecodeCalculateRewardIndex decodes the return data of calculateRewardIndex, the reward index as of now.
func DecodeCalculateRewardIndex(data []byte) (*big.Int, error) {
	out, err := calculateRewardIndexFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeCalculateRewardIndex: %w", err)
	}
	return out, nil
}

// EncodeCalculateCurrentUserReward returns the calldata for calculateCurrentUserReward(asset, reward, user).
func EncodeCalculateCurrentUserReward(asset, reward, user *types.Address) ([]byte, error) {
	data, err := calculateCurrentUserRewardFn.EncodeCall(asset, reward, user)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCalculateCurrentUserReward: %w", err)
	}
	return data, nil
}

// DecodeCalculateCurrentUserReward decodes the return data of calculateCurrentUserReward, the reward a claim would pay now.
func DecodeCalculateCurrentUserReward(data []byte) (*big.Int, error) {
	out, err := calculateCurrentUserRewardFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeCalculateCurrentUserReward: %w", err)
	}
	return out, nil
}

// EncodeCalculateCurrentUserRewards returns the calldata for calculateCurrentUserRewards(asset, user).
func EncodeCalculateCurrentUserRewards(asset, user *types.Address) ([]byte, error) {
	data, err := calculateCurrentUserRewardsFn.EncodeCall(asset, user)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCalculateCurrentUserRewards: %w", err)
	}
	return data, nil
}

// DecodeCalculateCurrentUserRewards decodes the return data of calculateCurrentUserRewards, what a claim of every reward would pay now.
func DecodeCalculateCurrentUserRewards(data []byte) ([]RewardAmount, error) {
	out, err := decodeRewardAmounts(calculateCurrentUserRewardsFn, data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeCalculateCurrentUserRewards: %w", err)
	}
	return out, nil
}

// EncodeIsClaimerAuthorized returns the calldata for isClaimerAuthorized(user, claimer).
func EncodeIsClaimerAuthorized(user, claimer *types.Address) ([]byte, error) {
	data, err := isClaimerAuthorizedFn.EncodeCall(user, claimer)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeIsClaimerAuthorized: %w", err)
	}
	return data, nil
}

// DecodeIsClaimerAuthorized decodes the return data of isClaimerAuthorized.
func DecodeIsClaimerAuthorized(data []byte) (bool, error) {
	out, err := isClaimerAuthorizedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("umbrella: decodeIsClaimerAuthorized: %w", err)
	}
	return out, nil
}

// EncodeRewardsNonces returns the calldata for the controller's nonces(owner).
func EncodeRewardsNonces(owner *types.Address) ([]byte, error) {
	data, err := rewardsNoncesFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeRewardsNonces: %w", err)
	}
	return data, nil
}

// DecodeRewardsNonces decodes the return data of the controller's nonces, the nonce the next claim permit must carry.
func DecodeRewardsNonces(data []byte) (*big.Int, error) {
	out, err := rewardsNoncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeRewardsNonces: %w", err)
	}
	return out, nil
}

// EncodeSetClaimer returns the calldata for setClaimer(claimer, flag).
func EncodeSetClaimer(claimer *types.Address, flag bool) ([]byte, error) {
	data, err := setClaimerFn.EncodeCall(claimer, flag)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeSetClaimer: %w", err)
	}
	return data, nil
}

// EncodeClaimAllRewards returns the calldata for claimAllRewards(asset, receiver).
func EncodeClaimAllRewards(asset, receiver *types.Address) ([]byte, error) {
	data, err := claimAllRewardsFn.EncodeCall(asset, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimAllRewards: %w", err)
	}
	return data, nil
}

// DecodeClaimAllRewards decodes the return data of claimAllRewards, claimAllRewardsOnBehalf or claimAllRewardsPermit for one asset.
func DecodeClaimAllRewards(data []byte) ([]RewardAmount, error) {
	out, err := decodeRewardAmounts(claimAllRewardsFn, data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeClaimAllRewards: %w", err)
	}
	return out, nil
}

// EncodeClaimAllRewardsOnBehalf returns the calldata for claimAllRewardsOnBehalf(asset, user, receiver).
func EncodeClaimAllRewardsOnBehalf(asset, user, receiver *types.Address) ([]byte, error) {
	data, err := claimAllRewardsOnBehalfFn.EncodeCall(asset, user, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimAllRewardsOnBehalf: %w", err)
	}
	return data, nil
}

// EncodeClaimAllRewardsPermit returns the calldata for claimAllRewardsPermit(asset, user, receiver, deadline, (v, r, s)).
func EncodeClaimAllRewardsPermit(asset, user, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeClaimAllRewardsPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := claimAllRewardsPermitFn.EncodeCall(asset, user, receiver, deadline, []any{sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimAllRewardsPermit: %w", err)
	}
	return data, nil
}

// EncodeClaimSelectedRewards returns the calldata for claimSelectedRewards(asset, rewards, receiver).
func EncodeClaimSelectedRewards(asset *types.Address, rewards []types.Address, receiver *types.Address) ([]byte, error) {
	data, err := claimSelectedRewardsFn.EncodeCall(asset, rewards, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimSelectedRewards: %w", err)
	}
	return data, nil
}

// DecodeClaimSelectedRewards decodes the return data of claimSelectedRewards, claimSelectedRewardsOnBehalf or claimSelectedRewardsPermit for one asset, one amount per requested reward.
func DecodeClaimSelectedRewards(data []byte) ([]*big.Int, error) {
	elems, err := claimSelectedRewardsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeClaimSelectedRewards: %w", err)
	}
	out, err := decodeAmounts(elems)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeClaimSelectedRewards: %w", err)
	}
	return out, nil
}

// EncodeClaimSelectedRewardsOnBehalf returns the calldata for claimSelectedRewardsOnBehalf(asset, rewards, user, receiver).
func EncodeClaimSelectedRewardsOnBehalf(asset *types.Address, rewards []types.Address, user, receiver *types.Address) ([]byte, error) {
	data, err := claimSelectedRewardsOnBehalfFn.EncodeCall(asset, rewards, user, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimSelectedRewardsOnBehalf: %w", err)
	}
	return data, nil
}

// EncodeClaimSelectedRewardsPermit returns the calldata for claimSelectedRewardsPermit(asset, rewards, user, receiver, deadline, (v, r, s)).
func EncodeClaimSelectedRewardsPermit(asset *types.Address, rewards []types.Address, user, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeClaimSelectedRewardsPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := claimSelectedRewardsPermitFn.EncodeCall(asset, rewards, user, receiver, deadline, []any{sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimSelectedRewardsPermit: %w", err)
	}
	return data, nil
}

// EncodeClaimAllRewardsForAssets returns the calldata for claimAllRewards(assets, receiver).
func EncodeClaimAllRewardsForAssets(assets []types.Address, receiver *types.Address) ([]byte, error) {
	data, err := claimAllRewardsForAssetsFn.EncodeCall(assets, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimAllRewardsForAssets: %w", err)
	}
	return data, nil
}

// DecodeClaimAllRewardsForAssets decodes the return data of claimAllRewards or claimAllRewardsOnBehalf over several assets, one list per asset.
func DecodeClaimAllRewardsForAssets(data []byte) ([][]RewardAmount, error) {
	vals, err := claimAllRewardsForAssetsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: %d return values, not 2", len(vals))
	}
	rewardLists, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: unexpected decoded type for rewards: %T", vals[0])
	}
	amountLists, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: unexpected decoded type for amounts: %T", vals[1])
	}
	if len(rewardLists) != len(amountLists) {
		return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: %d reward lists, but %d amount lists", len(rewardLists), len(amountLists))
	}
	out := make([][]RewardAmount, len(rewardLists))
	for i := range rewardLists {
		rewards, ok := rewardLists[i].([]any)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: rewards[%d]: unexpected decoded type: %T", i, rewardLists[i])
		}
		amounts, ok := amountLists[i].([]any)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: amounts[%d]: unexpected decoded type: %T", i, amountLists[i])
		}
		pairs, err := pairRewardAmounts(rewards, amounts)
		if err != nil {
			return nil, fmt.Errorf("umbrella: decodeClaimAllRewardsForAssets: assets[%d]: %w", i, err)
		}
		out[i] = pairs
	}
	return out, nil
}

// EncodeClaimAllRewardsForAssetsOnBehalf returns the calldata for claimAllRewardsOnBehalf(assets, user, receiver).
func EncodeClaimAllRewardsForAssetsOnBehalf(assets []types.Address, user, receiver *types.Address) ([]byte, error) {
	data, err := claimAllRewardsForAssetsOnBehalfFn.EncodeCall(assets, user, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimAllRewardsForAssetsOnBehalf: %w", err)
	}
	return data, nil
}

// EncodeClaimSelectedRewardsForAssets returns the calldata for claimSelectedRewards(assets, rewards, receiver).
func EncodeClaimSelectedRewardsForAssets(assets []types.Address, rewards [][]types.Address, receiver *types.Address) ([]byte, error) {
	data, err := claimSelectedRewardsForAssetsFn.EncodeCall(assets, rewards, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimSelectedRewardsForAssets: %w", err)
	}
	return data, nil
}

// DecodeClaimSelectedRewardsForAssets decodes the return data of claimSelectedRewards or claimSelectedRewardsOnBehalf over several assets, one amount list per asset.
func DecodeClaimSelectedRewardsForAssets(data []byte) ([][]*big.Int, error) {
	lists, err := claimSelectedRewardsForAssetsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeClaimSelectedRewardsForAssets: %w", err)
	}
	out := make([][]*big.Int, len(lists))
	for i, l := range lists {
		elems, ok := l.([]any)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeClaimSelectedRewardsForAssets: amounts[%d]: unexpected decoded type: %T", i, l)
		}
		amounts, err := decodeAmounts(elems)
		if err != nil {
			return nil, fmt.Errorf("umbrella: decodeClaimSelectedRewardsForAssets: amounts[%d]: %w", i, err)
		}
		out[i] = amounts
	}
	return out, nil
}

// EncodeClaimSelectedRewardsForAssetsOnBehalf returns the calldata for claimSelectedRewardsOnBehalf(assets, rewards, user, receiver).
func EncodeClaimSelectedRewardsForAssetsOnBehalf(assets []types.Address, rewards [][]types.Address, user, receiver *types.Address) ([]byte, error) {
	data, err := claimSelectedRewardsForAssetsOnBehalfFn.EncodeCall(assets, rewards, user, receiver)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeClaimSelectedRewardsForAssetsOnBehalf: %w", err)
	}
	return data, nil
}

func decodeAddresses(elems []any) ([]types.Address, error) {
	out := make([]types.Address, len(elems))
	for i, e := range elems {
		a, ok := e.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("[%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = *a
	}
	return out, nil
}

func decodeAmounts(elems []any) ([]*big.Int, error) {
	out := make([]*big.Int, len(elems))
	for i, e := range elems {
		n, ok := e.(*big.Int)
		if !ok {
			return nil, fmt.Errorf("[%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = n
	}
	return out, nil
}

func decodeRewardAmounts(fn *abi.Function, data []byte) ([]RewardAmount, error) {
	vals, err := fn.DecodeReturn(data)
	if err != nil {
		return nil, err
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("%d return values, not 2", len(vals))
	}
	rewards, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for rewards: %T", vals[0])
	}
	amounts, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for amounts: %T", vals[1])
	}
	return pairRewardAmounts(rewards, amounts)
}

func pairRewardAmounts(rewards, amounts []any) ([]RewardAmount, error) {
	if len(rewards) != len(amounts) {
		return nil, fmt.Errorf("%d rewards, but %d amounts", len(rewards), len(amounts))
	}
	out := make([]RewardAmount, len(rewards))
	for i := range rewards {
		reward, ok := rewards[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("rewards[%d]: unexpected decoded type: %T", i, rewards[i])
		}
		amount, ok := amounts[i].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("amounts[%d]: unexpected decoded type: %T", i, amounts[i])
		}
		out[i] = *NewRewardAmount(reward, amount)
	}
	return out, nil
}

func decodeAssetData(vals []any) (*AssetData, error) {
	if len(vals) != 2 {
		return nil, fmt.Errorf("%d fields, not 2", len(vals))
	}
	targetLiquidity, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for targetLiquidity: %T", vals[0])
	}
	lastUpdateTimestamp, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for lastUpdateTimestamp: %T", vals[1])
	}
	return NewAssetData(targetLiquidity, lastUpdateTimestamp), nil
}

func decodeRewardData(vals []any) (*RewardData, error) {
	if len(vals) != 4 {
		return nil, fmt.Errorf("%d fields, not 4", len(vals))
	}
	reward, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for addr: %T", vals[0])
	}
	index, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for index: %T", vals[1])
	}
	maxEmissionPerSecond, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for maxEmissionPerSecond: %T", vals[2])
	}
	distributionEnd, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for distributionEnd: %T", vals[3])
	}
	return NewRewardData(reward, index, maxEmissionPerSecond, distributionEnd), nil
}

func decodeUserData(vals []any) (*UserData, error) {
	if len(vals) != 2 {
		return nil, fmt.Errorf("%d fields, not 2", len(vals))
	}
	index, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for index: %T", vals[0])
	}
	accrued, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for accrued: %T", vals[1])
	}
	return NewUserData(index, accrued), nil
}
