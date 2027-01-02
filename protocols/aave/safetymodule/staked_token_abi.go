package safetymodule

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from StakedTokenV2, StakedTokenV3 and AaveDistributionManager.
var (
	stakedTokenFn               = abi.NewFunction("STAKED_TOKEN", nil, abi.NewTypes(abi.Address))
	rewardTokenFn               = abi.NewFunction("REWARD_TOKEN", nil, abi.NewTypes(abi.Address))
	rewardsVaultFn              = abi.NewFunction("REWARDS_VAULT", nil, abi.NewTypes(abi.Address))
	unstakeWindowFn             = abi.NewFunction("UNSTAKE_WINDOW", nil, abi.NewTypes(abi.Uint256))
	distributionEndFn           = abi.NewFunction("DISTRIBUTION_END", nil, abi.NewTypes(abi.Uint256))
	lowerBoundFn                = abi.NewFunction("LOWER_BOUND", nil, abi.NewTypes(abi.Uint256))
	getCooldownSecondsFn        = abi.NewFunction("getCooldownSeconds", nil, abi.NewTypes(abi.Uint256))
	getExchangeRateFn           = abi.NewFunction("getExchangeRate", nil, abi.NewTypes(abi.Uint216))
	getMaxSlashablePercentageFn = abi.NewFunction("getMaxSlashablePercentage", nil, abi.NewTypes(abi.Uint256))
	inPostSlashingPeriodFn      = abi.NewFunction("inPostSlashingPeriod", nil, abi.NewTypes(abi.Bool))
	previewStakeFn              = abi.NewFunction("previewStake", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	previewRedeemFn             = abi.NewFunction("previewRedeem", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getTotalRewardsBalanceFn    = abi.NewFunction("getTotalRewardsBalance", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	stakerRewardsToClaimFn      = abi.NewFunction("stakerRewardsToClaim", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	stakersCooldownsFn          = abi.NewFunction("stakersCooldowns", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint40, abi.Uint216))
	assetsFn                    = abi.NewFunction("assets", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint256))
	getUserAssetDataFn          = abi.NewFunction("getUserAssetData", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	noncesFn                    = abi.NewFunction("_nonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	stakeFn                     = abi.NewFunction("stake", abi.NewTypes(abi.Address, abi.Uint256), nil)
	stakeWithPermitFn           = abi.NewFunction("stakeWithPermit", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), nil)
	cooldownFn                  = abi.NewFunction("cooldown", nil, nil)
	redeemFn                    = abi.NewFunction("redeem", abi.NewTypes(abi.Address, abi.Uint256), nil)
	claimRewardsFn              = abi.NewFunction("claimRewards", abi.NewTypes(abi.Address, abi.Uint256), nil)
	claimRewardsAndRedeemFn     = abi.NewFunction("claimRewardsAndRedeem", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), nil)
)

// Event signatures from IStakedTokenV2 and IStakedTokenV3.
var (
	stakedEvent = abi.NewEvent("Staked", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	redeemEvent = abi.NewEvent("Redeem", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	cooldownEvent = abi.NewEvent("Cooldown", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	rewardsAccruedEvent = abi.NewEvent("RewardsAccrued", []abi.EventParam{
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	rewardsClaimedEvent = abi.NewEvent("RewardsClaimed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	slashedEvent = abi.NewEvent("Slashed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	exchangeRateChangedEvent = abi.NewEvent("ExchangeRateChanged", []abi.EventParam{
		{Type: abi.Uint216},
	}, false)
	cooldownSecondsChangedEvent = abi.NewEvent("CooldownSecondsChanged", []abi.EventParam{
		{Type: abi.Uint256},
	}, false)
)

// EncodeStakedToken returns the calldata for STAKED_TOKEN().
func EncodeStakedToken() []byte {
	return stakedTokenFn.SelectorBytes()
}

// DecodeStakedToken decodes the return data of STAKED_TOKEN, the token Stake pulls and Redeem pays.
func DecodeStakedToken(data []byte) (*types.Address, error) {
	out, err := stakedTokenFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeStakedToken: %w", err)
	}
	return out, nil
}

// EncodeRewardToken returns the calldata for REWARD_TOKEN().
func EncodeRewardToken() []byte {
	return rewardTokenFn.SelectorBytes()
}

// DecodeRewardToken decodes the return data of REWARD_TOKEN, the token ClaimRewards pays.
func DecodeRewardToken(data []byte) (*types.Address, error) {
	out, err := rewardTokenFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeRewardToken: %w", err)
	}
	return out, nil
}

// EncodeRewardsVault returns the calldata for REWARDS_VAULT().
func EncodeRewardsVault() []byte {
	return rewardsVaultFn.SelectorBytes()
}

// DecodeRewardsVault decodes the return data of REWARDS_VAULT, the account claims are paid from.
func DecodeRewardsVault(data []byte) (*types.Address, error) {
	out, err := rewardsVaultFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeRewardsVault: %w", err)
	}
	return out, nil
}

// EncodeUnstakeWindow returns the calldata for UNSTAKE_WINDOW().
func EncodeUnstakeWindow() []byte {
	return unstakeWindowFn.SelectorBytes()
}

// DecodeUnstakeWindow decodes the return data of UNSTAKE_WINDOW, the seconds Redeem stays open after the cooldown ends.
func DecodeUnstakeWindow(data []byte) (*big.Int, error) {
	out, err := unstakeWindowFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeUnstakeWindow: %w", err)
	}
	return out, nil
}

// EncodeDistributionEnd returns the calldata for DISTRIBUTION_END().
func EncodeDistributionEnd() []byte {
	return distributionEndFn.SelectorBytes()
}

// DecodeDistributionEnd decodes the return data of DISTRIBUTION_END, the Unix time rewards stop accruing.
func DecodeDistributionEnd(data []byte) (*big.Int, error) {
	out, err := distributionEndFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeDistributionEnd: %w", err)
	}
	return out, nil
}

// EncodeLowerBound returns the calldata for LOWER_BOUND().
func EncodeLowerBound() []byte {
	return lowerBoundFn.SelectorBytes()
}

// DecodeLowerBound decodes the return data of LOWER_BOUND, the one whole staked token a slash must leave behind.
func DecodeLowerBound(data []byte) (*big.Int, error) {
	out, err := lowerBoundFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeLowerBound: %w", err)
	}
	return out, nil
}

// EncodeGetCooldownSeconds returns the calldata for getCooldownSeconds().
func EncodeGetCooldownSeconds() []byte {
	return getCooldownSecondsFn.SelectorBytes()
}

// DecodeGetCooldownSeconds decodes the return data of getCooldownSeconds, the wait between Cooldown and Redeem.
func DecodeGetCooldownSeconds(data []byte) (*big.Int, error) {
	out, err := getCooldownSecondsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeGetCooldownSeconds: %w", err)
	}
	return out, nil
}

// EncodeGetExchangeRate returns the calldata for getExchangeRate().
func EncodeGetExchangeRate() []byte {
	return getExchangeRateFn.SelectorBytes()
}

// DecodeGetExchangeRate decodes the return data of getExchangeRate, the shares per 1e18 staked token, 1e18 until a slash.
func DecodeGetExchangeRate(data []byte) (*big.Int, error) {
	out, err := getExchangeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeGetExchangeRate: %w", err)
	}
	return out, nil
}

