package stakehub

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeHubReader = (*StakeHubReader)(nil)

// IStakeHubReader is the StakeHub read surface: parameters, validators and delegation simulations.
type IStakeHubReader interface {
	BreatheBlockInterval(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	DeadAddress(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*types.Address, error)
	InitMaxNumberNodeID(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	LockAmount(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	RedelegateFeeRateBase(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	AgentToOperator(ctx context.Context, opts *bind.CallOptions, req *AgentRequest) (*types.Address, error)
	IsBlackListed(ctx context.Context, opts *bind.CallOptions, req *BlackListRequest) (bool, error)
	ConsensusExpiration(ctx context.Context, opts *bind.CallOptions, req *ConsensusRequest) (*big.Int, error)
	ConsensusToOperator(ctx context.Context, opts *bind.CallOptions, req *ConsensusRequest) (*types.Address, error)
	DowntimeJailTime(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	DowntimeSlashAmount(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	FelonyJailTime(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	FelonySlashAmount(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	Protector(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*types.Address, error)
	ValidatorAgent(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*types.Address, error)
	ValidatorBasicInfo(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*ValidatorBasicInfo, error)
	ValidatorCommission(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*Commission, error)
	ValidatorConsensusAddress(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*types.Address, error)
	ValidatorCreditContract(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*types.Address, error)
	ValidatorDescription(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*Description, error)
	ValidatorElectionInfo(ctx context.Context, opts *bind.CallOptions, req *PageRequest) (*ElectionInfo, error)
	ValidatorRewardRecord(ctx context.Context, opts *bind.CallOptions, req *ValidatorRecordRequest) (*big.Int, error)
	ValidatorTotalPooledBNBRecord(ctx context.Context, opts *bind.CallOptions, req *ValidatorRecordRequest) (*big.Int, error)
	ValidatorUpdateTime(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*big.Int, error)
	ValidatorVoteAddress(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) ([]byte, error)
	Validators(ctx context.Context, opts *bind.CallOptions, req *PageRequest) (*Validators, error)
	IsPaused(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (bool, error)
	NodeIDs(ctx context.Context, opts *bind.CallOptions, req *NodeIDsRequest) (*NodeIDs, error)
	MaxElectedValidators(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	MaxFelonyBetweenBreatheBlock(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	MaxNodeIDs(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	MinDelegationBNBChange(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	MinSelfDelegationBNB(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	NumOfJailed(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	RedelegateFeeRate(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	TransferGasLimit(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	UnbondPeriod(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error)
	VoteExpiration(ctx context.Context, opts *bind.CallOptions, req *VoteAddressRequest) (*big.Int, error)
	VoteToOperator(ctx context.Context, opts *bind.CallOptions, req *VoteAddressRequest) (*types.Address, error)
	CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error
	CallUndelegate(ctx context.Context, opts *bind.CallOptions, req *UndelegateRequest) error
	CallRedelegate(ctx context.Context, opts *bind.CallOptions, req *RedelegateRequest) error
	CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) error
	CallClaimBatch(ctx context.Context, opts *bind.CallOptions, req *ClaimBatchRequest) error
}

// StakeHubReader implements IStakeHubReader over a Client.
type StakeHubReader struct {
	c rpc.Client
}

// NewStakeHubReader returns a StakeHubReader calling contracts via c.
func NewStakeHubReader(c rpc.Client) *StakeHubReader {
	return &StakeHubReader{
		c: c,
	}
}

// BreatheBlockInterval returns the seconds between breathe blocks, the day length of every reward record index.
func (r *StakeHubReader) BreatheBlockInterval(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: breatheBlockInterval: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBreatheBlockInterval())
	if err != nil {
		return nil, fmt.Errorf("stakehub: breatheBlockInterval: %w", MapRevertError(err))
	}

	out, err := DecodeBreatheBlockInterval(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: breatheBlockInterval: %w", err)
	}

	return out, nil
}

// DeadAddress returns the 0xdead admin of every StakeCredit proxy, which also holds each validator's locked BNB.
func (r *StakeHubReader) DeadAddress(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: deadAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDeadAddress())
	if err != nil {
		return nil, fmt.Errorf("stakehub: deadAddress: %w", MapRevertError(err))
	}

	out, err := DecodeDeadAddress(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: deadAddress: %w", err)
	}

	return out, nil
}

// InitMaxNumberNodeID returns the initial cap on node IDs per validator.
func (r *StakeHubReader) InitMaxNumberNodeID(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: initMaxNumberNodeID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeInitMaxNumberNodeID())
	if err != nil {
		return nil, fmt.Errorf("stakehub: initMaxNumberNodeID: %w", MapRevertError(err))
	}

	out, err := DecodeInitMaxNumberNodeID(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: initMaxNumberNodeID: %w", err)
	}

	return out, nil
}

// LockAmount returns the BNB a new validator delegates to DEAD_ADDRESS for good.
func (r *StakeHubReader) LockAmount(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: lockAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLockAmount())
	if err != nil {
		return nil, fmt.Errorf("stakehub: lockAmount: %w", MapRevertError(err))
	}

	out, err := DecodeLockAmount(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: lockAmount: %w", err)
	}

	return out, nil
}

// RedelegateFeeRateBase returns the denominator of redelegateFeeRate.
func (r *StakeHubReader) RedelegateFeeRateBase(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: redelegateFeeRateBase: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRedelegateFeeRateBase())
	if err != nil {
		return nil, fmt.Errorf("stakehub: redelegateFeeRateBase: %w", MapRevertError(err))
	}

	out, err := DecodeRedelegateFeeRateBase(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: redelegateFeeRateBase: %w", err)
	}

	return out, nil
}

// AgentToOperator returns the operator the agent acts for, the zero address if none.
func (r *StakeHubReader) AgentToOperator(ctx context.Context, opts *bind.CallOptions, req *AgentRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: agentToOperator: %w", err)
	}

	calldata, err := EncodeAgentToOperator(req.Agent)
	if err != nil {
		return nil, fmt.Errorf("stakehub: agentToOperator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: agentToOperator: %w", MapRevertError(err))
	}

	out, err := DecodeAgentToOperator(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: agentToOperator: %w", err)
	}

	return out, nil
}

// IsBlackListed returns whether the account is barred from delegate, undelegate, redelegate and claim.
func (r *StakeHubReader) IsBlackListed(ctx context.Context, opts *bind.CallOptions, req *BlackListRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakehub: isBlackListed: %w", err)
	}

	calldata, err := EncodeIsBlackListed(req.Account)
	if err != nil {
		return false, fmt.Errorf("stakehub: isBlackListed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("stakehub: isBlackListed: %w", MapRevertError(err))
	}

	out, err := DecodeIsBlackListed(data)
	if err != nil {
		return false, fmt.Errorf("stakehub: isBlackListed: %w", err)
	}

	return out, nil
}

// ConsensusExpiration returns when a consensus address rotated out of use may be taken again.
func (r *StakeHubReader) ConsensusExpiration(ctx context.Context, opts *bind.CallOptions, req *ConsensusRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: consensusExpiration: %w", err)
	}

	calldata, err := EncodeConsensusExpiration(req.Consensus)
	if err != nil {
		return nil, fmt.Errorf("stakehub: consensusExpiration: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: consensusExpiration: %w", MapRevertError(err))
	}

	out, err := DecodeConsensusExpiration(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: consensusExpiration: %w", err)
	}

	return out, nil
}

// ConsensusToOperator returns the operator using the consensus address, the zero address if none.
func (r *StakeHubReader) ConsensusToOperator(ctx context.Context, opts *bind.CallOptions, req *ConsensusRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: consensusToOperator: %w", err)
	}

	calldata, err := EncodeConsensusToOperator(req.Consensus)
	if err != nil {
		return nil, fmt.Errorf("stakehub: consensusToOperator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: consensusToOperator: %w", MapRevertError(err))
	}

	out, err := DecodeConsensusToOperator(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: consensusToOperator: %w", err)
	}

	return out, nil
}

// DowntimeJailTime returns the seconds a validator stays jailed after a downtime slash.
func (r *StakeHubReader) DowntimeJailTime(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: downtimeJailTime: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDowntimeJailTime())
	if err != nil {
		return nil, fmt.Errorf("stakehub: downtimeJailTime: %w", MapRevertError(err))
	}

	out, err := DecodeDowntimeJailTime(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: downtimeJailTime: %w", err)
	}

	return out, nil
}

// DowntimeSlashAmount returns the self-delegated BNB a downtime slash burns.
func (r *StakeHubReader) DowntimeSlashAmount(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: downtimeSlashAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDowntimeSlashAmount())
	if err != nil {
		return nil, fmt.Errorf("stakehub: downtimeSlashAmount: %w", MapRevertError(err))
	}

	out, err := DecodeDowntimeSlashAmount(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: downtimeSlashAmount: %w", err)
	}

	return out, nil
}

// FelonyJailTime returns the seconds a validator stays jailed after a double-sign or malicious-vote slash.
func (r *StakeHubReader) FelonyJailTime(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: felonyJailTime: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFelonyJailTime())
	if err != nil {
		return nil, fmt.Errorf("stakehub: felonyJailTime: %w", MapRevertError(err))
	}

	out, err := DecodeFelonyJailTime(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: felonyJailTime: %w", err)
	}

	return out, nil
}

// FelonySlashAmount returns the self-delegated BNB a double-sign or malicious-vote slash burns.
func (r *StakeHubReader) FelonySlashAmount(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: felonySlashAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFelonySlashAmount())
	if err != nil {
		return nil, fmt.Errorf("stakehub: felonySlashAmount: %w", MapRevertError(err))
	}

	out, err := DecodeFelonySlashAmount(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: felonySlashAmount: %w", err)
	}

	return out, nil
}

// Protector returns the address allowed to pause StakeHub and edit its blacklist.
func (r *StakeHubReader) Protector(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: protector: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeProtector())
	if err != nil {
		return nil, fmt.Errorf("stakehub: protector: %w", MapRevertError(err))
	}

	out, err := DecodeProtector(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: protector: %w", err)
	}

	return out, nil
}

// ValidatorAgent returns the agent that may edit the validator, the zero address if none.
func (r *StakeHubReader) ValidatorAgent(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorAgent: %w", err)
	}

	calldata, err := EncodeValidatorAgent(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorAgent: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorAgent: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorAgent(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorAgent: %w", err)
	}

	return out, nil
}

// ValidatorBasicInfo returns the validator's creation time and jail state.
func (r *StakeHubReader) ValidatorBasicInfo(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*ValidatorBasicInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorBasicInfo: %w", err)
	}

	calldata, err := EncodeValidatorBasicInfo(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorBasicInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorBasicInfo: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorBasicInfo(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorBasicInfo: %w", err)
	}

	return out, nil
}

// ValidatorCommission returns the validator's commission rate and its bounds, in basis points of 10000.
func (r *StakeHubReader) ValidatorCommission(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*Commission, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorCommission: %w", err)
	}

	calldata, err := EncodeValidatorCommission(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorCommission: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorCommission: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorCommission(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorCommission: %w", err)
	}

	return out, nil
}

// ValidatorConsensusAddress returns the validator's current consensus address.
func (r *StakeHubReader) ValidatorConsensusAddress(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorConsensusAddress: %w", err)
	}

	calldata, err := EncodeValidatorConsensusAddress(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorConsensusAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorConsensusAddress: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorConsensusAddress(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorConsensusAddress: %w", err)
	}

	return out, nil
}

// ValidatorCreditContract returns the StakeCredit contract holding the validator's delegations.
func (r *StakeHubReader) ValidatorCreditContract(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorCreditContract: %w", err)
	}

	calldata, err := EncodeValidatorCreditContract(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorCreditContract: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorCreditContract: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorCreditContract(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorCreditContract: %w", err)
	}

	return out, nil
}

// ValidatorDescription returns the validator's moniker, identity, website and details.
func (r *StakeHubReader) ValidatorDescription(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*Description, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorDescription: %w", err)
	}

	calldata, err := EncodeValidatorDescription(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorDescription: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorDescription: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorDescription(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorDescription: %w", err)
	}

	return out, nil
}

// ValidatorElectionInfo returns a page of consensus addresses, voting powers and vote addresses, where jailed validators have zero voting power.
func (r *StakeHubReader) ValidatorElectionInfo(ctx context.Context, opts *bind.CallOptions, req *PageRequest) (*ElectionInfo, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorElectionInfo: %w", err)
	}

	calldata, err := EncodeValidatorElectionInfo(req.Offset, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorElectionInfo: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorElectionInfo: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorElectionInfo(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorElectionInfo: %w", err)
	}

	return out, nil
}

// ValidatorRewardRecord returns the delegator reward the validator received on the indexed day.
func (r *StakeHubReader) ValidatorRewardRecord(ctx context.Context, opts *bind.CallOptions, req *ValidatorRecordRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorRewardRecord: %w", err)
	}

	calldata, err := EncodeValidatorRewardRecord(req.Operator, req.Index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorRewardRecord: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorRewardRecord: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorRewardRecord(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorRewardRecord: %w", err)
	}

	return out, nil
}

// ValidatorTotalPooledBNBRecord returns the validator's pooled BNB before the indexed day's reward.
func (r *StakeHubReader) ValidatorTotalPooledBNBRecord(ctx context.Context, opts *bind.CallOptions, req *ValidatorRecordRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorTotalPooledBNBRecord: %w", err)
	}

	calldata, err := EncodeValidatorTotalPooledBNBRecord(req.Operator, req.Index)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorTotalPooledBNBRecord: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorTotalPooledBNBRecord: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorTotalPooledBNBRecord(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorTotalPooledBNBRecord: %w", err)
	}

	return out, nil
}

// ValidatorUpdateTime returns when the validator last edited its settings.
func (r *StakeHubReader) ValidatorUpdateTime(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorUpdateTime: %w", err)
	}

	calldata, err := EncodeValidatorUpdateTime(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorUpdateTime: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorUpdateTime: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorUpdateTime(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorUpdateTime: %w", err)
	}

	return out, nil
}

// ValidatorVoteAddress returns the validator's BLS vote address.
func (r *StakeHubReader) ValidatorVoteAddress(ctx context.Context, opts *bind.CallOptions, req *ValidatorRequest) ([]byte, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validatorVoteAddress: %w", err)
	}

	calldata, err := EncodeValidatorVoteAddress(req.Operator)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorVoteAddress: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorVoteAddress: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorVoteAddress(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validatorVoteAddress: %w", err)
	}

	return out, nil
}

// Validators returns a page of operator addresses with their StakeCredit contracts and the validator count.
func (r *StakeHubReader) Validators(ctx context.Context, opts *bind.CallOptions, req *PageRequest) (*Validators, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: validators: %w", err)
	}

	calldata, err := EncodeValidators(req.Offset, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validators: %w", MapRevertError(err))
	}

	out, err := DecodeValidators(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: validators: %w", err)
	}

	return out, nil
}

