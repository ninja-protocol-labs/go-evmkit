package stakehub

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from StakeHub that delegators call, without the validator-operator and system-only ones.
var (
	breatheBlockIntervalFn          = abi.NewFunction("BREATHE_BLOCK_INTERVAL", nil, abi.NewTypes(abi.Uint256))
	deadAddressFn                   = abi.NewFunction("DEAD_ADDRESS", nil, abi.NewTypes(abi.Address))
	initMaxNumberNodeIDFn           = abi.NewFunction("INIT_MAX_NUMBER_NODE_ID", nil, abi.NewTypes(abi.Uint256))
	lockAmountFn                    = abi.NewFunction("LOCK_AMOUNT", nil, abi.NewTypes(abi.Uint256))
	redelegateFeeRateBaseFn         = abi.NewFunction("REDELEGATE_FEE_RATE_BASE", nil, abi.NewTypes(abi.Uint256))
	agentToOperatorFn               = abi.NewFunction("agentToOperator", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	isBlackListedFn                 = abi.NewFunction("blackList", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	consensusExpirationFn           = abi.NewFunction("consensusExpiration", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	consensusToOperatorFn           = abi.NewFunction("consensusToOperator", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	downtimeJailTimeFn              = abi.NewFunction("downtimeJailTime", nil, abi.NewTypes(abi.Uint256))
	downtimeSlashAmountFn           = abi.NewFunction("downtimeSlashAmount", nil, abi.NewTypes(abi.Uint256))
	felonyJailTimeFn                = abi.NewFunction("felonyJailTime", nil, abi.NewTypes(abi.Uint256))
	felonySlashAmountFn             = abi.NewFunction("felonySlashAmount", nil, abi.NewTypes(abi.Uint256))
	protectorFn                     = abi.NewFunction("getProtector", nil, abi.NewTypes(abi.Address))
	validatorAgentFn                = abi.NewFunction("getValidatorAgent", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	validatorBasicInfoFn            = abi.NewFunction("getValidatorBasicInfo", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Bool, abi.Uint256))
	validatorCommissionFn           = abi.NewFunction("getValidatorCommission", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.Uint64, abi.Uint64, abi.Uint64)))
	validatorConsensusAddressFn     = abi.NewFunction("getValidatorConsensusAddress", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	validatorCreditContractFn       = abi.NewFunction("getValidatorCreditContract", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
	validatorDescriptionFn          = abi.NewFunction("getValidatorDescription", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.String, abi.String, abi.String, abi.String)))
	validatorElectionInfoFn         = abi.NewFunction("getValidatorElectionInfo", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Uint256), abi.Slice(abi.Bytes), abi.Uint256))
	validatorRewardRecordFn         = abi.NewFunction("getValidatorRewardRecord", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	validatorTotalPooledBNBRecordFn = abi.NewFunction("getValidatorTotalPooledBNBRecord", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	validatorUpdateTimeFn           = abi.NewFunction("getValidatorUpdateTime", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	validatorVoteAddressFn          = abi.NewFunction("getValidatorVoteAddress", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bytes))
	validatorsFn                    = abi.NewFunction("getValidators", abi.NewTypes(abi.Uint256, abi.Uint256), abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Uint256))
	isPausedFn                      = abi.NewFunction("isPaused", nil, abi.NewTypes(abi.Bool))
	nodeIDsFn                       = abi.NewFunction("getNodeIDs", abi.NewTypes(abi.Slice(abi.Address)), abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Slice(abi.Bytes32))))
	maxElectedValidatorsFn          = abi.NewFunction("maxElectedValidators", nil, abi.NewTypes(abi.Uint256))
	maxFelonyBetweenBreatheBlockFn  = abi.NewFunction("maxFelonyBetweenBreatheBlock", nil, abi.NewTypes(abi.Uint256))
	maxNodeIDsFn                    = abi.NewFunction("maxNodeIDs", nil, abi.NewTypes(abi.Uint256))
	minDelegationBNBChangeFn        = abi.NewFunction("minDelegationBNBChange", nil, abi.NewTypes(abi.Uint256))
	minSelfDelegationBNBFn          = abi.NewFunction("minSelfDelegationBNB", nil, abi.NewTypes(abi.Uint256))
	numOfJailedFn                   = abi.NewFunction("numOfJailed", nil, abi.NewTypes(abi.Uint256))
	redelegateFeeRateFn             = abi.NewFunction("redelegateFeeRate", nil, abi.NewTypes(abi.Uint256))
	transferGasLimitFn              = abi.NewFunction("transferGasLimit", nil, abi.NewTypes(abi.Uint256))
	unbondPeriodFn                  = abi.NewFunction("unbondPeriod", nil, abi.NewTypes(abi.Uint256))
	voteExpirationFn                = abi.NewFunction("voteExpiration", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Uint256))
	voteToOperatorFn                = abi.NewFunction("voteToOperator", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Address))
	delegateFn                      = abi.NewFunction("delegate", abi.NewTypes(abi.Address, abi.Bool), nil)
	undelegateFn                    = abi.NewFunction("undelegate", abi.NewTypes(abi.Address, abi.Uint256), nil)
	redelegateFn                    = abi.NewFunction("redelegate", abi.NewTypes(abi.Address, abi.Address, abi.Uint256, abi.Bool), nil)
	claimFn                         = abi.NewFunction("claim", abi.NewTypes(abi.Address, abi.Uint256), nil)
	claimBatchFn                    = abi.NewFunction("claimBatch", abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Uint256)), nil)
)