// EncodeGetMaxSlashablePercentage returns the calldata for getMaxSlashablePercentage().
func EncodeGetMaxSlashablePercentage() []byte {
	return getMaxSlashablePercentageFn.SelectorBytes()
}

// DecodeGetMaxSlashablePercentage decodes the return data of getMaxSlashablePercentage, in basis points.
func DecodeGetMaxSlashablePercentage(data []byte) (*big.Int, error) {
	out, err := getMaxSlashablePercentageFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeGetMaxSlashablePercentage: %w", err)
	}
	return out, nil
}

// EncodeInPostSlashingPeriod returns the calldata for inPostSlashingPeriod().
func EncodeInPostSlashingPeriod() []byte {
	return inPostSlashingPeriodFn.SelectorBytes()
}

// DecodeInPostSlashingPeriod decodes the return data of inPostSlashingPeriod, true while Stake is closed and Redeem skips the cooldown.
func DecodeInPostSlashingPeriod(data []byte) (bool, error) {
	out, err := inPostSlashingPeriodFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("safetymodule: decodeInPostSlashingPeriod: %w", err)
	}
	return out, nil
}

// EncodePreviewStake returns the calldata for previewStake(assets).
func EncodePreviewStake(assets *big.Int) ([]byte, error) {
	data, err := previewStakeFn.EncodeCall(assets)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodePreviewStake: %w", err)
	}
	return data, nil
}

