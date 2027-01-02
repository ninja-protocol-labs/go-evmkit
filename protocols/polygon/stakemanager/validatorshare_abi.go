package stakemanager

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from ValidatorShare that delegators call, POL entry points only and without the ERC-20 ones.
var (
	activeAmountFn             = abi.NewFunction("activeAmount", nil, abi.NewTypes(abi.Uint256))
	delegationFn               = abi.NewFunction("delegation", nil, abi.NewTypes(abi.Bool))
	exchangeRateFn             = abi.NewFunction("exchangeRate", nil, abi.NewTypes(abi.Uint256))
	liquidRewardsFn            = abi.NewFunction("getLiquidRewards", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	rewardPerShareFn           = abi.NewFunction("getRewardPerShare", nil, abi.NewTypes(abi.Uint256))
	stakeAndRewardsFn          = abi.NewFunction("getStakeAndRewards", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	totalStakeFn               = abi.NewFunction("getTotalStake", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	initialRewardPerShareFn    = abi.NewFunction("initalRewardPerShare", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	isLockedFn                 = abi.NewFunction("locked", nil, abi.NewTypes(abi.Bool))
	minAmountFn                = abi.NewFunction("minAmount", nil, abi.NewTypes(abi.Uint256))
	lastRewardPerShareFn       = abi.NewFunction("rewardPerShare", nil, abi.NewTypes(abi.Uint256))
	stakeManagerFn             = abi.NewFunction("stakeManager", nil, abi.NewTypes(abi.Address))
	stakingLoggerFn            = abi.NewFunction("stakingLogger", nil, abi.NewTypes(abi.Address))
	unbondNonceFn              = abi.NewFunction("unbondNonces", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	legacyUnbondFn             = abi.NewFunction("unbonds", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	unbondFn                   = abi.NewFunction("unbonds_new", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	validatorIDFn              = abi.NewFunction("validatorId", nil, abi.NewTypes(abi.Uint256))
	withdrawExchangeRateFn     = abi.NewFunction("withdrawExchangeRate", nil, abi.NewTypes(abi.Uint256))
	withdrawPoolFn             = abi.NewFunction("withdrawPool", nil, abi.NewTypes(abi.Uint256))
	withdrawSharesFn           = abi.NewFunction("withdrawShares", nil, abi.NewTypes(abi.Uint256))
	buyVoucherPOLFn            = abi.NewFunction("buyVoucherPOL", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256))
	buyVoucherWithPermitFn     = abi.NewFunction("buyVoucherWithPermit", abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), abi.NewTypes(abi.Uint256))
	sellVoucherNewPOLFn        = abi.NewFunction("sellVoucher_newPOL", abi.NewTypes(abi.Uint256, abi.Uint256), nil)
	unstakeClaimTokensNewPOLFn = abi.NewFunction("unstakeClaimTokens_newPOL", abi.NewTypes(abi.Uint256), nil)
	unstakeClaimTokensPOLFn    = abi.NewFunction("unstakeClaimTokensPOL", nil, nil)
	withdrawRewardsPOLFn       = abi.NewFunction("withdrawRewardsPOL", nil, nil)
	restakePOLFn               = abi.NewFunction("restakePOL", nil, abi.NewTypes(abi.Uint256, abi.Uint256))
	restakeAndStakePOLFn       = abi.NewFunction("restakeAndStakePOL", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	restakeAndUnstakePOLFn     = abi.NewFunction("restakeAndUnstakePOL", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	transferPOLFn              = abi.NewFunction("transferPOL", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))
)

// EncodeActiveAmount returns the calldata for activeAmount().
func EncodeActiveAmount() []byte {
	return activeAmountFn.SelectorBytes()
}

// DecodeActiveAmount decodes the return data of activeAmount, the POL delegated and not unbonding.
func DecodeActiveAmount(data []byte) (*big.Int, error) {
	out, err := activeAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeActiveAmount: %w", err)
	}
	return out, nil
}

// EncodeDelegation returns the calldata for delegation().
func EncodeDelegation() []byte {
	return delegationFn.SelectorBytes()
}

// DecodeDelegation decodes the return data of delegation, whether the validator accepts new delegations.
func DecodeDelegation(data []byte) (bool, error) {
	out, err := delegationFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: decodeDelegation: %w", err)
	}
	return out, nil
}

// EncodeExchangeRate returns the calldata for exchangeRate().
func EncodeExchangeRate() []byte {
	return exchangeRateFn.SelectorBytes()
}

// DecodeExchangeRate decodes the return data of exchangeRate, the POL per share scaled by ExchangeRatePrecision.
func DecodeExchangeRate(data []byte) (*big.Int, error) {
	out, err := exchangeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeExchangeRate: %w", err)
	}
	return out, nil
}

// EncodeLiquidRewards returns the calldata for getLiquidRewards(delegator).
func EncodeLiquidRewards(delegator *types.Address) ([]byte, error) {
	data, err := liquidRewardsFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeLiquidRewards: %w", err)
	}
	return data, nil
}

// DecodeLiquidRewards decodes the return data of getLiquidRewards, the delegator's POL reward claimable now.
func DecodeLiquidRewards(data []byte) (*big.Int, error) {
	out, err := liquidRewardsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeLiquidRewards: %w", err)
	}
	return out, nil
}

// EncodeRewardPerShare returns the calldata for getRewardPerShare().
func EncodeRewardPerShare() []byte {
	return rewardPerShareFn.SelectorBytes()
}

// DecodeRewardPerShare decodes the return data of getRewardPerShare, the reward per share including rewards not yet pulled from the StakeManager, scaled by 1e25.
func DecodeRewardPerShare(data []byte) (*big.Int, error) {
	out, err := rewardPerShareFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeRewardPerShare: %w", err)
	}
	return out, nil
}

