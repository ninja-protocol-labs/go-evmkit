package stakehub

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from StakeCredit that are not ERC-20, without the StakeHub-only ones.
var (
	claimableUnbondRequestFn = abi.NewFunction("claimableUnbondRequest", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	pooledBNBFn              = abi.NewFunction("getPooledBNB", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	pooledBNBBySharesFn      = abi.NewFunction("getPooledBNBByShares", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	sharesByPooledBNBFn      = abi.NewFunction("getSharesByPooledBNB", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	lockedBNBsFn             = abi.NewFunction("lockedBNBs", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	pendingUnbondRequestFn   = abi.NewFunction("pendingUnbondRequest", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	rewardRecordFn           = abi.NewFunction("rewardRecord", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	totalPooledBNBFn         = abi.NewFunction("totalPooledBNB", nil, abi.NewTypes(abi.Uint256))
	totalPooledBNBRecordFn   = abi.NewFunction("totalPooledBNBRecord", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	unbondRequestFn          = abi.NewFunction("unbondRequest", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Tuple(abi.Uint256, abi.Uint256, abi.Uint256)))
	unbondSequenceFn         = abi.NewFunction("unbondSequence", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	validatorFn              = abi.NewFunction("validator", nil, abi.NewTypes(abi.Address))
)

// EncodeClaimableUnbondRequest returns the calldata for claimableUnbondRequest(delegator).
func EncodeClaimableUnbondRequest(delegator *types.Address) ([]byte, error) {
	data, err := claimableUnbondRequestFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeClaimableUnbondRequest: %w", err)
	}
	return data, nil
}

// DecodeClaimableUnbondRequest decodes the return data of claimableUnbondRequest, the number of the delegator's unbond requests already unlocked, counted from the oldest.
func DecodeClaimableUnbondRequest(data []byte) (*big.Int, error) {
	out, err := claimableUnbondRequestFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeClaimableUnbondRequest: %w", err)
	}
	return out, nil
}

// EncodePooledBNB returns the calldata for getPooledBNB(delegator).
func EncodePooledBNB(delegator *types.Address) ([]byte, error) {
	data, err := pooledBNBFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodePooledBNB: %w", err)
	}
	return data, nil
}

// DecodePooledBNB decodes the return data of getPooledBNB, the BNB the delegator's shares are worth now.
func DecodePooledBNB(data []byte) (*big.Int, error) {
	out, err := pooledBNBFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodePooledBNB: %w", err)
	}
	return out, nil
}

// EncodePooledBNBByShares returns the calldata for getPooledBNBByShares(shares).
func EncodePooledBNBByShares(shares *big.Int) ([]byte, error) {
	data, err := pooledBNBBySharesFn.EncodeCall(shares)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodePooledBNBByShares: %w", err)
	}
	return data, nil
}

// DecodePooledBNBByShares decodes the return data of getPooledBNBByShares, the BNB the shares are worth now, rounded down.
func DecodePooledBNBByShares(data []byte) (*big.Int, error) {
	out, err := pooledBNBBySharesFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodePooledBNBByShares: %w", err)
	}
	return out, nil
}

// EncodeSharesByPooledBNB returns the calldata for getSharesByPooledBNB(amount).
func EncodeSharesByPooledBNB(amount *big.Int) ([]byte, error) {
	data, err := sharesByPooledBNBFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeSharesByPooledBNB: %w", err)
	}
	return data, nil
}

// DecodeSharesByPooledBNB decodes the return data of getSharesByPooledBNB, the shares the BNB amount buys now, rounded down.
func DecodeSharesByPooledBNB(data []byte) (*big.Int, error) {
	out, err := sharesByPooledBNBFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeSharesByPooledBNB: %w", err)
	}
	return out, nil
}

// EncodeLockedBNBs returns the calldata for lockedBNBs(delegator, number).
func EncodeLockedBNBs(delegator *types.Address, number *big.Int) ([]byte, error) {
	data, err := lockedBNBsFn.EncodeCall(delegator, number)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeLockedBNBs: %w", err)
	}
	return data, nil
}

// DecodeLockedBNBs decodes the return data of lockedBNBs, the BNB locked in the delegator's first unbond requests, unlocked or not.
func DecodeLockedBNBs(data []byte) (*big.Int, error) {
	out, err := lockedBNBsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeLockedBNBs: %w", err)
	}
	return out, nil
}