// IsPaused returns whether the protector paused StakeHub.
func (r *StakeHubReader) IsPaused(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakehub: isPaused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsPaused())
	if err != nil {
		return false, fmt.Errorf("stakehub: isPaused: %w", MapRevertError(err))
	}

	out, err := DecodeIsPaused(data)
	if err != nil {
		return false, fmt.Errorf("stakehub: isPaused: %w", err)
	}

	return out, nil
}

// NodeIDs returns each operator's consensus address and node IDs.
func (r *StakeHubReader) NodeIDs(ctx context.Context, opts *bind.CallOptions, req *NodeIDsRequest) (*NodeIDs, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: nodeIDs: %w", err)
	}

	calldata, err := EncodeNodeIDs(req.Operators)
	if err != nil {
		return nil, fmt.Errorf("stakehub: nodeIDs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: nodeIDs: %w", MapRevertError(err))
	}

	out, err := DecodeNodeIDs(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: nodeIDs: %w", err)
	}

	return out, nil
}

// MaxElectedValidators returns the size of the elected validator set.
func (r *StakeHubReader) MaxElectedValidators(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: maxElectedValidators: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxElectedValidators())
	if err != nil {
		return nil, fmt.Errorf("stakehub: maxElectedValidators: %w", MapRevertError(err))
	}

	out, err := DecodeMaxElectedValidators(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: maxElectedValidators: %w", err)
	}

	return out, nil
}

