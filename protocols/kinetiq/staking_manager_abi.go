package kinetiq

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures of the Kinetiq StakingManager facets that stakers call, without the role-gated admin, operator and L1 ones.
var (
	minStakeAmountFn          = abi.NewFunction("minStakeAmount", nil, abi.NewTypes(abi.Uint256))
	maxStakeAmountFn          = abi.NewFunction("maxStakeAmount", nil, abi.NewTypes(abi.Uint256))
	minWithdrawalAmountFn     = abi.NewFunction("minWithdrawalAmount", nil, abi.NewTypes(abi.Uint256))
	stakingLimitFn            = abi.NewFunction("stakingLimit", nil, abi.NewTypes(abi.Uint256))
	withdrawalDelayFn         = abi.NewFunction("withdrawalDelay", nil, abi.NewTypes(abi.Uint256))
	quickWithdrawalDelayFn    = abi.NewFunction("quickWithdrawalDelay", nil, abi.NewTypes(abi.Uint256))
	unstakeFeeRateFn          = abi.NewFunction("unstakeFeeRate", nil, abi.NewTypes(abi.Uint256))
	totalStakedFn             = abi.NewFunction("totalStaked", nil, abi.NewTypes(abi.Uint256))
	totalClaimedFn            = abi.NewFunction("totalClaimed", nil, abi.NewTypes(abi.Uint256))
	totalQueuedWithdrawalsFn  = abi.NewFunction("totalQueuedWithdrawals", nil, abi.NewTypes(abi.Uint256))
	hYPEBufferFn              = abi.NewFunction("hypeBuffer", nil, abi.NewTypes(abi.Uint256))
	targetBufferFn            = abi.NewFunction("targetBuffer", nil, abi.NewTypes(abi.Uint256))
	stakingPausedFn           = abi.NewFunction("stakingPaused", nil, abi.NewTypes(abi.Bool))
	withdrawalPausedFn        = abi.NewFunction("withdrawalPaused", nil, abi.NewTypes(abi.Bool))
	whitelistEnabledFn        = abi.NewFunction("whitelistEnabled", nil, abi.NewTypes(abi.Bool))
	isWhitelistedFn           = abi.NewFunction("isWhitelisted", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	nextWithdrawalIDFn        = abi.NewFunction("nextWithdrawalId", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	withdrawalRequestFn       = abi.NewFunction("withdrawalRequests", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)))
	instantUnstakePoolFn      = abi.NewFunction("instantUnstakePool", nil, abi.NewTypes(abi.Address))
	stakingAccountantFn       = abi.NewFunction("stakingAccountant", nil, abi.NewTypes(abi.Address))
	tokenFn                   = abi.NewFunction("tokenAddress", nil, abi.NewTypes(abi.Address))
	stakeFn                   = abi.NewFunction("stake", nil, nil)
	stakeToValidatorFn        = abi.NewFunction("stake", abi.NewTypes(abi.Address), nil)
	queueWithdrawalFn         = abi.NewFunction("queueWithdrawal", abi.NewTypes(abi.Uint256), nil)
	confirmWithdrawalFn       = abi.NewFunction("confirmWithdrawal", abi.NewTypes(abi.Uint256), nil)
	batchConfirmWithdrawalsFn = abi.NewFunction("batchConfirmWithdrawals", abi.NewTypes(abi.Slice(abi.Uint256)), nil)
	instantUnstakeFn          = abi.NewFunction("instantUnstake", abi.NewTypes(abi.Uint256, abi.Uint256), nil)
)

// EncodeMinStakeAmount returns the calldata for minStakeAmount().
func EncodeMinStakeAmount() []byte {
	return minStakeAmountFn.SelectorBytes()
}

// DecodeMinStakeAmount decodes the return data of minStakeAmount, the smallest stake in HYPE wei.
func DecodeMinStakeAmount(data []byte) (*big.Int, error) {
	out, err := minStakeAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeMinStakeAmount: %w", err)
	}
	return out, nil
}

// EncodeMaxStakeAmount returns the calldata for maxStakeAmount().
func EncodeMaxStakeAmount() []byte {
	return maxStakeAmountFn.SelectorBytes()
}