// DecodePreviewStake decodes the return data of previewStake, the shares assets would mint.
func DecodePreviewStake(data []byte) (*big.Int, error) {
	out, err := previewStakeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodePreviewStake: %w", err)
	}
	return out, nil
}

// EncodePreviewRedeem returns the calldata for previewRedeem(shares).
func EncodePreviewRedeem(shares *big.Int) ([]byte, error) {
	data, err := previewRedeemFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodePreviewRedeem: %w", err)
	}
	return data, nil
}

// DecodePreviewRedeem decodes the return data of previewRedeem, the staked token shares would pay.
func DecodePreviewRedeem(data []byte) (*big.Int, error) {
	out, err := previewRedeemFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodePreviewRedeem: %w", err)
	}
	return out, nil
}

// EncodeGetTotalRewardsBalance returns the calldata for getTotalRewardsBalance(staker).
func EncodeGetTotalRewardsBalance(staker *types.Address) ([]byte, error) {
	data, err := getTotalRewardsBalanceFn.EncodeCall(staker)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeGetTotalRewardsBalance: %w", err)
	}
	return data, nil
}

// DecodeGetTotalRewardsBalance decodes the return data of getTotalRewardsBalance, stored plus accrued rewards.
func DecodeGetTotalRewardsBalance(data []byte) (*big.Int, error) {
	out, err := getTotalRewardsBalanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeGetTotalRewardsBalance: %w", err)
	}
	return out, nil
}

// EncodeStakerRewardsToClaim returns the calldata for stakerRewardsToClaim(staker).
func EncodeStakerRewardsToClaim(staker *types.Address) ([]byte, error) {
	data, err := stakerRewardsToClaimFn.EncodeCall(staker)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeStakerRewardsToClaim: %w", err)
	}
	return data, nil
}

// DecodeStakerRewardsToClaim decodes the return data of stakerRewardsToClaim, the rewards stored at the staker's last balance change.
func DecodeStakerRewardsToClaim(data []byte) (*big.Int, error) {
	out, err := stakerRewardsToClaimFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeStakerRewardsToClaim: %w", err)
	}
	return out, nil
}

// EncodeStakersCooldowns returns the calldata for stakersCooldowns(staker).
func EncodeStakersCooldowns(staker *types.Address) ([]byte, error) {
	data, err := stakersCooldownsFn.EncodeCall(staker)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeStakersCooldowns: %w", err)
	}
	return data, nil
}

// DecodeStakersCooldowns decodes the return data of stakersCooldowns into a CooldownSnapshot.
func DecodeStakersCooldowns(data []byte) (*CooldownSnapshot, error) {
	vals, err := stakersCooldownsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeStakersCooldowns: %w", err)
	}
	timestamp, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("safetymodule: decodeStakersCooldowns: unexpected decoded type for timestamp: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("safetymodule: decodeStakersCooldowns: unexpected decoded type for amount: %T", vals[1])
	}
	return NewCooldownSnapshot(timestamp, amount), nil
}