// EncodeBreatheBlockInterval returns the calldata for BREATHE_BLOCK_INTERVAL().
func EncodeBreatheBlockInterval() []byte {
	return breatheBlockIntervalFn.SelectorBytes()
}

// DecodeBreatheBlockInterval decodes the return data of BREATHE_BLOCK_INTERVAL, the seconds between breathe blocks, the day length of every reward record index.
func DecodeBreatheBlockInterval(data []byte) (*big.Int, error) {
	out, err := breatheBlockIntervalFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeBreatheBlockInterval: %w", err)
	}
	return out, nil
}

// EncodeDeadAddress returns the calldata for DEAD_ADDRESS().
func EncodeDeadAddress() []byte {
	return deadAddressFn.SelectorBytes()
}

// DecodeDeadAddress decodes the return data of DEAD_ADDRESS, the 0xdead admin of every StakeCredit proxy, which also holds each validator's locked BNB.
func DecodeDeadAddress(data []byte) (*types.Address, error) {
	out, err := deadAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeDeadAddress: %w", err)
	}
	return out, nil
}

// EncodeInitMaxNumberNodeID returns the calldata for INIT_MAX_NUMBER_NODE_ID().
func EncodeInitMaxNumberNodeID() []byte {
	return initMaxNumberNodeIDFn.SelectorBytes()
}

// DecodeInitMaxNumberNodeID decodes the return data of INIT_MAX_NUMBER_NODE_ID, the initial cap on node IDs per validator.
func DecodeInitMaxNumberNodeID(data []byte) (*big.Int, error) {
	out, err := initMaxNumberNodeIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeInitMaxNumberNodeID: %w", err)
	}
	return out, nil
}

// EncodeLockAmount returns the calldata for LOCK_AMOUNT().
func EncodeLockAmount() []byte {
	return lockAmountFn.SelectorBytes()
}

// DecodeLockAmount decodes the return data of LOCK_AMOUNT, the BNB a new validator delegates to DEAD_ADDRESS for good.
func DecodeLockAmount(data []byte) (*big.Int, error) {
	out, err := lockAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeLockAmount: %w", err)
	}
	return out, nil
}

// EncodeRedelegateFeeRateBase returns the calldata for REDELEGATE_FEE_RATE_BASE().
func EncodeRedelegateFeeRateBase() []byte {
	return redelegateFeeRateBaseFn.SelectorBytes()
}

// DecodeRedelegateFeeRateBase decodes the return data of REDELEGATE_FEE_RATE_BASE, the denominator of redelegateFeeRate.
func DecodeRedelegateFeeRateBase(data []byte) (*big.Int, error) {
	out, err := redelegateFeeRateBaseFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeRedelegateFeeRateBase: %w", err)
	}
	return out, nil
}

// EncodeAgentToOperator returns the calldata for agentToOperator(agent).
func EncodeAgentToOperator(agent *types.Address) ([]byte, error) {
	data, err := agentToOperatorFn.EncodeCall(agent)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeAgentToOperator: %w", err)
	}
	return data, nil
}