// MaxFelonyBetweenBreatheBlock returns the felony slashes allowed between two breathe blocks.
func (r *StakeHubReader) MaxFelonyBetweenBreatheBlock(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: maxFelonyBetweenBreatheBlock: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxFelonyBetweenBreatheBlock())
	if err != nil {
		return nil, fmt.Errorf("stakehub: maxFelonyBetweenBreatheBlock: %w", MapRevertError(err))
	}

	out, err := DecodeMaxFelonyBetweenBreatheBlock(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: maxFelonyBetweenBreatheBlock: %w", err)
	}

	return out, nil
}

// MaxNodeIDs returns the cap on node IDs per validator.
func (r *StakeHubReader) MaxNodeIDs(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: maxNodeIDs: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMaxNodeIDs())
	if err != nil {
		return nil, fmt.Errorf("stakehub: maxNodeIDs: %w", MapRevertError(err))
	}

	out, err := DecodeMaxNodeIDs(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: maxNodeIDs: %w", err)
	}

	return out, nil
}

// MinDelegationBNBChange returns the smallest BNB a delegate or redelegate may move.
func (r *StakeHubReader) MinDelegationBNBChange(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: minDelegationBNBChange: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinDelegationBNBChange())
	if err != nil {
		return nil, fmt.Errorf("stakehub: minDelegationBNBChange: %w", MapRevertError(err))
	}

	out, err := DecodeMinDelegationBNBChange(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: minDelegationBNBChange: %w", err)
	}

	return out, nil
}