// EncodePendingUnbondRequest returns the calldata for pendingUnbondRequest(delegator).
func EncodePendingUnbondRequest(delegator *types.Address) ([]byte, error) {
	data, err := pendingUnbondRequestFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodePendingUnbondRequest: %w", err)
	}
	return data, nil
}

// DecodePendingUnbondRequest decodes the return data of pendingUnbondRequest, the number of unbond requests in the delegator's queue, unlocked or not.
func DecodePendingUnbondRequest(data []byte) (*big.Int, error) {
	out, err := pendingUnbondRequestFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodePendingUnbondRequest: %w", err)
	}
	return out, nil
}

// EncodeRewardRecord returns the calldata for rewardRecord(index).
func EncodeRewardRecord(index *big.Int) ([]byte, error) {
	data, err := rewardRecordFn.EncodeCall(index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeRewardRecord: %w", err)
	}
	return data, nil
}

// DecodeRewardRecord decodes the return data of rewardRecord, the delegator reward received on the indexed day.
func DecodeRewardRecord(data []byte) (*big.Int, error) {
	out, err := rewardRecordFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeRewardRecord: %w", err)
	}
	return out, nil
}

// EncodeTotalPooledBNB returns the calldata for totalPooledBNB().
func EncodeTotalPooledBNB() []byte {
	return totalPooledBNBFn.SelectorBytes()
}

// DecodeTotalPooledBNB decodes the return data of totalPooledBNB, the BNB backing all shares, rewards included.
func DecodeTotalPooledBNB(data []byte) (*big.Int, error) {
	out, err := totalPooledBNBFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeTotalPooledBNB: %w", err)
	}
	return out, nil
}

// EncodeTotalPooledBNBRecord returns the calldata for totalPooledBNBRecord(index).
func EncodeTotalPooledBNBRecord(index *big.Int) ([]byte, error) {
	data, err := totalPooledBNBRecordFn.EncodeCall(index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeTotalPooledBNBRecord: %w", err)
	}
	return data, nil
}

// DecodeTotalPooledBNBRecord decodes the return data of totalPooledBNBRecord, the pooled BNB before the indexed day's reward.
func DecodeTotalPooledBNBRecord(data []byte) (*big.Int, error) {
	out, err := totalPooledBNBRecordFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeTotalPooledBNBRecord: %w", err)
	}
	return out, nil
}

// EncodeUnbondRequest returns the calldata for unbondRequest(delegator, index).
func EncodeUnbondRequest(delegator *types.Address, index *big.Int) ([]byte, error) {
	data, err := unbondRequestFn.EncodeCall(delegator, index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeUnbondRequest: %w", err)
	}
	return data, nil
}

// DecodeUnbondRequest decodes the return data of unbondRequest, the shares, BNB and unlock time of one queued unbond request.
func DecodeUnbondRequest(data []byte) (*UnbondRequest, error) {
	vals, err := unbondRequestFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeUnbondRequest: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("stakehub: decodeUnbondRequest: %d values, not 1", len(vals))
	}
	fields, ok := vals[0].([]any)
	if !ok || len(fields) != 3 {
		return nil, fmt.Errorf("stakehub: decodeUnbondRequest: unexpected decoded type for the struct: %T", vals[0])
	}
	shares, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeUnbondRequest: unexpected decoded type for shares: %T", fields[0])
	}
	bnbAmount, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeUnbondRequest: unexpected decoded type for bnbAmount: %T", fields[1])
	}
	unlockTime, ok := fields[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeUnbondRequest: unexpected decoded type for unlockTime: %T", fields[2])
	}
	return NewUnbondRequest(shares, bnbAmount, unlockTime), nil
}

// EncodeUnbondSequence returns the calldata for unbondSequence(delegator).
func EncodeUnbondSequence(delegator *types.Address) ([]byte, error) {
	data, err := unbondSequenceFn.EncodeCall(delegator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeUnbondSequence: %w", err)
	}
	return data, nil
}

// DecodeUnbondSequence decodes the return data of unbondSequence, the number of unbond requests the delegator ever made.
func DecodeUnbondSequence(data []byte) (*big.Int, error) {
	out, err := unbondSequenceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeUnbondSequence: %w", err)
	}
	return out, nil
}

// EncodeValidator returns the calldata for validator().
func EncodeValidator() []byte {
	return validatorFn.SelectorBytes()
}

// DecodeValidator decodes the return data of validator, the operator address this StakeCredit belongs to.
func DecodeValidator(data []byte) (*types.Address, error) {
	out, err := validatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidator: %w", err)
	}
	return out, nil
}