// DecodeAgentToOperator decodes the return data of agentToOperator, the operator the agent acts for, the zero address if none.
func DecodeAgentToOperator(data []byte) (*types.Address, error) {
	out, err := agentToOperatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeAgentToOperator: %w", err)
	}
	return out, nil
}

// EncodeIsBlackListed returns the calldata for blackList(account).
func EncodeIsBlackListed(account *types.Address) ([]byte, error) {
	data, err := isBlackListedFn.EncodeCall(account)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeIsBlackListed: %w", err)
	}
	return data, nil
}

// DecodeIsBlackListed decodes the return data of blackList, whether the account is barred from delegate, undelegate, redelegate and claim.
func DecodeIsBlackListed(data []byte) (bool, error) {
	out, err := isBlackListedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakehub: decodeIsBlackListed: %w", err)
	}
	return out, nil
}

// EncodeConsensusExpiration returns the calldata for consensusExpiration(consensus).
func EncodeConsensusExpiration(consensus *types.Address) ([]byte, error) {
	data, err := consensusExpirationFn.EncodeCall(consensus)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeConsensusExpiration: %w", err)
	}
	return data, nil
}

// DecodeConsensusExpiration decodes the return data of consensusExpiration, when a consensus address rotated out of use may be taken again.
func DecodeConsensusExpiration(data []byte) (*big.Int, error) {
	out, err := consensusExpirationFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeConsensusExpiration: %w", err)
	}
	return out, nil
}

// EncodeConsensusToOperator returns the calldata for consensusToOperator(consensus).
func EncodeConsensusToOperator(consensus *types.Address) ([]byte, error) {
	data, err := consensusToOperatorFn.EncodeCall(consensus)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeConsensusToOperator: %w", err)
	}
	return data, nil
}

// DecodeConsensusToOperator decodes the return data of consensusToOperator, the operator using the consensus address, the zero address if none.
func DecodeConsensusToOperator(data []byte) (*types.Address, error) {
	out, err := consensusToOperatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeConsensusToOperator: %w", err)
	}
	return out, nil
}

// EncodeDowntimeJailTime returns the calldata for downtimeJailTime().
func EncodeDowntimeJailTime() []byte {
	return downtimeJailTimeFn.SelectorBytes()
}

// DecodeDowntimeJailTime decodes the return data of downtimeJailTime, the seconds a validator stays jailed after a downtime slash.
func DecodeDowntimeJailTime(data []byte) (*big.Int, error) {
	out, err := downtimeJailTimeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeDowntimeJailTime: %w", err)
	}
	return out, nil
}

// EncodeDowntimeSlashAmount returns the calldata for downtimeSlashAmount().
func EncodeDowntimeSlashAmount() []byte {
	return downtimeSlashAmountFn.SelectorBytes()
}

// DecodeDowntimeSlashAmount decodes the return data of downtimeSlashAmount, the self-delegated BNB a downtime slash burns.
func DecodeDowntimeSlashAmount(data []byte) (*big.Int, error) {
	out, err := downtimeSlashAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeDowntimeSlashAmount: %w", err)
	}
	return out, nil
}

// EncodeFelonyJailTime returns the calldata for felonyJailTime().
func EncodeFelonyJailTime() []byte {
	return felonyJailTimeFn.SelectorBytes()
}

// DecodeFelonyJailTime decodes the return data of felonyJailTime, the seconds a validator stays jailed after a double-sign or malicious-vote slash.
func DecodeFelonyJailTime(data []byte) (*big.Int, error) {
	out, err := felonyJailTimeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeFelonyJailTime: %w", err)
	}
	return out, nil
}

// EncodeFelonySlashAmount returns the calldata for felonySlashAmount().
func EncodeFelonySlashAmount() []byte {
	return felonySlashAmountFn.SelectorBytes()
}

// DecodeFelonySlashAmount decodes the return data of felonySlashAmount, the self-delegated BNB a double-sign or malicious-vote slash burns.
func DecodeFelonySlashAmount(data []byte) (*big.Int, error) {
	out, err := felonySlashAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeFelonySlashAmount: %w", err)
	}
	return out, nil
}

// EncodeProtector returns the calldata for getProtector().
func EncodeProtector() []byte {
	return protectorFn.SelectorBytes()
}