// MinSelfDelegationBNB returns the self-delegation a validator must keep to stay unjailed.
func (r *StakeHubReader) MinSelfDelegationBNB(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: minSelfDelegationBNB: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinSelfDelegationBNB())
	if err != nil {
		return nil, fmt.Errorf("stakehub: minSelfDelegationBNB: %w", MapRevertError(err))
	}

	out, err := DecodeMinSelfDelegationBNB(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: minSelfDelegationBNB: %w", err)
	}

	return out, nil
}

// NumOfJailed returns the number of jailed validators.
func (r *StakeHubReader) NumOfJailed(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: numOfJailed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNumOfJailed())
	if err != nil {
		return nil, fmt.Errorf("stakehub: numOfJailed: %w", MapRevertError(err))
	}

	out, err := DecodeNumOfJailed(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: numOfJailed: %w", err)
	}

	return out, nil
}

// RedelegateFeeRate returns the redelegate fee over REDELEGATE_FEE_RATE_BASE, paid to the destination validator's delegators.
func (r *StakeHubReader) RedelegateFeeRate(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: redelegateFeeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRedelegateFeeRate())
	if err != nil {
		return nil, fmt.Errorf("stakehub: redelegateFeeRate: %w", MapRevertError(err))
	}

	out, err := DecodeRedelegateFeeRate(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: redelegateFeeRate: %w", err)
	}

	return out, nil
}