// EncodeStakeAndRewards returns the calldata for getStakeAndRewards(delegator).
func EncodeStakeAndRewards(delegator *types.Address) ([]byte, error) {
	data, err := stakeAndRewardsFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeStakeAndRewards: %w", err)
	}
	return data, nil
}

// DecodeStakeAndRewards decodes the return data of getStakeAndRewards, the POL the delegator's shares are worth and its claimable reward.
func DecodeStakeAndRewards(data []byte) (*StakeAndRewards, error) {
	vals, err := stakeAndRewardsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeStakeAndRewards: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeStakeAndRewards: %d values, not 2", len(vals))
	}
	stakeAmount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeStakeAndRewards: unexpected decoded type for stakeAmount: %T", vals[0])
	}
	liquidRewards, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeStakeAndRewards: unexpected decoded type for liquidRewards: %T", vals[1])
	}
	return NewStakeAndRewards(stakeAmount, liquidRewards), nil
}

// EncodeTotalStake returns the calldata for getTotalStake(delegator).
func EncodeTotalStake(delegator *types.Address) ([]byte, error) {
	data, err := totalStakeFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeTotalStake: %w", err)
	}
	return data, nil
}

// DecodeTotalStake decodes the return data of getTotalStake, the POL the delegator's shares are worth and the exchange rate used.
func DecodeTotalStake(data []byte) (*TotalStake, error) {
	vals, err := totalStakeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeTotalStake: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeTotalStake: %d values, not 2", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeTotalStake: unexpected decoded type for amount: %T", vals[0])
	}
	exchangeRate, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeTotalStake: unexpected decoded type for exchangeRate: %T", vals[1])
	}
	return NewTotalStake(amount, exchangeRate), nil
}

// EncodeInitialRewardPerShare returns the calldata for initalRewardPerShare(delegator).
func EncodeInitialRewardPerShare(delegator *types.Address) ([]byte, error) {
	data, err := initialRewardPerShareFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeInitialRewardPerShare: %w", err)
	}
	return data, nil
}

// DecodeInitialRewardPerShare decodes the return data of initalRewardPerShare, the reward per share at the delegator's last reward sync.
func DecodeInitialRewardPerShare(data []byte) (*big.Int, error) {
	out, err := initialRewardPerShareFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeInitialRewardPerShare: %w", err)
	}
	return out, nil
}