// DecodeProtector decodes the return data of getProtector, the address allowed to pause StakeHub and edit its blacklist.
func DecodeProtector(data []byte) (*types.Address, error) {
	out, err := protectorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeProtector: %w", err)
	}
	return out, nil
}

// EncodeValidatorAgent returns the calldata for getValidatorAgent(operator).
func EncodeValidatorAgent(operator *types.Address) ([]byte, error) {
	data, err := validatorAgentFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorAgent: %w", err)
	}
	return data, nil
}

// DecodeValidatorAgent decodes the return data of getValidatorAgent, the agent that may edit the validator, the zero address if none.
func DecodeValidatorAgent(data []byte) (*types.Address, error) {
	out, err := validatorAgentFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorAgent: %w", err)
	}
	return out, nil
}

// EncodeValidatorBasicInfo returns the calldata for getValidatorBasicInfo(operator).
func EncodeValidatorBasicInfo(operator *types.Address) ([]byte, error) {
	data, err := validatorBasicInfoFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorBasicInfo: %w", err)
	}
	return data, nil
}

// DecodeValidatorBasicInfo decodes the return data of getValidatorBasicInfo, the validator's creation time and jail state.
func DecodeValidatorBasicInfo(data []byte) (*ValidatorBasicInfo, error) {
	vals, err := validatorBasicInfoFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorBasicInfo: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("stakehub: decodeValidatorBasicInfo: %d values, not 3", len(vals))
	}
	createdTime, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorBasicInfo: unexpected decoded type for createdTime: %T", vals[0])
	}
	jailed, ok := vals[1].(bool)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorBasicInfo: unexpected decoded type for jailed: %T", vals[1])
	}
	jailUntil, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorBasicInfo: unexpected decoded type for jailUntil: %T", vals[2])
	}
	return NewValidatorBasicInfo(createdTime, jailed, jailUntil), nil
}

// EncodeValidatorCommission returns the calldata for getValidatorCommission(operator).
func EncodeValidatorCommission(operator *types.Address) ([]byte, error) {
	data, err := validatorCommissionFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorCommission: %w", err)
	}
	return data, nil
}

// DecodeValidatorCommission decodes the return data of getValidatorCommission, the validator's commission rate and its bounds, in basis points of 10000.
func DecodeValidatorCommission(data []byte) (*Commission, error) {
	vals, err := validatorCommissionFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorCommission: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("stakehub: decodeValidatorCommission: %d values, not 1", len(vals))
	}
	fields, ok := vals[0].([]any)
	if !ok || len(fields) != 3 {
		return nil, fmt.Errorf("stakehub: decodeValidatorCommission: unexpected decoded type for the struct: %T", vals[0])
	}
	rate, ok := fields[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorCommission: unexpected decoded type for rate: %T", fields[0])
	}
	maxRate, ok := fields[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorCommission: unexpected decoded type for maxRate: %T", fields[1])
	}
	maxChangeRate, ok := fields[2].(uint64)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorCommission: unexpected decoded type for maxChangeRate: %T", fields[2])
	}
	return NewCommission(rate, maxRate, maxChangeRate), nil
}

// EncodeValidatorConsensusAddress returns the calldata for getValidatorConsensusAddress(operator).
func EncodeValidatorConsensusAddress(operator *types.Address) ([]byte, error) {
	data, err := validatorConsensusAddressFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorConsensusAddress: %w", err)
	}
	return data, nil
}

// DecodeValidatorConsensusAddress decodes the return data of getValidatorConsensusAddress, the validator's current consensus address.
func DecodeValidatorConsensusAddress(data []byte) (*types.Address, error) {
	out, err := validatorConsensusAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorConsensusAddress: %w", err)
	}
	return out, nil
}

// EncodeValidatorCreditContract returns the calldata for getValidatorCreditContract(operator).
func EncodeValidatorCreditContract(operator *types.Address) ([]byte, error) {
	data, err := validatorCreditContractFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorCreditContract: %w", err)
	}
	return data, nil
}

// DecodeValidatorCreditContract decodes the return data of getValidatorCreditContract, the StakeCredit contract holding the validator's delegations.
func DecodeValidatorCreditContract(data []byte) (*types.Address, error) {
	out, err := validatorCreditContractFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorCreditContract: %w", err)
	}
	return out, nil
}

