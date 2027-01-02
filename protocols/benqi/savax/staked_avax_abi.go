package savax

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from StakedAvax that stakers call, without the role-gated admin, reward and treasury ones.
var (
	cooldownPeriodFn               = abi.NewFunction("cooldownPeriod", nil, abi.NewTypes(abi.Uint256))
	fundedWithdrawalAvaxFn         = abi.NewFunction("fundedWithdrawalAvax", nil, abi.NewTypes(abi.Uint256))
	legacyExpiryThresholdFn        = abi.NewFunction("legacyExpiryThreshold", nil, abi.NewTypes(abi.Uint256))
	migrationRateFn                = abi.NewFunction("migrationRate", nil, abi.NewTypes(abi.Uint256))
	mintingPausedFn                = abi.NewFunction("mintingPaused", nil, abi.NewTypes(abi.Bool))
	outstandingWithdrawalAvaxFn    = abi.NewFunction("outstandingWithdrawalAvax", nil, abi.NewTypes(abi.Uint256))
	isPausedFn                     = abi.NewFunction("paused", nil, abi.NewTypes(abi.Bool))
	pooledAvaxBySharesFn           = abi.NewFunction("getPooledAvaxByShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	protocolRewardShareFn          = abi.NewFunction("protocolRewardShare", nil, abi.NewTypes(abi.Uint256))
	protocolRewardShareRecipientFn = abi.NewFunction("protocolRewardShareRecipient", nil, abi.NewTypes(abi.Address))
	sharesByPooledAvaxFn           = abi.NewFunction("getSharesByPooledAvax", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	stakerCountFn                  = abi.NewFunction("stakerCount", nil, abi.NewTypes(abi.Uint256))
	totalPooledAvaxFn              = abi.NewFunction("totalPooledAvax", nil, abi.NewTypes(abi.Uint256))
	totalPooledAvaxCapFn           = abi.NewFunction("totalPooledAvaxCap", nil, abi.NewTypes(abi.Uint256))
	totalSharesFn                  = abi.NewFunction("totalShares", nil, abi.NewTypes(abi.Uint256))
	totalWithdrawalAvaxClaimedFn   = abi.NewFunction("totalWithdrawalAvaxClaimed", nil, abi.NewTypes(abi.Uint256))
	totalWithdrawalAvaxRequestedFn = abi.NewFunction("totalWithdrawalAvaxRequested", nil, abi.NewTypes(abi.Uint256))
	unlockRequestCountFn           = abi.NewFunction("getUnlockRequestCount", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	unlockRequestFn                = abi.NewFunction("userUnlockRequests", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	withdrawableAvaxFn             = abi.NewFunction("withdrawableAvax", nil, abi.NewTypes(abi.Uint256))
	withdrawalRequestsFn           = abi.NewFunction("getWithdrawalRequests", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))))
	submitFn                       = abi.NewFunction("submit", nil, abi.NewTypes(abi.Uint256))
	requestUnlockFn                = abi.NewFunction("requestUnlock", abi.NewTypes(abi.Uint256), nil)
	redeemAllFn                    = abi.NewFunction("redeem", nil, nil)
	redeemFn                       = abi.NewFunction("redeem", abi.NewTypes(abi.Uint256), nil)
	redeemAllOverdueSharesFn       = abi.NewFunction("redeemOverdueShares", nil, nil)
	redeemOverdueSharesFn          = abi.NewFunction("redeemOverdueShares", abi.NewTypes(abi.Uint256), nil)
)

// EncodeCooldownPeriod returns the calldata for cooldownPeriod().
func EncodeCooldownPeriod() []byte {
	return cooldownPeriodFn.SelectorBytes()
}

// DecodeCooldownPeriod decodes the return data of cooldownPeriod, the seconds an unlock request waits before it can be redeemed.
func DecodeCooldownPeriod(data []byte) (*big.Int, error) {
	out, err := cooldownPeriodFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeCooldownPeriod: %w", err)
	}
	return out, nil
}

// EncodeFundedWithdrawalAvax returns the calldata for fundedWithdrawalAvax().
func EncodeFundedWithdrawalAvax() []byte {
	return fundedWithdrawalAvaxFn.SelectorBytes()
}

// DecodeFundedWithdrawalAvax decodes the return data of fundedWithdrawalAvax, the cumulative withdrawal AVAX covered by claims plus the contract balance, which a request's cumulativeEnd must not pass.
func DecodeFundedWithdrawalAvax(data []byte) (*big.Int, error) {
	out, err := fundedWithdrawalAvaxFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeFundedWithdrawalAvax: %w", err)
	}
	return out, nil
}