// DecodeMaxStakeAmount decodes the return data of maxStakeAmount, the largest single stake in HYPE wei, 0 for no cap.
func DecodeMaxStakeAmount(data []byte) (*big.Int, error) {
	out, err := maxStakeAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeMaxStakeAmount: %w", err)
	}
	return out, nil
}

// EncodeMinWithdrawalAmount returns the calldata for minWithdrawalAmount().
func EncodeMinWithdrawalAmount() []byte {
	return minWithdrawalAmountFn.SelectorBytes()
}

// DecodeMinWithdrawalAmount decodes the return data of minWithdrawalAmount, the smallest kHYPE amount a withdrawal or instant unstake takes.
func DecodeMinWithdrawalAmount(data []byte) (*big.Int, error) {
	out, err := minWithdrawalAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeMinWithdrawalAmount: %w", err)
	}
	return out, nil
}

// EncodeStakingLimit returns the calldata for stakingLimit().
func EncodeStakingLimit() []byte {
	return stakingLimitFn.SelectorBytes()
}

// DecodeStakingLimit decodes the return data of stakingLimit, the cap on net staked HYPE, 0 for none.
func DecodeStakingLimit(data []byte) (*big.Int, error) {
	out, err := stakingLimitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeStakingLimit: %w", err)
	}
	return out, nil
}

// EncodeWithdrawalDelay returns the calldata for withdrawalDelay().
func EncodeWithdrawalDelay() []byte {
	return withdrawalDelayFn.SelectorBytes()
}

// DecodeWithdrawalDelay decodes the return data of withdrawalDelay, the seconds a queued withdrawal waits before it can be confirmed.
func DecodeWithdrawalDelay(data []byte) (*big.Int, error) {
	out, err := withdrawalDelayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalDelay: %w", err)
	}
	return out, nil
}

// EncodeQuickWithdrawalDelay returns the calldata for quickWithdrawalDelay().
func EncodeQuickWithdrawalDelay() []byte {
	return quickWithdrawalDelayFn.SelectorBytes()
}

// DecodeQuickWithdrawalDelay decodes the return data of quickWithdrawalDelay, the shorter wait for a withdrawal the buffer covered in full.
func DecodeQuickWithdrawalDelay(data []byte) (*big.Int, error) {
	out, err := quickWithdrawalDelayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeQuickWithdrawalDelay: %w", err)
	}
	return out, nil
}

// EncodeUnstakeFeeRate returns the calldata for unstakeFeeRate().
func EncodeUnstakeFeeRate() []byte {
	return unstakeFeeRateFn.SelectorBytes()
}

// DecodeUnstakeFeeRate decodes the return data of unstakeFeeRate, the queued withdrawal fee in basis points of the kHYPE amount.
func DecodeUnstakeFeeRate(data []byte) (*big.Int, error) {
	out, err := unstakeFeeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeUnstakeFeeRate: %w", err)
	}
	return out, nil
}

// EncodeTotalStaked returns the calldata for totalStaked().
func EncodeTotalStaked() []byte {
	return totalStakedFn.SelectorBytes()
}

// DecodeTotalStaked decodes the return data of totalStaked, the HYPE ever staked through the manager.
func DecodeTotalStaked(data []byte) (*big.Int, error) {
	out, err := totalStakedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeTotalStaked: %w", err)
	}
	return out, nil
}

// EncodeTotalClaimed returns the calldata for totalClaimed().
func EncodeTotalClaimed() []byte {
	return totalClaimedFn.SelectorBytes()
}

// DecodeTotalClaimed decodes the return data of totalClaimed, the HYPE paid out by confirmed withdrawals and instant unstakes.
func DecodeTotalClaimed(data []byte) (*big.Int, error) {
	out, err := totalClaimedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeTotalClaimed: %w", err)
	}
	return out, nil
}

// EncodeTotalQueuedWithdrawals returns the calldata for totalQueuedWithdrawals().
func EncodeTotalQueuedWithdrawals() []byte {
	return totalQueuedWithdrawalsFn.SelectorBytes()
}