// EncodeValidatorDescription returns the calldata for getValidatorDescription(operator).
func EncodeValidatorDescription(operator *types.Address) ([]byte, error) {
	data, err := validatorDescriptionFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorDescription: %w", err)
	}
	return data, nil
}

// DecodeValidatorDescription decodes the return data of getValidatorDescription, the validator's moniker, identity, website and details.
func DecodeValidatorDescription(data []byte) (*Description, error) {
	vals, err := validatorDescriptionFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: %w", err)
	}
	if len(vals) != 1 {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: %d values, not 1", len(vals))
	}
	fields, ok := vals[0].([]any)
	if !ok || len(fields) != 4 {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: unexpected decoded type for the struct: %T", vals[0])
	}
	moniker, ok := fields[0].(string)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: unexpected decoded type for moniker: %T", fields[0])
	}
	identity, ok := fields[1].(string)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: unexpected decoded type for identity: %T", fields[1])
	}
	website, ok := fields[2].(string)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: unexpected decoded type for website: %T", fields[2])
	}
	details, ok := fields[3].(string)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorDescription: unexpected decoded type for details: %T", fields[3])
	}
	return NewDescription(moniker, identity, website, details), nil
}

// EncodeValidatorElectionInfo returns the calldata for getValidatorElectionInfo(offset, limit).
func EncodeValidatorElectionInfo(offset, limit *big.Int) ([]byte, error) {
	data, err := validatorElectionInfoFn.EncodeCall(offset, limit)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorElectionInfo: %w", err)
	}
	return data, nil
}

// DecodeValidatorElectionInfo decodes the return data of getValidatorElectionInfo, a page of consensus addresses, voting powers and vote addresses, where jailed validators have zero voting power.
func DecodeValidatorElectionInfo(data []byte) (*ElectionInfo, error) {
	vals, err := validatorElectionInfoFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: %w", err)
	}
	if len(vals) != 4 {
		return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: %d values, not 4", len(vals))
	}
	consensus, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for consensusAddrs: %T", vals[0])
	}
	powers, ok := vals[1].([]any)
	if !ok || len(powers) != len(consensus) {
		return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for votingPowers: %T", vals[1])
	}
	votes, ok := vals[2].([]any)
	if !ok || len(votes) != len(consensus) {
		return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for voteAddrs: %T", vals[2])
	}
	total, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for totalLength: %T", vals[3])
	}
	out := NewElectionInfo(make([]types.Address, len(consensus)), make([]*big.Int, len(powers)), make([][]byte, len(votes)), total)
	for i := range consensus {
		address, ok := consensus[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for consensusAddrs[%d]: %T", i, consensus[i])
		}
		power, ok := powers[i].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for votingPowers[%d]: %T", i, powers[i])
		}
		vote, ok := votes[i].([]byte)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeValidatorElectionInfo: unexpected decoded type for voteAddrs[%d]: %T", i, votes[i])
		}
		out.ConsensusAddresses[i] = *address
		out.VotingPowers[i] = power
		out.VoteAddresses[i] = vote
	}
	return out, nil
}

// EncodeValidatorRewardRecord returns the calldata for getValidatorRewardRecord(operator, index).
func EncodeValidatorRewardRecord(operator *types.Address, index *big.Int) ([]byte, error) {
	data, err := validatorRewardRecordFn.EncodeCall(operator, index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorRewardRecord: %w", err)
	}
	return data, nil
}

// DecodeValidatorRewardRecord decodes the return data of getValidatorRewardRecord, the delegator reward the validator received on the indexed day.
func DecodeValidatorRewardRecord(data []byte) (*big.Int, error) {
	out, err := validatorRewardRecordFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorRewardRecord: %w", err)
	}
	return out, nil
}

// EncodeValidatorTotalPooledBNBRecord returns the calldata for getValidatorTotalPooledBNBRecord(operator, index).
func EncodeValidatorTotalPooledBNBRecord(operator *types.Address, index *big.Int) ([]byte, error) {
	data, err := validatorTotalPooledBNBRecordFn.EncodeCall(operator, index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorTotalPooledBNBRecord: %w", err)
	}
	return data, nil
}