// EncodeIsLocked returns the calldata for locked().
func EncodeIsLocked() []byte {
	return isLockedFn.SelectorBytes()
}

// DecodeIsLocked decodes the return data of locked, whether the ValidatorShare is locked, which blocks buying shares.
func DecodeIsLocked(data []byte) (bool, error) {
	out, err := isLockedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: decodeIsLocked: %w", err)
	}
	return out, nil
}

// EncodeMinAmount returns the calldata for minAmount().
func EncodeMinAmount() []byte {
	return minAmountFn.SelectorBytes()
}

// DecodeMinAmount decodes the return data of minAmount, the smallest reward withdrawRewardsPOL and restakePOL act on.
func DecodeMinAmount(data []byte) (*big.Int, error) {
	out, err := minAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeMinAmount: %w", err)
	}
	return out, nil
}

// EncodeLastRewardPerShare returns the calldata for rewardPerShare().
func EncodeLastRewardPerShare() []byte {
	return lastRewardPerShareFn.SelectorBytes()
}

// DecodeLastRewardPerShare decodes the return data of rewardPerShare, the reward per share at the last sync, scaled by 1e25.
func DecodeLastRewardPerShare(data []byte) (*big.Int, error) {
	out, err := lastRewardPerShareFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeLastRewardPerShare: %w", err)
	}
	return out, nil
}

// EncodeStakeManager returns the calldata for stakeManager().
func EncodeStakeManager() []byte {
	return stakeManagerFn.SelectorBytes()
}

// DecodeStakeManager decodes the return data of stakeManager, the StakeManager this ValidatorShare belongs to.
func DecodeStakeManager(data []byte) (*types.Address, error) {
	out, err := stakeManagerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeStakeManager: %w", err)
	}
	return out, nil
}

// EncodeStakingLogger returns the calldata for stakingLogger().
func EncodeStakingLogger() []byte {
	return stakingLoggerFn.SelectorBytes()
}

// DecodeStakingLogger decodes the return data of stakingLogger, the StakingInfo logger this ValidatorShare emits through.
func DecodeStakingLogger(data []byte) (*types.Address, error) {
	out, err := stakingLoggerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeStakingLogger: %w", err)
	}
	return out, nil
}

// EncodeUnbondNonce returns the calldata for unbondNonces(delegator).
func EncodeUnbondNonce(delegator *types.Address) ([]byte, error) {
	data, err := unbondNonceFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeUnbondNonce: %w", err)
	}
	return data, nil
}

// DecodeUnbondNonce decodes the return data of unbondNonces, the delegator's latest unbond nonce, zero if it never unbonded.
func DecodeUnbondNonce(data []byte) (*big.Int, error) {
	out, err := unbondNonceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeUnbondNonce: %w", err)
	}
	return out, nil
}

// EncodeLegacyUnbond returns the calldata for unbonds(delegator).
func EncodeLegacyUnbond(delegator *types.Address) ([]byte, error) {
	data, err := legacyUnbondFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeLegacyUnbond: %w", err)
	}
	return data, nil
}

// DecodeLegacyUnbond decodes the return data of unbonds, the delegator's unbond from the pre-nonce sellVoucher, which blocks buying shares until claimed.
func DecodeLegacyUnbond(data []byte) (*Unbond, error) {
	vals, err := legacyUnbondFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeLegacyUnbond: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeLegacyUnbond: %d values, not 2", len(vals))
	}
	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeLegacyUnbond: unexpected decoded type for shares: %T", vals[0])
	}
	withdrawEpoch, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeLegacyUnbond: unexpected decoded type for withdrawEpoch: %T", vals[1])
	}
	return NewUnbond(shares, withdrawEpoch), nil
}

// EncodeUnbond returns the calldata for unbonds_new(delegator, nonce).
func EncodeUnbond(delegator *types.Address, nonce *big.Int) ([]byte, error) {
	data, err := unbondFn.EncodeCall(delegator, nonce)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeUnbond: %w", err)
	}
	return data, nil
}