// EncodeAssets returns the calldata for assets(asset).
func EncodeAssets(asset *types.Address) ([]byte, error) {
	data, err := assetsFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeAssets: %w", err)
	}
	return data, nil
}

// DecodeAssets decodes the return data of assets into an AssetData.
func DecodeAssets(data []byte) (*AssetData, error) {
	vals, err := assetsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeAssets: %w", err)
	}
	emissionPerSecond, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("safetymodule: decodeAssets: unexpected decoded type for emissionPerSecond: %T", vals[0])
	}
	lastUpdateTimestamp, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("safetymodule: decodeAssets: unexpected decoded type for lastUpdateTimestamp: %T", vals[1])
	}
	index, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("safetymodule: decodeAssets: unexpected decoded type for index: %T", vals[2])
	}
	return NewAssetData(emissionPerSecond, lastUpdateTimestamp, index), nil
}

// EncodeGetUserAssetData returns the calldata for getUserAssetData(user, asset).
func EncodeGetUserAssetData(user, asset *types.Address) ([]byte, error) {
	data, err := getUserAssetDataFn.EncodeCall(user, asset)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeGetUserAssetData: %w", err)
	}
	return data, nil
}

// DecodeGetUserAssetData decodes the return data of getUserAssetData, the user's reward index at their last update.
func DecodeGetUserAssetData(data []byte) (*big.Int, error) {
	out, err := getUserAssetDataFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeGetUserAssetData: %w", err)
	}
	return out, nil
}

// EncodeNonces returns the calldata for _nonces(owner), the permit nonce getter stkAAVE and AAVE expose instead of nonces.
func EncodeNonces(owner *types.Address) ([]byte, error) {
	data, err := noncesFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeNonces: %w", err)
	}
	return data, nil
}

// DecodeNonces decodes the return data of _nonces.
func DecodeNonces(data []byte) (*big.Int, error) {
	out, err := noncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeNonces: %w", err)
	}
	return out, nil
}

// EncodeStake returns the calldata for stake(to, amount).
func EncodeStake(to *types.Address, amount *big.Int) ([]byte, error) {
	data, err := stakeFn.EncodeCall(to, amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeStake: %w", err)
	}
	return data, nil
}

// EncodeStakeWithPermit returns the calldata for stakeWithPermit(amount, deadline, v, r, s).
func EncodeStakeWithPermit(amount, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("safetymodule: encodeStakeWithPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := stakeWithPermitFn.EncodeCall(amount, deadline, sig.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeStakeWithPermit: %w", err)
	}
	return data, nil
}

// EncodeCooldown returns the calldata for cooldown().
func EncodeCooldown() []byte {
	return cooldownFn.SelectorBytes()
}

// EncodeRedeem returns the calldata for redeem(to, amount).
func EncodeRedeem(to *types.Address, amount *big.Int) ([]byte, error) {
	data, err := redeemFn.EncodeCall(to, amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeRedeem: %w", err)
	}
	return data, nil
}

// EncodeClaimRewards returns the calldata for claimRewards(to, amount).
func EncodeClaimRewards(to *types.Address, amount *big.Int) ([]byte, error) {
	data, err := claimRewardsFn.EncodeCall(to, amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeClaimRewards: %w", err)
	}
	return data, nil
}

// EncodeClaimRewardsAndRedeem returns the calldata for claimRewardsAndRedeem(to, claimAmount, redeemAmount).
func EncodeClaimRewardsAndRedeem(to *types.Address, claimAmount, redeemAmount *big.Int) ([]byte, error) {
	data, err := claimRewardsAndRedeemFn.EncodeCall(to, claimAmount, redeemAmount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeClaimRewardsAndRedeem: %w", err)
	}
	return data, nil
}