// DecodeValidatorTotalPooledBNBRecord decodes the return data of getValidatorTotalPooledBNBRecord, the validator's pooled BNB before the indexed day's reward.
func DecodeValidatorTotalPooledBNBRecord(data []byte) (*big.Int, error) {
	out, err := validatorTotalPooledBNBRecordFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorTotalPooledBNBRecord: %w", err)
	}
	return out, nil
}

// EncodeValidatorUpdateTime returns the calldata for getValidatorUpdateTime(operator).
func EncodeValidatorUpdateTime(operator *types.Address) ([]byte, error) {
	data, err := validatorUpdateTimeFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorUpdateTime: %w", err)
	}
	return data, nil
}

// DecodeValidatorUpdateTime decodes the return data of getValidatorUpdateTime, when the validator last edited its settings.
func DecodeValidatorUpdateTime(data []byte) (*big.Int, error) {
	out, err := validatorUpdateTimeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorUpdateTime: %w", err)
	}
	return out, nil
}

// EncodeValidatorVoteAddress returns the calldata for getValidatorVoteAddress(operator).
func EncodeValidatorVoteAddress(operator *types.Address) ([]byte, error) {
	data, err := validatorVoteAddressFn.EncodeCall(operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidatorVoteAddress: %w", err)
	}
	return data, nil
}

// DecodeValidatorVoteAddress decodes the return data of getValidatorVoteAddress, the validator's BLS vote address.
func DecodeValidatorVoteAddress(data []byte) ([]byte, error) {
	out, err := validatorVoteAddressFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidatorVoteAddress: %w", err)
	}
	return out, nil
}

// EncodeValidators returns the calldata for getValidators(offset, limit).
func EncodeValidators(offset, limit *big.Int) ([]byte, error) {
	data, err := validatorsFn.EncodeCall(offset, limit)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeValidators: %w", err)
	}
	return data, nil
}

// DecodeValidators decodes the return data of getValidators, a page of operator addresses with their StakeCredit contracts and the validator count.
func DecodeValidators(data []byte) (*Validators, error) {
	vals, err := validatorsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeValidators: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("stakehub: decodeValidators: %d values, not 3", len(vals))
	}
	operators, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidators: unexpected decoded type for operatorAddrs: %T", vals[0])
	}
	credits, ok := vals[1].([]any)
	if !ok || len(credits) != len(operators) {
		return nil, fmt.Errorf("stakehub: decodeValidators: unexpected decoded type for creditAddrs: %T", vals[1])
	}
	total, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeValidators: unexpected decoded type for totalLength: %T", vals[2])
	}
	out := NewValidators(make([]types.Address, len(operators)), make([]types.Address, len(credits)), total)
	for i := range operators {
		operator, ok := operators[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeValidators: unexpected decoded type for operatorAddrs[%d]: %T", i, operators[i])
		}
		credit, ok := credits[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeValidators: unexpected decoded type for creditAddrs[%d]: %T", i, credits[i])
		}
		out.Operators[i] = *operator
		out.Credits[i] = *credit
	}
	return out, nil
}

// EncodeIsPaused returns the calldata for isPaused().
func EncodeIsPaused() []byte {
	return isPausedFn.SelectorBytes()
}

// DecodeIsPaused decodes the return data of isPaused, whether the protector paused StakeHub.
func DecodeIsPaused(data []byte) (bool, error) {
	out, err := isPausedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakehub: decodeIsPaused: %w", err)
	}
	return out, nil
}

// EncodeNodeIDs returns the calldata for getNodeIDs(operators).
func EncodeNodeIDs(operators []*types.Address) ([]byte, error) {
	data, err := nodeIDsFn.EncodeCall(operators)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeNodeIDs: %w", err)
	}
	return data, nil
}