// TransferGasLimit returns the gas forwarded with claimed BNB, so a contract delegator's receive must fit in it.
func (r *StakeHubReader) TransferGasLimit(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: transferGasLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTransferGasLimit())
	if err != nil {
		return nil, fmt.Errorf("stakehub: transferGasLimit: %w", MapRevertError(err))
	}

	out, err := DecodeTransferGasLimit(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: transferGasLimit: %w", err)
	}

	return out, nil
}

// UnbondPeriod returns the seconds an undelegation stays locked before it can be claimed.
func (r *StakeHubReader) UnbondPeriod(ctx context.Context, opts *bind.CallOptions, req *StakeHubRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: unbondPeriod: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUnbondPeriod())
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondPeriod: %w", MapRevertError(err))
	}

	out, err := DecodeUnbondPeriod(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: unbondPeriod: %w", err)
	}

	return out, nil
}

// VoteExpiration returns when a vote address rotated out of use may be taken again.
func (r *StakeHubReader) VoteExpiration(ctx context.Context, opts *bind.CallOptions, req *VoteAddressRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: voteExpiration: %w", err)
	}

	calldata, err := EncodeVoteExpiration(req.VoteAddress)
	if err != nil {
		return nil, fmt.Errorf("stakehub: voteExpiration: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: voteExpiration: %w", MapRevertError(err))
	}

	out, err := DecodeVoteExpiration(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: voteExpiration: %w", err)
	}

	return out, nil
}