// EncodeLegacyExpiryThreshold returns the calldata for legacyExpiryThreshold().
func EncodeLegacyExpiryThreshold() []byte {
	return legacyExpiryThresholdFn.SelectorBytes()
}

// DecodeLegacyExpiryThreshold decodes the return data of legacyExpiryThreshold, the timestamp before which unpriced legacy unlock requests count as expired.
func DecodeLegacyExpiryThreshold(data []byte) (*big.Int, error) {
	out, err := legacyExpiryThresholdFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeLegacyExpiryThreshold: %w", err)
	}
	return out, nil
}

// EncodeMigrationRate returns the calldata for migrationRate().
func EncodeMigrationRate() []byte {
	return migrationRateFn.SelectorBytes()
}

// DecodeMigrationRate decodes the return data of migrationRate, the AVAX per share, scaled by 1e18, that prices legacy unlock requests made after the threshold.
func DecodeMigrationRate(data []byte) (*big.Int, error) {
	out, err := migrationRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeMigrationRate: %w", err)
	}
	return out, nil
}

// EncodeMintingPaused returns the calldata for mintingPaused().
func EncodeMintingPaused() []byte {
	return mintingPausedFn.SelectorBytes()
}

// DecodeMintingPaused decodes the return data of mintingPaused, whether submit is paused.
func DecodeMintingPaused(data []byte) (bool, error) {
	out, err := mintingPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("savax: decodeMintingPaused: %w", err)
	}
	return out, nil
}

// EncodeOutstandingWithdrawalAvax returns the calldata for outstandingWithdrawalAvax().
func EncodeOutstandingWithdrawalAvax() []byte {
	return outstandingWithdrawalAvaxFn.SelectorBytes()
}

// DecodeOutstandingWithdrawalAvax decodes the return data of outstandingWithdrawalAvax, the withdrawal AVAX requested and not yet claimed.
func DecodeOutstandingWithdrawalAvax(data []byte) (*big.Int, error) {
	out, err := outstandingWithdrawalAvaxFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeOutstandingWithdrawalAvax: %w", err)
	}
	return out, nil
}

// EncodeIsPaused returns the calldata for paused().
func EncodeIsPaused() []byte {
	return isPausedFn.SelectorBytes()
}

// DecodeIsPaused decodes the return data of paused, whether the contract is paused, which blocks submits, unlocks, redeems and transfers.
func DecodeIsPaused(data []byte) (bool, error) {
	out, err := isPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("savax: decodeIsPaused: %w", err)
	}
	return out, nil
}

// EncodePooledAvaxByShares returns the calldata for getPooledAvaxByShares(shares).
func EncodePooledAvaxByShares(shares *big.Int) ([]byte, error) {
	data, err := pooledAvaxBySharesFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("savax: encodePooledAvaxByShares: %w", err)
	}
	return data, nil
}

// DecodePooledAvaxByShares decodes the return data of getPooledAvaxByShares, the AVAX wei the shares are worth.
func DecodePooledAvaxByShares(data []byte) (*big.Int, error) {
	out, err := pooledAvaxBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodePooledAvaxByShares: %w", err)
	}
	return out, nil
}

// EncodeProtocolRewardShare returns the calldata for protocolRewardShare().
func EncodeProtocolRewardShare() []byte {
	return protocolRewardShareFn.SelectorBytes()
}

// DecodeProtocolRewardShare decodes the return data of protocolRewardShare, the protocol cut of accrued rewards, scaled by 1e18.
func DecodeProtocolRewardShare(data []byte) (*big.Int, error) {
	out, err := protocolRewardShareFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeProtocolRewardShare: %w", err)
	}
	return out, nil
}

// EncodeProtocolRewardShareRecipient returns the calldata for protocolRewardShareRecipient().
func EncodeProtocolRewardShareRecipient() []byte {
	return protocolRewardShareRecipientFn.SelectorBytes()
}

// DecodeProtocolRewardShareRecipient decodes the return data of protocolRewardShareRecipient, the receiver of the protocol reward cut.
func DecodeProtocolRewardShareRecipient(data []byte) (*types.Address, error) {
	out, err := protocolRewardShareRecipientFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeProtocolRewardShareRecipient: %w", err)
	}
	return out, nil
}

// EncodeSharesByPooledAvax returns the calldata for getSharesByPooledAvax(amount).
func EncodeSharesByPooledAvax(amount *big.Int) ([]byte, error) {
	data, err := sharesByPooledAvaxFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeSharesByPooledAvax: %w", err)
	}
	return data, nil
}