// DecodeNodeIDs decodes the return data of getNodeIDs, each operator's consensus address and node IDs.
func DecodeNodeIDs(data []byte) (*NodeIDs, error) {
	vals, err := nodeIDsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeNodeIDs: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakehub: decodeNodeIDs: %d values, not 2", len(vals))
	}
	consensus, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("stakehub: decodeNodeIDs: unexpected decoded type for consensusAddresses: %T", vals[0])
	}
	lists, ok := vals[1].([]any)
	if !ok || len(lists) != len(consensus) {
		return nil, fmt.Errorf("stakehub: decodeNodeIDs: unexpected decoded type for nodeIDsList: %T", vals[1])
	}
	out := NewNodeIDs(make([]types.Address, len(consensus)), make([][]types.Hash, len(lists)))
	for i := range consensus {
		address, ok := consensus[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeNodeIDs: unexpected decoded type for consensusAddresses[%d]: %T", i, consensus[i])
		}
		ids, ok := lists[i].([]any)
		if !ok {
			return nil, fmt.Errorf("stakehub: decodeNodeIDs: unexpected decoded type for nodeIDsList[%d]: %T", i, lists[i])
		}
		out.ConsensusAddresses[i] = *address
		out.NodeIDs[i] = make([]types.Hash, len(ids))
		for j := range ids {
			id, ok := ids[j].([]byte)
			if !ok || len(id) != 32 {
				return nil, fmt.Errorf("stakehub: decodeNodeIDs: unexpected decoded type for nodeIDsList[%d][%d]: %T", i, j, ids[j])
			}
			out.NodeIDs[i][j] = *types.NewHashFromBytes(id)
		}
	}
	return out, nil
}

// EncodeMaxElectedValidators returns the calldata for maxElectedValidators().
func EncodeMaxElectedValidators() []byte {
	return maxElectedValidatorsFn.SelectorBytes()
}

// DecodeMaxElectedValidators decodes the return data of maxElectedValidators, the size of the elected validator set.
func DecodeMaxElectedValidators(data []byte) (*big.Int, error) {
	out, err := maxElectedValidatorsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeMaxElectedValidators: %w", err)
	}
	return out, nil
}

// EncodeMaxFelonyBetweenBreatheBlock returns the calldata for maxFelonyBetweenBreatheBlock().
func EncodeMaxFelonyBetweenBreatheBlock() []byte {
	return maxFelonyBetweenBreatheBlockFn.SelectorBytes()
}

// DecodeMaxFelonyBetweenBreatheBlock decodes the return data of maxFelonyBetweenBreatheBlock, the felony slashes allowed between two breathe blocks.
func DecodeMaxFelonyBetweenBreatheBlock(data []byte) (*big.Int, error) {
	out, err := maxFelonyBetweenBreatheBlockFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeMaxFelonyBetweenBreatheBlock: %w", err)
	}
	return out, nil
}

// EncodeMaxNodeIDs returns the calldata for maxNodeIDs().
func EncodeMaxNodeIDs() []byte {
	return maxNodeIDsFn.SelectorBytes()
}

// DecodeMaxNodeIDs decodes the return data of maxNodeIDs, the cap on node IDs per validator.
func DecodeMaxNodeIDs(data []byte) (*big.Int, error) {
	out, err := maxNodeIDsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeMaxNodeIDs: %w", err)
	}
	return out, nil
}

// EncodeMinDelegationBNBChange returns the calldata for minDelegationBNBChange().
func EncodeMinDelegationBNBChange() []byte {
	return minDelegationBNBChangeFn.SelectorBytes()
}

// DecodeMinDelegationBNBChange decodes the return data of minDelegationBNBChange, the smallest BNB a delegate or redelegate may move.
func DecodeMinDelegationBNBChange(data []byte) (*big.Int, error) {
	out, err := minDelegationBNBChangeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeMinDelegationBNBChange: %w", err)
	}
	return out, nil
}

// EncodeMinSelfDelegationBNB returns the calldata for minSelfDelegationBNB().
func EncodeMinSelfDelegationBNB() []byte {
	return minSelfDelegationBNBFn.SelectorBytes()
}

// DecodeMinSelfDelegationBNB decodes the return data of minSelfDelegationBNB, the self-delegation a validator must keep to stay unjailed.
func DecodeMinSelfDelegationBNB(data []byte) (*big.Int, error) {
	out, err := minSelfDelegationBNBFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeMinSelfDelegationBNB: %w", err)
	}
	return out, nil
}

// EncodeNumOfJailed returns the calldata for numOfJailed().
func EncodeNumOfJailed() []byte {
	return numOfJailedFn.SelectorBytes()
}

// DecodeNumOfJailed decodes the return data of numOfJailed, the number of jailed validators.
func DecodeNumOfJailed(data []byte) (*big.Int, error) {
	out, err := numOfJailedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeNumOfJailed: %w", err)
	}
	return out, nil
}

// EncodeRedelegateFeeRate returns the calldata for redelegateFeeRate().
func EncodeRedelegateFeeRate() []byte {
	return redelegateFeeRateFn.SelectorBytes()
}