// DecodeUnbond decodes the return data of unbonds_new, the shares and withdrawEpoch of one unbond, zero once claimed.
func DecodeUnbond(data []byte) (*Unbond, error) {
	vals, err := unbondFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeUnbond: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeUnbond: %d values, not 2", len(vals))
	}
	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeUnbond: unexpected decoded type for shares: %T", vals[0])
	}
	withdrawEpoch, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeUnbond: unexpected decoded type for withdrawEpoch: %T", vals[1])
	}
	return NewUnbond(shares, withdrawEpoch), nil
}

// EncodeValidatorID returns the calldata for validatorId().
func EncodeValidatorID() []byte {
	return validatorIDFn.SelectorBytes()
}

// DecodeValidatorID decodes the return data of validatorId, the validator ID this ValidatorShare belongs to.
func DecodeValidatorID(data []byte) (*big.Int, error) {
	out, err := validatorIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorID: %w", err)
	}
	return out, nil
}

// EncodeWithdrawExchangeRate returns the calldata for withdrawExchangeRate().
func EncodeWithdrawExchangeRate() []byte {
	return withdrawExchangeRateFn.SelectorBytes()
}

// DecodeWithdrawExchangeRate decodes the return data of withdrawExchangeRate, the POL per unbonding share scaled by ExchangeRatePrecision.
func DecodeWithdrawExchangeRate(data []byte) (*big.Int, error) {
	out, err := withdrawExchangeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeWithdrawExchangeRate: %w", err)
	}
	return out, nil
}

// EncodeWithdrawPool returns the calldata for withdrawPool().
func EncodeWithdrawPool() []byte {
	return withdrawPoolFn.SelectorBytes()
}

// DecodeWithdrawPool decodes the return data of withdrawPool, the POL waiting in unbonds.
func DecodeWithdrawPool(data []byte) (*big.Int, error) {
	out, err := withdrawPoolFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeWithdrawPool: %w", err)
	}
	return out, nil
}

// EncodeWithdrawShares returns the calldata for withdrawShares().
func EncodeWithdrawShares() []byte {
	return withdrawSharesFn.SelectorBytes()
}

// DecodeWithdrawShares decodes the return data of withdrawShares, the unbonding shares over WithdrawPool.
func DecodeWithdrawShares(data []byte) (*big.Int, error) {
	out, err := withdrawSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeWithdrawShares: %w", err)
	}
	return out, nil
}

// EncodeBuyVoucherPOL returns the calldata for buyVoucherPOL(amount, minSharesToMint).
func EncodeBuyVoucherPOL(amount, minSharesToMint *big.Int) ([]byte, error) {
	data, err := buyVoucherPOLFn.EncodeCall(amount, minSharesToMint)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeBuyVoucherPOL: %w", err)
	}
	return data, nil
}

// DecodeBuyVoucherPOL decodes the return data of buyVoucherPOL, the POL actually deposited.
func DecodeBuyVoucherPOL(data []byte) (*big.Int, error) {
	out, err := buyVoucherPOLFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeBuyVoucherPOL: %w", err)
	}
	return out, nil
}

// EncodeBuyVoucherWithPermit returns the calldata for buyVoucherWithPermit(amount, minSharesToMint, deadline, v, r, s).
func EncodeBuyVoucherWithPermit(amount, minSharesToMint, deadline *big.Int, signature *types.Signature) ([]byte, error) {
	if signature == nil || signature.IsZero() {
		return nil, fmt.Errorf("stakemanager: encodeBuyVoucherWithPermit: signature is nil or empty")
	}
	r, s := signature.RBytes(), signature.SBytes()
	data, err := buyVoucherWithPermitFn.EncodeCall(amount, minSharesToMint, deadline, signature.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeBuyVoucherWithPermit: %w", err)
	}
	return data, nil
}

// DecodeBuyVoucherWithPermit decodes the return data of buyVoucherWithPermit, the POL actually deposited.
func DecodeBuyVoucherWithPermit(data []byte) (*big.Int, error) {
	out, err := buyVoucherWithPermitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeBuyVoucherWithPermit: %w", err)
	}
	return out, nil
}

