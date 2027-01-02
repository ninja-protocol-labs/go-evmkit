package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from UmbrellaStakeToken beyond ERC-4626 and ERC-2612, shared with UmbrellaBatchHelper where noted.
var (
	getCooldownFn           = abi.NewFunction("getCooldown", nil, abi.NewTypes(abi.Uint256))
	getUnstakeWindowFn      = abi.NewFunction("getUnstakeWindow", nil, abi.NewTypes(abi.Uint256))
	minAssetsRemainingFn    = abi.NewFunction("MIN_ASSETS_REMAINING", nil, abi.NewTypes(abi.Uint256))
	getMaxSlashableAssetsFn = abi.NewFunction("getMaxSlashableAssets", nil, abi.NewTypes(abi.Uint256))
	latestAnswerFn          = abi.NewFunction("latestAnswer", nil, abi.NewTypes(abi.Int256))
	rewardsControllerFn     = abi.NewFunction("REWARDS_CONTROLLER", nil, abi.NewTypes(abi.Address))
	pausedFn                = abi.NewFunction("paused", nil, abi.NewTypes(abi.Bool))
	getStakerCooldownFn     = abi.NewFunction("getStakerCooldown", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.Uint192, abi.Uint32, abi.Uint32)))
	cooldownNoncesFn        = abi.NewFunction("cooldownNonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	isCooldownOperatorFn    = abi.NewFunction("isCooldownOperator", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
	cooldownFn              = abi.NewFunction("cooldown", nil, nil)
	cooldownOnBehalfOfFn    = abi.NewFunction("cooldownOnBehalfOf", abi.NewTypes(abi.Address), nil)
	cooldownWithPermitFn    = abi.NewFunction("cooldownWithPermit", abi.NewTypes(abi.Address, abi.Uint256, abi.Tuple(abi.Uint8, abi.Bytes32, abi.Bytes32)), nil)
	setCooldownOperatorFn   = abi.NewFunction("setCooldownOperator", abi.NewTypes(abi.Address, abi.Bool), nil)
	depositWithPermitFn     = abi.NewFunction("depositWithPermit", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint256, abi.Tuple(abi.Uint8, abi.Bytes32, abi.Bytes32)), abi.NewTypes(abi.Uint256))
)

// EncodeGetCooldown returns the calldata for getCooldown().
func EncodeGetCooldown() []byte {
	return getCooldownFn.SelectorBytes()
}

// DecodeGetCooldown decodes the return data of getCooldown, the seconds between Cooldown and the withdrawal window.
func DecodeGetCooldown(data []byte) (*big.Int, error) {
	out, err := getCooldownFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetCooldown: %w", err)
	}
	return out, nil
}

// EncodeGetUnstakeWindow returns the calldata for getUnstakeWindow().
func EncodeGetUnstakeWindow() []byte {
	return getUnstakeWindowFn.SelectorBytes()
}

// DecodeGetUnstakeWindow decodes the return data of getUnstakeWindow, the seconds redeem stays open for cooldowns started now.
func DecodeGetUnstakeWindow(data []byte) (*big.Int, error) {
	out, err := getUnstakeWindowFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetUnstakeWindow: %w", err)
	}
	return out, nil
}

// EncodeMinAssetsRemaining returns the calldata for MIN_ASSETS_REMAINING().
func EncodeMinAssetsRemaining() []byte {
	return minAssetsRemainingFn.SelectorBytes()
}

// DecodeMinAssetsRemaining decodes the return data of MIN_ASSETS_REMAINING, the assets a slash always leaves.
func DecodeMinAssetsRemaining(data []byte) (*big.Int, error) {
	out, err := minAssetsRemainingFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeMinAssetsRemaining: %w", err)
	}
	return out, nil
}

// EncodeGetMaxSlashableAssets returns the calldata for getMaxSlashableAssets().
func EncodeGetMaxSlashableAssets() []byte {
	return getMaxSlashableAssetsFn.SelectorBytes()
}

// DecodeGetMaxSlashableAssets decodes the return data of getMaxSlashableAssets, zero while paused.
func DecodeGetMaxSlashableAssets(data []byte) (*big.Int, error) {
	out, err := getMaxSlashableAssetsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetMaxSlashableAssets: %w", err)
	}
	return out, nil
}

// EncodeLatestAnswer returns the calldata for latestAnswer().
func EncodeLatestAnswer() []byte {
	return latestAnswerFn.SelectorBytes()
}

// DecodeLatestAnswer decodes the return data of latestAnswer, the share price in USD with 8 decimals from the asset's oracle.
func DecodeLatestAnswer(data []byte) (*big.Int, error) {
	out, err := latestAnswerFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeLatestAnswer: %w", err)
	}
	return out, nil
}

