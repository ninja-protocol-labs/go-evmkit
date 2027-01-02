package staking

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// validatorSetPageTypes is the (isDone, nextIndex, valIds) output the three validator set views share.
var validatorSetPageTypes = abi.NewTypes(abi.Bool, abi.Uint32, abi.Slice(abi.Uint64))

// Function signatures of the Monad staking precompile that delegators call, without addValidator, changeCommission and externalReward.
var (
	epochFn                 = abi.NewFunction("getEpoch", nil, abi.NewTypes(abi.Uint64, abi.Bool))
	proposerValidatorIDFn   = abi.NewFunction("getProposerValId", nil, abi.NewTypes(abi.Uint64))
	validatorFn             = abi.NewFunction("getValidator", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Address, abi.Uint64, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Bytes, abi.Bytes))
	delegatorFn             = abi.NewFunction("getDelegator", abi.NewTypes(abi.Uint64, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint64, abi.Uint64))
	withdrawalFn            = abi.NewFunction("getWithdrawalRequest", abi.NewTypes(abi.Uint64, abi.Address, abi.Uint8), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint64))
	consensusValidatorSetFn = abi.NewFunction("getConsensusValidatorSet", abi.NewTypes(abi.Uint32), validatorSetPageTypes)
	snapshotValidatorSetFn  = abi.NewFunction("getSnapshotValidatorSet", abi.NewTypes(abi.Uint32), validatorSetPageTypes)
	executionValidatorSetFn = abi.NewFunction("getExecutionValidatorSet", abi.NewTypes(abi.Uint32), validatorSetPageTypes)
	delegationsFn           = abi.NewFunction("getDelegations", abi.NewTypes(abi.Address, abi.Uint64), abi.NewTypes(abi.Bool, abi.Uint64, abi.Slice(abi.Uint64)))
	delegatorsFn            = abi.NewFunction("getDelegators", abi.NewTypes(abi.Uint64, abi.Address), abi.NewTypes(abi.Bool, abi.Address, abi.Slice(abi.Address)))
	delegateFn              = abi.NewFunction("delegate", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Bool))
	undelegateFn            = abi.NewFunction("undelegate", abi.NewTypes(abi.Uint64, abi.Uint256, abi.Uint8), abi.NewTypes(abi.Bool))
	compoundFn              = abi.NewFunction("compound", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Bool))
	withdrawFn              = abi.NewFunction("withdraw", abi.NewTypes(abi.Uint64, abi.Uint8), abi.NewTypes(abi.Bool))
	claimRewardsFn          = abi.NewFunction("claimRewards", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Bool))
)

// EncodeEpoch returns the calldata for getEpoch().
func EncodeEpoch() []byte {
	return epochFn.SelectorBytes()
}

// DecodeEpoch decodes the return data of getEpoch, the current epoch and whether it is in the delay period before the next.
func DecodeEpoch(data []byte) (*Epoch, error) {
	vals, err := epochFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeEpoch: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("staking: decodeEpoch: %d values, not 2", len(vals))
	}
	epoch, ok := vals[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("staking: decodeEpoch: unexpected decoded type for epoch: %T", vals[0])
	}
	inEpochDelayPeriod, ok := vals[1].(bool)
	if !ok {
		return nil, fmt.Errorf("staking: decodeEpoch: unexpected decoded type for inEpochDelayPeriod: %T", vals[1])
	}
	return NewEpoch(epoch, inEpochDelayPeriod), nil
}

// EncodeProposerValidatorID returns the calldata for getProposerValId().
func EncodeProposerValidatorID() []byte {
	return proposerValidatorIDFn.SelectorBytes()
}

// DecodeProposerValidatorID decodes the return data of getProposerValId, the validator that proposed the current block.
func DecodeProposerValidatorID(data []byte) (uint64, error) {
	out, err := proposerValidatorIDFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("staking: decodeProposerValidatorID: %w", err)
	}
	return out, nil
}

// EncodeValidator returns the calldata for getValidator(validatorId).
func EncodeValidator(validatorID uint64) ([]byte, error) {
	data, err := validatorFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeValidator: %w", err)
	}
	return data, nil
}