// DecodeSharesByPooledAvax decodes the return data of getSharesByPooledAvax, the sAVAX shares the AVAX amount buys, reverting when it rounds to zero.
func DecodeSharesByPooledAvax(data []byte) (*big.Int, error) {
	out, err := sharesByPooledAvaxFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeSharesByPooledAvax: %w", err)
	}
	return out, nil
}

// EncodeStakerCount returns the calldata for stakerCount().
func EncodeStakerCount() []byte {
	return stakerCountFn.SelectorBytes()
}

// DecodeStakerCount decodes the return data of stakerCount, the number of addresses holding shares.
func DecodeStakerCount(data []byte) (*big.Int, error) {
	out, err := stakerCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeStakerCount: %w", err)
	}
	return out, nil
}

// EncodeTotalPooledAvax returns the calldata for totalPooledAvax().
func EncodeTotalPooledAvax() []byte {
	return totalPooledAvaxFn.SelectorBytes()
}

// DecodeTotalPooledAvax decodes the return data of totalPooledAvax, the AVAX backing the shares, excluding queued withdrawals.
func DecodeTotalPooledAvax(data []byte) (*big.Int, error) {
	out, err := totalPooledAvaxFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeTotalPooledAvax: %w", err)
	}
	return out, nil
}

// EncodeTotalPooledAvaxCap returns the calldata for totalPooledAvaxCap().
func EncodeTotalPooledAvaxCap() []byte {
	return totalPooledAvaxCapFn.SelectorBytes()
}

// DecodeTotalPooledAvaxCap decodes the return data of totalPooledAvaxCap, the cap on totalPooledAvax that submit must stay under.
func DecodeTotalPooledAvaxCap(data []byte) (*big.Int, error) {
	out, err := totalPooledAvaxCapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeTotalPooledAvaxCap: %w", err)
	}
	return out, nil
}

// EncodeTotalShares returns the calldata for totalShares().
func EncodeTotalShares() []byte {
	return totalSharesFn.SelectorBytes()
}

// DecodeTotalShares decodes the return data of totalShares, the sAVAX shares in existence.
func DecodeTotalShares(data []byte) (*big.Int, error) {
	out, err := totalSharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeTotalShares: %w", err)
	}
	return out, nil
}

// EncodeTotalWithdrawalAvaxClaimed returns the calldata for totalWithdrawalAvaxClaimed().
func EncodeTotalWithdrawalAvaxClaimed() []byte {
	return totalWithdrawalAvaxClaimedFn.SelectorBytes()
}

// DecodeTotalWithdrawalAvaxClaimed decodes the return data of totalWithdrawalAvaxClaimed, the withdrawal AVAX redeemed so far.
func DecodeTotalWithdrawalAvaxClaimed(data []byte) (*big.Int, error) {
	out, err := totalWithdrawalAvaxClaimedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeTotalWithdrawalAvaxClaimed: %w", err)
	}
	return out, nil
}

// EncodeTotalWithdrawalAvaxRequested returns the calldata for totalWithdrawalAvaxRequested().
func EncodeTotalWithdrawalAvaxRequested() []byte {
	return totalWithdrawalAvaxRequestedFn.SelectorBytes()
}

// DecodeTotalWithdrawalAvaxRequested decodes the return data of totalWithdrawalAvaxRequested, the withdrawal AVAX ever queued, the running cumulativeEnd.
func DecodeTotalWithdrawalAvaxRequested(data []byte) (*big.Int, error) {
	out, err := totalWithdrawalAvaxRequestedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeTotalWithdrawalAvaxRequested: %w", err)
	}
	return out, nil
}

// EncodeUnlockRequestCount returns the calldata for getUnlockRequestCount(user).
func EncodeUnlockRequestCount(user *types.Address) ([]byte, error) {
	data, err := unlockRequestCountFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeUnlockRequestCount: %w", err)
	}
	return data, nil
}

// DecodeUnlockRequestCount decodes the return data of getUnlockRequestCount, the number of unlock requests the user has open.
func DecodeUnlockRequestCount(data []byte) (*big.Int, error) {
	out, err := unlockRequestCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeUnlockRequestCount: %w", err)
	}
	return out, nil
}

// EncodeUnlockRequest returns the calldata for userUnlockRequests(user, index).
func EncodeUnlockRequest(user *types.Address, index *big.Int) ([]byte, error) {
	data, err := unlockRequestFn.EncodeCall(user, index)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeUnlockRequest: %w", err)
	}
	return data, nil
}