// DecodeTotalQueuedWithdrawals decodes the return data of totalQueuedWithdrawals, the HYPE queued for withdrawal and not yet confirmed.
func DecodeTotalQueuedWithdrawals(data []byte) (*big.Int, error) {
	out, err := totalQueuedWithdrawalsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeTotalQueuedWithdrawals: %w", err)
	}
	return out, nil
}

// EncodeHYPEBuffer returns the calldata for hypeBuffer().
func EncodeHYPEBuffer() []byte {
	return hYPEBufferFn.SelectorBytes()
}

// DecodeHYPEBuffer decodes the return data of hypeBuffer, the HYPE the manager holds back from delegation to serve withdrawals.
func DecodeHYPEBuffer(data []byte) (*big.Int, error) {
	out, err := hYPEBufferFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeHYPEBuffer: %w", err)
	}
	return out, nil
}

// EncodeTargetBuffer returns the calldata for targetBuffer().
func EncodeTargetBuffer() []byte {
	return targetBufferFn.SelectorBytes()
}

// DecodeTargetBuffer decodes the return data of targetBuffer, the buffer size the manager refills to.
func DecodeTargetBuffer(data []byte) (*big.Int, error) {
	out, err := targetBufferFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeTargetBuffer: %w", err)
	}
	return out, nil
}

// EncodeStakingPaused returns the calldata for stakingPaused().
func EncodeStakingPaused() []byte {
	return stakingPausedFn.SelectorBytes()
}

// DecodeStakingPaused decodes the return data of stakingPaused, whether staking is paused.
func DecodeStakingPaused(data []byte) (bool, error) {
	out, err := stakingPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: decodeStakingPaused: %w", err)
	}
	return out, nil
}

// EncodeWithdrawalPaused returns the calldata for withdrawalPaused().
func EncodeWithdrawalPaused() []byte {
	return withdrawalPausedFn.SelectorBytes()
}

// DecodeWithdrawalPaused decodes the return data of withdrawalPaused, whether withdrawals and instant unstakes are paused.
func DecodeWithdrawalPaused(data []byte) (bool, error) {
	out, err := withdrawalPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: decodeWithdrawalPaused: %w", err)
	}
	return out, nil
}

// EncodeWhitelistEnabled returns the calldata for whitelistEnabled().
func EncodeWhitelistEnabled() []byte {
	return whitelistEnabledFn.SelectorBytes()
}

// DecodeWhitelistEnabled decodes the return data of whitelistEnabled, whether only whitelisted addresses may stake and withdraw.
func DecodeWhitelistEnabled(data []byte) (bool, error) {
	out, err := whitelistEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: decodeWhitelistEnabled: %w", err)
	}
	return out, nil
}

// EncodeIsWhitelisted returns the calldata for isWhitelisted(user).
func EncodeIsWhitelisted(user *types.Address) ([]byte, error) {
	data, err := isWhitelistedFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeIsWhitelisted: %w", err)
	}
	return data, nil
}

// DecodeIsWhitelisted decodes the return data of isWhitelisted, whether the user is on the whitelist.
func DecodeIsWhitelisted(data []byte) (bool, error) {
	out, err := isWhitelistedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kinetiq: decodeIsWhitelisted: %w", err)
	}
	return out, nil
}

// EncodeNextWithdrawalID returns the calldata for nextWithdrawalId(user).
func EncodeNextWithdrawalID(user *types.Address) ([]byte, error) {
	data, err := nextWithdrawalIDFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeNextWithdrawalID: %w", err)
	}
	return data, nil
}

// DecodeNextWithdrawalID decodes the return data of nextWithdrawalId, the ID the user's next queued withdrawal gets, which is also the count so far.
func DecodeNextWithdrawalID(data []byte) (*big.Int, error) {
	out, err := nextWithdrawalIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeNextWithdrawalID: %w", err)
	}
	return out, nil
}

// EncodeWithdrawalRequest returns the calldata for withdrawalRequests(user, withdrawalID).
func EncodeWithdrawalRequest(user *types.Address, withdrawalID *big.Int) ([]byte, error) {
	data, err := withdrawalRequestFn.EncodeCall(user, withdrawalID)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeWithdrawalRequest: %w", err)
	}
	return data, nil
}