// EncodeSellVoucherNewPOL returns the calldata for sellVoucher_newPOL(claimAmount, maximumSharesToBurn).
func EncodeSellVoucherNewPOL(claimAmount, maximumSharesToBurn *big.Int) ([]byte, error) {
	data, err := sellVoucherNewPOLFn.EncodeCall(claimAmount, maximumSharesToBurn)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeSellVoucherNewPOL: %w", err)
	}
	return data, nil
}

// EncodeUnstakeClaimTokensNewPOL returns the calldata for unstakeClaimTokens_newPOL(unbondNonce).
func EncodeUnstakeClaimTokensNewPOL(unbondNonce *big.Int) ([]byte, error) {
	data, err := unstakeClaimTokensNewPOLFn.EncodeCall(unbondNonce)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeUnstakeClaimTokensNewPOL: %w", err)
	}
	return data, nil
}

// EncodeUnstakeClaimTokensPOL returns the calldata for unstakeClaimTokensPOL().
func EncodeUnstakeClaimTokensPOL() []byte {
	return unstakeClaimTokensPOLFn.SelectorBytes()
}

// EncodeWithdrawRewardsPOL returns the calldata for withdrawRewardsPOL().
func EncodeWithdrawRewardsPOL() []byte {
	return withdrawRewardsPOLFn.SelectorBytes()
}

// EncodeRestakePOL returns the calldata for restakePOL().
func EncodeRestakePOL() []byte {
	return restakePOLFn.SelectorBytes()
}

// DecodeRestakePOL decodes the return data of restakePOL, the POL restaked and the reward.
func DecodeRestakePOL(data []byte) (*Restake, error) {
	vals, err := restakePOLFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeRestakePOL: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeRestakePOL: %d values, not 2", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeRestakePOL: unexpected decoded type for amount: %T", vals[0])
	}
	reward, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeRestakePOL: unexpected decoded type for reward: %T", vals[1])
	}
	return NewRestake(amount, reward), nil
}

// EncodeRestakeAndStakePOL returns the calldata for restakeAndStakePOL(amount).
func EncodeRestakeAndStakePOL(amount *big.Int) ([]byte, error) {
	data, err := restakeAndStakePOLFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeRestakeAndStakePOL: %w", err)
	}
	return data, nil
}

// DecodeRestakeAndStakePOL decodes the return data of restakeAndStakePOL, the POL deposited and the reward.
func DecodeRestakeAndStakePOL(data []byte) (*Restake, error) {
	vals, err := restakeAndStakePOLFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeRestakeAndStakePOL: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeRestakeAndStakePOL: %d values, not 2", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeRestakeAndStakePOL: unexpected decoded type for amount: %T", vals[0])
	}
	reward, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeRestakeAndStakePOL: unexpected decoded type for reward: %T", vals[1])
	}
	return NewRestake(amount, reward), nil
}

// EncodeRestakeAndUnstakePOL returns the calldata for restakeAndUnstakePOL(amount).
func EncodeRestakeAndUnstakePOL(amount *big.Int) ([]byte, error) {
	data, err := restakeAndUnstakePOLFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeRestakeAndUnstakePOL: %w", err)
	}
	return data, nil
}

// DecodeRestakeAndUnstakePOL decodes the return data of restakeAndUnstakePOL, the POL restaked.
func DecodeRestakeAndUnstakePOL(data []byte) (*big.Int, error) {
	out, err := restakeAndUnstakePOLFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeRestakeAndUnstakePOL: %w", err)
	}
	return out, nil
}

// EncodeTransferPOL returns the calldata for transferPOL(to, value).
func EncodeTransferPOL(to *types.Address, value *big.Int) ([]byte, error) {
	data, err := transferPOLFn.EncodeCall(to, value)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeTransferPOL: %w", err)
	}
	return data, nil
}

// DecodeTransferPOL decodes the return data of transferPOL, whether the transfer succeeded.
func DecodeTransferPOL(data []byte) (bool, error) {
	out, err := transferPOLFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: decodeTransferPOL: %w", err)
	}
	return out, nil
}