// DecodeUnlockRequest decodes the return data of userUnlockRequests, when the unlock request started and the shares it queued.
func DecodeUnlockRequest(data []byte) (*UnlockRequest, error) {
	vals, err := unlockRequestFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeUnlockRequest: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("savax: decodeUnlockRequest: %d values, not 2", len(vals))
	}
	startedAt, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("savax: decodeUnlockRequest: unexpected decoded type for startedAt: %T", vals[0])
	}
	shareAmount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("savax: decodeUnlockRequest: unexpected decoded type for shareAmount: %T", vals[1])
	}
	return NewUnlockRequest(startedAt, shareAmount), nil
}

// EncodeWithdrawableAvax returns the calldata for withdrawableAvax().
func EncodeWithdrawableAvax() []byte {
	return withdrawableAvaxFn.SelectorBytes()
}

// DecodeWithdrawableAvax decodes the return data of withdrawableAvax, the contract balance above outstanding withdrawals.
func DecodeWithdrawableAvax(data []byte) (*big.Int, error) {
	out, err := withdrawableAvaxFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeWithdrawableAvax: %w", err)
	}
	return out, nil
}

// EncodeWithdrawalRequests returns the calldata for getWithdrawalRequests(user, from, to).
func EncodeWithdrawalRequests(user *types.Address, from, to *big.Int) ([]byte, error) {
	data, err := withdrawalRequestsFn.EncodeCall(user, from, to)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeWithdrawalRequests: %w", err)
	}
	return data, nil
}

// DecodeWithdrawalRequests decodes the return data of getWithdrawalRequests, the user's unlock requests with their AVAX amounts and cumulative funding ends.
func DecodeWithdrawalRequests(data []byte) ([]WithdrawalRequest, error) {
	vals, err := withdrawalRequestsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeWithdrawalRequests: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("savax: decodeWithdrawalRequests: %d values, not 1", len(vals))
	}
	elems, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("savax: decodeWithdrawalRequests: unexpected decoded type for the requests: %T", vals[0])
	}
	requests := make([]WithdrawalRequest, len(elems))
	for i, elem := range elems {
		fields, ok := elem.([]any)
		if !ok || len(fields) != 4 {
			return nil, fmt.Errorf("savax: decodeWithdrawalRequests: requests[%d]: unexpected decoded type for the struct: %T", i, elem)
		}
		startedAt, ok := fields[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: decodeWithdrawalRequests: requests[%d]: unexpected decoded type for startedAt: %T", i, fields[0])
		}
		shareAmount, ok := fields[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: decodeWithdrawalRequests: requests[%d]: unexpected decoded type for shareAmount: %T", i, fields[1])
		}
		avaxAmount, ok := fields[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: decodeWithdrawalRequests: requests[%d]: unexpected decoded type for avaxAmount: %T", i, fields[2])
		}
		cumulativeEnd, ok := fields[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: decodeWithdrawalRequests: requests[%d]: unexpected decoded type for cumulativeEnd: %T", i, fields[3])
		}
		requests[i] = *NewWithdrawalRequest(startedAt, shareAmount, avaxAmount, cumulativeEnd)
	}
	return requests, nil
}

// EncodeSubmit returns the calldata for submit().
func EncodeSubmit() []byte {
	return submitFn.SelectorBytes()
}

// DecodeSubmit decodes the return data of submit, the shares minted.
func DecodeSubmit(data []byte) (*big.Int, error) {
	out, err := submitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("savax: decodeSubmit: %w", err)
	}
	return out, nil
}

// EncodeRequestUnlock returns the calldata for requestUnlock(shares).
func EncodeRequestUnlock(shares *big.Int) ([]byte, error) {
	data, err := requestUnlockFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeRequestUnlock: %w", err)
	}
	return data, nil
}

// EncodeRedeemAll returns the calldata for redeem().
func EncodeRedeemAll() []byte {
	return redeemAllFn.SelectorBytes()
}

// EncodeRedeem returns the calldata for redeem(unlockIndex).
func EncodeRedeem(unlockIndex *big.Int) ([]byte, error) {
	data, err := redeemFn.EncodeCall(unlockIndex)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeRedeem: %w", err)
	}
	return data, nil
}

// EncodeRedeemAllOverdueShares returns the calldata for redeemOverdueShares().
func EncodeRedeemAllOverdueShares() []byte {
	return redeemAllOverdueSharesFn.SelectorBytes()
}

// EncodeRedeemOverdueShares returns the calldata for redeemOverdueShares(unlockIndex).
func EncodeRedeemOverdueShares(unlockIndex *big.Int) ([]byte, error) {
	data, err := redeemOverdueSharesFn.EncodeCall(unlockIndex)
	if err != nil {
		return nil, fmt.Errorf("savax: encodeRedeemOverdueShares: %w", err)
	}
	return data, nil
}