// DecodeWithdrawalRequest decodes the return data of withdrawalRequests, the user's queued withdrawal, all zero once confirmed.
func DecodeWithdrawalRequest(data []byte) (*WithdrawalRequest, error) {
	vals, err := withdrawalRequestFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: %d values, not 1", len(vals))
	}
	fields, ok := vals[0].([]any)
	if !ok || len(fields) != 5 {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: unexpected decoded type for the request: %T", vals[0])
	}
	hypeAmount, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: unexpected decoded type for hypeAmount: %T", fields[0])
	}
	kHYPEAmount, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: unexpected decoded type for kHYPEAmount: %T", fields[1])
	}
	kHYPEFee, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: unexpected decoded type for kHYPEFee: %T", fields[2])
	}
	bufferUsed, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: unexpected decoded type for bufferUsed: %T", fields[3])
	}
	timestamp, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kinetiq: decodeWithdrawalRequest: unexpected decoded type for timestamp: %T", fields[4])
	}
	return NewWithdrawalRequest(hypeAmount, kHYPEAmount, kHYPEFee, bufferUsed, timestamp), nil
}

// EncodeInstantUnstakePool returns the calldata for instantUnstakePool().
func EncodeInstantUnstakePool() []byte {
	return instantUnstakePoolFn.SelectorBytes()
}

// DecodeInstantUnstakePool decodes the return data of instantUnstakePool, the InstantUnstakePool, the zero address when instant unstake is off.
func DecodeInstantUnstakePool(data []byte) (*types.Address, error) {
	out, err := instantUnstakePoolFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeInstantUnstakePool: %w", err)
	}
	return out, nil
}

// EncodeStakingAccountant returns the calldata for stakingAccountant().
func EncodeStakingAccountant() []byte {
	return stakingAccountantFn.SelectorBytes()
}

// DecodeStakingAccountant decodes the return data of stakingAccountant, the StakingAccountant that prices kHYPE.
func DecodeStakingAccountant(data []byte) (*types.Address, error) {
	out, err := stakingAccountantFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeStakingAccountant: %w", err)
	}
	return out, nil
}

// EncodeToken returns the calldata for tokenAddress().
func EncodeToken() []byte {
	return tokenFn.SelectorBytes()
}

// DecodeToken decodes the return data of tokenAddress, the kHYPE token the manager mints.
func DecodeToken(data []byte) (*types.Address, error) {
	out, err := tokenFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeToken: %w", err)
	}
	return out, nil
}

// EncodeStake returns the calldata for stake().
func EncodeStake() []byte {
	return stakeFn.SelectorBytes()
}

// EncodeStakeToValidator returns the calldata for stake(validator).
func EncodeStakeToValidator(validator *types.Address) ([]byte, error) {
	data, err := stakeToValidatorFn.EncodeCall(validator)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeStakeToValidator: %w", err)
	}
	return data, nil
}

// EncodeQueueWithdrawal returns the calldata for queueWithdrawal(amount).
func EncodeQueueWithdrawal(amount *big.Int) ([]byte, error) {
	data, err := queueWithdrawalFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeQueueWithdrawal: %w", err)
	}
	return data, nil
}

// EncodeConfirmWithdrawal returns the calldata for confirmWithdrawal(withdrawalID).
func EncodeConfirmWithdrawal(withdrawalID *big.Int) ([]byte, error) {
	data, err := confirmWithdrawalFn.EncodeCall(withdrawalID)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeConfirmWithdrawal: %w", err)
	}
	return data, nil
}

// EncodeBatchConfirmWithdrawals returns the calldata for batchConfirmWithdrawals(withdrawalIDs).
func EncodeBatchConfirmWithdrawals(withdrawalIDs []*big.Int) ([]byte, error) {
	data, err := batchConfirmWithdrawalsFn.EncodeCall(withdrawalIDs)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeBatchConfirmWithdrawals: %w", err)
	}
	return data, nil
}

// EncodeInstantUnstake returns the calldata for instantUnstake(amount, minHYPEOut).
func EncodeInstantUnstake(amount, minHYPEOut *big.Int) ([]byte, error) {
	data, err := instantUnstakeFn.EncodeCall(amount, minHYPEOut)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeInstantUnstake: %w", err)
	}
	return data, nil
}