// VoteToOperator returns the operator using the vote address, the zero address if none.
func (r *StakeHubReader) VoteToOperator(ctx context.Context, opts *bind.CallOptions, req *VoteAddressRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakehub: voteToOperator: %w", err)
	}

	calldata, err := EncodeVoteToOperator(req.VoteAddress)
	if err != nil {
		return nil, fmt.Errorf("stakehub: voteToOperator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakehub: voteToOperator: %w", MapRevertError(err))
	}

	out, err := DecodeVoteToOperator(data)
	if err != nil {
		return nil, fmt.Errorf("stakehub: voteToOperator: %w", err)
	}

	return out, nil
}

// CallDelegate simulates Delegate with msg.value set to req.Amount, so opts.Value must be nil, and returns nil when it would succeed.
func (r *StakeHubReader) CallDelegate(ctx context.Context, opts *bind.CallOptions, req *DelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakehub: callDelegate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakehub: callDelegate: %w: opts.From is unset, and StakeHub acts for msg.sender", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return fmt.Errorf("stakehub: callDelegate: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDelegate(req.Operator, req.DelegateVotePower)
	if err != nil {
		return fmt.Errorf("stakehub: callDelegate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, calldata); err != nil {
		return fmt.Errorf("stakehub: callDelegate: %w", MapRevertError(err))
	}

	return nil
}

// CallUndelegate simulates Undelegate from opts.From and returns nil when it would succeed.
func (r *StakeHubReader) CallUndelegate(ctx context.Context, opts *bind.CallOptions, req *UndelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakehub: callUndelegate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakehub: callUndelegate: %w: opts.From is unset, and StakeHub acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakehub: callUndelegate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUndelegate(req.Operator, req.Shares)
	if err != nil {
		return fmt.Errorf("stakehub: callUndelegate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("stakehub: callUndelegate: %w", MapRevertError(err))
	}

	return nil
}

// CallRedelegate simulates Redelegate from opts.From and returns nil when it would succeed.
func (r *StakeHubReader) CallRedelegate(ctx context.Context, opts *bind.CallOptions, req *RedelegateRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakehub: callRedelegate: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakehub: callRedelegate: %w: opts.From is unset, and StakeHub acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakehub: callRedelegate: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeRedelegate(req.Source, req.Destination, req.Shares, req.DelegateVotePower)
	if err != nil {
		return fmt.Errorf("stakehub: callRedelegate: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("stakehub: callRedelegate: %w", MapRevertError(err))
	}

	return nil
}

// CallClaim simulates Claim from opts.From and returns nil when it would succeed.
func (r *StakeHubReader) CallClaim(ctx context.Context, opts *bind.CallOptions, req *ClaimRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakehub: callClaim: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakehub: callClaim: %w: opts.From is unset, and StakeHub acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakehub: callClaim: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaim(req.Operator, req.RequestNumber)
	if err != nil {
		return fmt.Errorf("stakehub: callClaim: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("stakehub: callClaim: %w", MapRevertError(err))
	}

	return nil
}

// CallClaimBatch simulates ClaimBatch from opts.From and returns nil when it would succeed.
func (r *StakeHubReader) CallClaimBatch(ctx context.Context, opts *bind.CallOptions, req *ClaimBatchRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("stakehub: callClaimBatch: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("stakehub: callClaimBatch: %w: opts.From is unset, and StakeHub acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("stakehub: callClaimBatch: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeClaimBatch(req.Operators, req.RequestNumbers)
	if err != nil {
		return fmt.Errorf("stakehub: callClaimBatch: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("stakehub: callClaimBatch: %w", MapRevertError(err))
	}

	return nil
}