// DecodeValidator decodes the return data of getValidator, all zero for an unknown validator.
func DecodeValidator(data []byte) (*Validator, error) {
	vals, err := validatorFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeValidator: %w", err)
	}
	if len(vals) != 12 {
		return nil, fmt.Errorf("staking: decodeValidator: %d values, not 12", len(vals))
	}
	authAddress, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for authAddress: %T", vals[0])
	}
	flags, ok := vals[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for flags: %T", vals[1])
	}
	stake, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for stake: %T", vals[2])
	}
	accRewardPerToken, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for accRewardPerToken: %T", vals[3])
	}
	commission, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for commission: %T", vals[4])
	}
	unclaimedRewards, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for unclaimedRewards: %T", vals[5])
	}
	consensusStake, ok := vals[6].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for consensusStake: %T", vals[6])
	}
	consensusCommission, ok := vals[7].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for consensusCommission: %T", vals[7])
	}
	snapshotStake, ok := vals[8].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for snapshotStake: %T", vals[8])
	}
	snapshotCommission, ok := vals[9].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for snapshotCommission: %T", vals[9])
	}
	secpPubkey, ok := vals[10].([]byte)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for secpPubkey: %T", vals[10])
	}
	blsPubkey, ok := vals[11].([]byte)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidator: unexpected decoded type for blsPubkey: %T", vals[11])
	}
	return NewValidator(authAddress, flags, stake, accRewardPerToken, commission, unclaimedRewards, consensusStake, consensusCommission, snapshotStake, snapshotCommission, secpPubkey, blsPubkey), nil
}

// EncodeDelegator returns the calldata for getDelegator(validatorId, delegator).
func EncodeDelegator(validatorID uint64, delegator *types.Address) ([]byte, error) {
	data, err := delegatorFn.EncodeCall(validatorID, delegator)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeDelegator: %w", err)
	}
	return data, nil
}

// DecodeDelegator decodes the return data of getDelegator, with rewards settled up to the current block.
func DecodeDelegator(data []byte) (*Delegator, error) {
	vals, err := delegatorFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeDelegator: %w", err)
	}
	if len(vals) != 7 {
		return nil, fmt.Errorf("staking: decodeDelegator: %d values, not 7", len(vals))
	}
	stake, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for stake: %T", vals[0])
	}
	accRewardPerToken, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for accRewardPerToken: %T", vals[1])
	}
	unclaimedRewards, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for unclaimedRewards: %T", vals[2])
	}
	deltaStake, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for deltaStake: %T", vals[3])
	}
	nextDeltaStake, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for nextDeltaStake: %T", vals[4])
	}
	deltaEpoch, ok := vals[5].(uint64)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for deltaEpoch: %T", vals[5])
	}
	nextDeltaEpoch, ok := vals[6].(uint64)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegator: unexpected decoded type for nextDeltaEpoch: %T", vals[6])
	}
	return NewDelegator(stake, accRewardPerToken, unclaimedRewards, deltaStake, nextDeltaStake, deltaEpoch, nextDeltaEpoch), nil
}

// EncodeWithdrawal returns the calldata for getWithdrawalRequest(validatorId, delegator, withdrawId).
func EncodeWithdrawal(validatorID uint64, delegator *types.Address, withdrawID uint8) ([]byte, error) {
	data, err := withdrawalFn.EncodeCall(validatorID, delegator, withdrawID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeWithdrawal: %w", err)
	}
	return data, nil
}

// DecodeWithdrawal decodes the return data of getWithdrawalRequest, all zero for an unused withdrawal ID.
func DecodeWithdrawal(data []byte) (*Withdrawal, error) {
	vals, err := withdrawalFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeWithdrawal: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("staking: decodeWithdrawal: %d values, not 3", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeWithdrawal: unexpected decoded type for amount: %T", vals[0])
	}
	accRewardPerToken, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("staking: decodeWithdrawal: unexpected decoded type for accRewardPerToken: %T", vals[1])
	}
	withdrawEpoch, ok := vals[2].(uint64)
	if !ok {
		return nil, fmt.Errorf("staking: decodeWithdrawal: unexpected decoded type for withdrawEpoch: %T", vals[2])
	}
	return NewWithdrawal(amount, accRewardPerToken, withdrawEpoch), nil
}

// EncodeConsensusValidatorSet returns the calldata for getConsensusValidatorSet(startIndex).
func EncodeConsensusValidatorSet(startIndex uint32) ([]byte, error) {
	data, err := consensusValidatorSetFn.EncodeCall(startIndex)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeConsensusValidatorSet: %w", err)
	}
	return data, nil
}

// EncodeSnapshotValidatorSet returns the calldata for getSnapshotValidatorSet(startIndex).
func EncodeSnapshotValidatorSet(startIndex uint32) ([]byte, error) {
	data, err := snapshotValidatorSetFn.EncodeCall(startIndex)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeSnapshotValidatorSet: %w", err)
	}
	return data, nil
}

// EncodeExecutionValidatorSet returns the calldata for getExecutionValidatorSet(startIndex).
func EncodeExecutionValidatorSet(startIndex uint32) ([]byte, error) {
	data, err := executionValidatorSetFn.EncodeCall(startIndex)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeExecutionValidatorSet: %w", err)
	}
	return data, nil
}