// DecodeRedelegateFeeRate decodes the return data of redelegateFeeRate, the redelegate fee over REDELEGATE_FEE_RATE_BASE, paid to the destination validator's delegators.
func DecodeRedelegateFeeRate(data []byte) (*big.Int, error) {
	out, err := redelegateFeeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeRedelegateFeeRate: %w", err)
	}
	return out, nil
}

// EncodeTransferGasLimit returns the calldata for transferGasLimit().
func EncodeTransferGasLimit() []byte {
	return transferGasLimitFn.SelectorBytes()
}

// DecodeTransferGasLimit decodes the return data of transferGasLimit, the gas forwarded with claimed BNB, so a contract delegator's receive must fit in it.
func DecodeTransferGasLimit(data []byte) (*big.Int, error) {
	out, err := transferGasLimitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeTransferGasLimit: %w", err)
	}
	return out, nil
}

// EncodeUnbondPeriod returns the calldata for unbondPeriod().
func EncodeUnbondPeriod() []byte {
	return unbondPeriodFn.SelectorBytes()
}

// DecodeUnbondPeriod decodes the return data of unbondPeriod, the seconds an undelegation stays locked before it can be claimed.
func DecodeUnbondPeriod(data []byte) (*big.Int, error) {
	out, err := unbondPeriodFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeUnbondPeriod: %w", err)
	}
	return out, nil
}

// EncodeVoteExpiration returns the calldata for voteExpiration(voteAddress).
func EncodeVoteExpiration(voteAddress []byte) ([]byte, error) {
	data, err := voteExpirationFn.EncodeCall(voteAddress)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeVoteExpiration: %w", err)
	}
	return data, nil
}

// DecodeVoteExpiration decodes the return data of voteExpiration, when a vote address rotated out of use may be taken again.
func DecodeVoteExpiration(data []byte) (*big.Int, error) {
	out, err := voteExpirationFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeVoteExpiration: %w", err)
	}
	return out, nil
}

// EncodeVoteToOperator returns the calldata for voteToOperator(voteAddress).
func EncodeVoteToOperator(voteAddress []byte) ([]byte, error) {
	data, err := voteToOperatorFn.EncodeCall(voteAddress)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeVoteToOperator: %w", err)
	}
	return data, nil
}

// DecodeVoteToOperator decodes the return data of voteToOperator, the operator using the vote address, the zero address if none.
func DecodeVoteToOperator(data []byte) (*types.Address, error) {
	out, err := voteToOperatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: decodeVoteToOperator: %w", err)
	}
	return out, nil
}

// EncodeDelegate returns the calldata for delegate(operator, delegateVotePower).
func EncodeDelegate(operator *types.Address, delegateVotePower bool) ([]byte, error) {
	data, err := delegateFn.EncodeCall(operator, delegateVotePower)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeDelegate: %w", err)
	}
	return data, nil
}

// EncodeUndelegate returns the calldata for undelegate(operator, shares).
func EncodeUndelegate(operator *types.Address, shares *big.Int) ([]byte, error) {
	data, err := undelegateFn.EncodeCall(operator, shares)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeUndelegate: %w", err)
	}
	return data, nil
}

// EncodeRedelegate returns the calldata for redelegate(source, destination, shares, delegateVotePower).
func EncodeRedelegate(source, destination *types.Address, shares *big.Int, delegateVotePower bool) ([]byte, error) {
	data, err := redelegateFn.EncodeCall(source, destination, shares, delegateVotePower)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeRedelegate: %w", err)
	}
	return data, nil
}

// EncodeClaim returns the calldata for claim(operator, requestNumber).
func EncodeClaim(operator *types.Address, requestNumber *big.Int) ([]byte, error) {
	data, err := claimFn.EncodeCall(operator, requestNumber)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeClaim: %w", err)
	}
	return data, nil
}

// EncodeClaimBatch returns the calldata for claimBatch(operators, requestNumbers).
func EncodeClaimBatch(operators []*types.Address, requestNumbers []*big.Int) ([]byte, error) {
	data, err := claimBatchFn.EncodeCall(operators, requestNumbers)
	if err != nil {
		return nil, fmt.Errorf("stakehub: encodeClaimBatch: %w", err)
	}
	return data, nil
}