// EncodeRewardsController returns the calldata for REWARDS_CONTROLLER(), on a stake token or the batch helper.
func EncodeRewardsController() []byte {
	return rewardsControllerFn.SelectorBytes()
}

// DecodeRewardsController decodes the return data of REWARDS_CONTROLLER.
func DecodeRewardsController(data []byte) (*types.Address, error) {
	out, err := rewardsControllerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeRewardsController: %w", err)
	}
	return out, nil
}

// EncodePaused returns the calldata for paused(), on a stake token or the batch helper.
func EncodePaused() []byte {
	return pausedFn.SelectorBytes()
}

// DecodePaused decodes the return data of paused.
func DecodePaused(data []byte) (bool, error) {
	out, err := pausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("umbrella: decodePaused: %w", err)
	}
	return out, nil
}

// EncodeGetStakerCooldown returns the calldata for getStakerCooldown(user).
func EncodeGetStakerCooldown(user *types.Address) ([]byte, error) {
	data, err := getStakerCooldownFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetStakerCooldown: %w", err)
	}
	return data, nil
}

// DecodeGetStakerCooldown decodes the return data of getStakerCooldown into a StakerCooldown.
func DecodeGetStakerCooldown(data []byte) (*StakerCooldown, error) {
	vals, err := getStakerCooldownFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetStakerCooldown: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("umbrella: decodeGetStakerCooldown: %d fields, not 3", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetStakerCooldown: unexpected decoded type for amount: %T", vals[0])
	}
	endOfCooldown, ok := vals[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetStakerCooldown: unexpected decoded type for endOfCooldown: %T", vals[1])
	}
	withdrawalWindow, ok := vals[2].(uint32)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetStakerCooldown: unexpected decoded type for withdrawalWindow: %T", vals[2])
	}
	return NewStakerCooldown(amount, new(big.Int).SetUint64(uint64(endOfCooldown)), new(big.Int).SetUint64(uint64(withdrawalWindow))), nil
}

// EncodeCooldownNonces returns the calldata for cooldownNonces(user).
func EncodeCooldownNonces(user *types.Address) ([]byte, error) {
	data, err := cooldownNoncesFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCooldownNonces: %w", err)
	}
	return data, nil
}

// DecodeCooldownNonces decodes the return data of cooldownNonces, the nonce the next CooldownWithPermit signature uses.
func DecodeCooldownNonces(data []byte) (*big.Int, error) {
	out, err := cooldownNoncesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeCooldownNonces: %w", err)
	}
	return out, nil
}

// EncodeIsCooldownOperator returns the calldata for isCooldownOperator(user, operator).
func EncodeIsCooldownOperator(user, operator *types.Address) ([]byte, error) {
	data, err := isCooldownOperatorFn.EncodeCall(user, operator)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeIsCooldownOperator: %w", err)
	}
	return data, nil
}

// DecodeIsCooldownOperator decodes the return data of isCooldownOperator.
func DecodeIsCooldownOperator(data []byte) (bool, error) {
	out, err := isCooldownOperatorFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("umbrella: decodeIsCooldownOperator: %w", err)
	}
	return out, nil
}

// EncodeCooldown returns the calldata for cooldown().
func EncodeCooldown() []byte {
	return cooldownFn.SelectorBytes()
}

// EncodeCooldownOnBehalfOf returns the calldata for cooldownOnBehalfOf(owner).
func EncodeCooldownOnBehalfOf(owner *types.Address) ([]byte, error) {
	data, err := cooldownOnBehalfOfFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCooldownOnBehalfOf: %w", err)
	}
	return data, nil
}

// EncodeCooldownWithPermit returns the calldata for cooldownWithPermit(user, deadline, (v, r, s)).
func EncodeCooldownWithPermit(user *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeCooldownWithPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := cooldownWithPermitFn.EncodeCall(user, deadline, []any{sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeCooldownWithPermit: %w", err)
	}
	return data, nil
}

// EncodeSetCooldownOperator returns the calldata for setCooldownOperator(operator, flag).
func EncodeSetCooldownOperator(operator *types.Address, flag bool) ([]byte, error) {
	data, err := setCooldownOperatorFn.EncodeCall(operator, flag)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeSetCooldownOperator: %w", err)
	}
	return data, nil
}

// EncodeDepositWithPermit returns the calldata for depositWithPermit(assets, receiver, deadline, (v, r, s)).
func EncodeDepositWithPermit(assets *big.Int, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("umbrella: encodeDepositWithPermit: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := depositWithPermitFn.EncodeCall(assets, receiver, deadline, []any{sig.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeDepositWithPermit: %w", err)
	}
	return data, nil
}

// DecodeDepositWithPermit decodes the return data of depositWithPermit, the shares minted.
func DecodeDepositWithPermit(data []byte) (*big.Int, error) {
	out, err := depositWithPermitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeDepositWithPermit: %w", err)
	}
	return out, nil
}