// DecodeValidatorSetPage decodes the return data of the consensus, snapshot and execution validator set views.
func DecodeValidatorSetPage(data []byte) (*ValidatorSetPage, error) {
	vals, err := abi.Unpack(validatorSetPageTypes, data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeValidatorSetPage: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("staking: decodeValidatorSetPage: %d values, not 3", len(vals))
	}
	isDone, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidatorSetPage: unexpected decoded type for isDone: %T", vals[0])
	}
	nextIndex, ok := vals[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidatorSetPage: unexpected decoded type for nextIndex: %T", vals[1])
	}
	elems, ok := vals[2].([]any)
	if !ok {
		return nil, fmt.Errorf("staking: decodeValidatorSetPage: unexpected decoded type for valIds: %T", vals[2])
	}
	ids := make([]uint64, len(elems))
	for i, elem := range elems {
		id, ok := elem.(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: decodeValidatorSetPage: valIds[%d]: unexpected decoded type: %T", i, elem)
		}
		ids[i] = id
	}
	return NewValidatorSetPage(isDone, nextIndex, ids), nil
}

// EncodeDelegations returns the calldata for getDelegations(delegator, startValId).
func EncodeDelegations(delegator *types.Address, startValidatorID uint64) ([]byte, error) {
	data, err := delegationsFn.EncodeCall(delegator, startValidatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeDelegations: %w", err)
	}
	return data, nil
}

// DecodeDelegations decodes the return data of getDelegations, a page of the validators a delegator stakes with.
func DecodeDelegations(data []byte) (*DelegationsPage, error) {
	vals, err := delegationsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeDelegations: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("staking: decodeDelegations: %d values, not 3", len(vals))
	}
	isDone, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegations: unexpected decoded type for isDone: %T", vals[0])
	}
	nextValidatorID, ok := vals[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegations: unexpected decoded type for nextValId: %T", vals[1])
	}
	elems, ok := vals[2].([]any)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegations: unexpected decoded type for valIds: %T", vals[2])
	}
	ids := make([]uint64, len(elems))
	for i, elem := range elems {
		id, ok := elem.(uint64)
		if !ok {
			return nil, fmt.Errorf("staking: decodeDelegations: valIds[%d]: unexpected decoded type: %T", i, elem)
		}
		ids[i] = id
	}
	return NewDelegationsPage(isDone, nextValidatorID, ids), nil
}

// EncodeDelegators returns the calldata for getDelegators(validatorId, startDelegator).
func EncodeDelegators(validatorID uint64, startDelegator *types.Address) ([]byte, error) {
	data, err := delegatorsFn.EncodeCall(validatorID, startDelegator)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeDelegators: %w", err)
	}
	return data, nil
}

// DecodeDelegators decodes the return data of getDelegators, a page of a validator's delegators.
func DecodeDelegators(data []byte) (*DelegatorsPage, error) {
	vals, err := delegatorsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("staking: decodeDelegators: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("staking: decodeDelegators: %d values, not 3", len(vals))
	}
	isDone, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegators: unexpected decoded type for isDone: %T", vals[0])
	}
	nextDelegator, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegators: unexpected decoded type for nextDelegator: %T", vals[1])
	}
	elems, ok := vals[2].([]any)
	if !ok {
		return nil, fmt.Errorf("staking: decodeDelegators: unexpected decoded type for delegators: %T", vals[2])
	}
	delegators := make([]*types.Address, len(elems))
	for i, elem := range elems {
		delegator, ok := elem.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("staking: decodeDelegators: delegators[%d]: unexpected decoded type: %T", i, elem)
		}
		delegators[i] = delegator
	}
	return NewDelegatorsPage(isDone, nextDelegator, delegators), nil
}

// EncodeDelegate returns the calldata for delegate(validatorId).
func EncodeDelegate(validatorID uint64) ([]byte, error) {
	data, err := delegateFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeDelegate: %w", err)
	}
	return data, nil
}

// EncodeUndelegate returns the calldata for undelegate(validatorId, amount, withdrawId).
func EncodeUndelegate(validatorID uint64, amount *big.Int, withdrawID uint8) ([]byte, error) {
	data, err := undelegateFn.EncodeCall(validatorID, amount, withdrawID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeUndelegate: %w", err)
	}
	return data, nil
}

// EncodeCompound returns the calldata for compound(validatorId).
func EncodeCompound(validatorID uint64) ([]byte, error) {
	data, err := compoundFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeCompound: %w", err)
	}
	return data, nil
}

// EncodeWithdraw returns the calldata for withdraw(validatorId, withdrawId).
func EncodeWithdraw(validatorID uint64, withdrawID uint8) ([]byte, error) {
	data, err := withdrawFn.EncodeCall(validatorID, withdrawID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeWithdraw: %w", err)
	}
	return data, nil
}

// EncodeClaimRewards returns the calldata for claimRewards(validatorId).
func EncodeClaimRewards(validatorID uint64) ([]byte, error) {
	data, err := claimRewardsFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("staking: encodeClaimRewards: %w", err)
	}
	return data, nil
}
