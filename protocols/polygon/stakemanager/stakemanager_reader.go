package stakemanager

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IStakeManagerReader = (*StakeManagerReader)(nil)

// IStakeManagerReader is the StakeManager read surface for delegators: epochs, validators and their ValidatorShare contracts.
type IStakeManagerReader interface {
	CheckpointReward(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	NFTContract(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	NFTCounter(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	CheckpointBlockInterval(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	CurrentValidatorSetSize(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	CurrentValidatorSetTotalStake(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	DelegatedAmount(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error)
	DelegationEnabled(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (bool, error)
	DelegatorsReward(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error)
	Dynasty(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	Epoch(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	EventsHub(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	ValidatorContract(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*types.Address, error)
	ValidatorIDOf(ctx context.Context, opts *bind.CallOptions, req *ValidatorOwnerRequest) (*big.Int, error)
	Registry(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	IsValidator(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (bool, error)
	Logger(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	MinDeposit(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	OwnerOf(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*types.Address, error)
	SignerToValidator(ctx context.Context, opts *bind.CallOptions, req *SignerRequest) (*big.Int, error)
	Token(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	TokenMatic(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	TotalRewards(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	TotalRewardsLiquidated(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	TotalStaked(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	ValidatorReward(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error)
	ValidatorShareFactory(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error)
	ValidatorStake(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error)
	ValidatorState(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*ValidatorState, error)
	ValidatorThreshold(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
	Validator(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*Validator, error)
	WithdrawalDelay(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error)
}

// StakeManagerReader implements IStakeManagerReader over a Client.
type StakeManagerReader struct {
	c rpc.Client
}

// NewStakeManagerReader returns a StakeManagerReader calling contracts via c.
func NewStakeManagerReader(c rpc.Client) *StakeManagerReader {
	return &StakeManagerReader{
		c: c,
	}
}

// CheckpointReward returns the POL reward minted for each checkpoint before proposer bonus and delegator splits.
func (r *StakeManagerReader) CheckpointReward(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: checkpointReward: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCheckpointReward())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: checkpointReward: %w", MapRevertError(err))
	}

	out, err := DecodeCheckpointReward(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: checkpointReward: %w", err)
	}

	return out, nil
}

// NFTContract returns the StakingNFT whose token IDs are validator IDs.
func (r *StakeManagerReader) NFTContract(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: nFTContract: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNFTContract())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: nFTContract: %w", MapRevertError(err))
	}

	out, err := DecodeNFTContract(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: nFTContract: %w", err)
	}

	return out, nil
}

// NFTCounter returns the next validator ID, so existing IDs run from 1 below it.
func (r *StakeManagerReader) NFTCounter(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: nFTCounter: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNFTCounter())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: nFTCounter: %w", MapRevertError(err))
	}

	out, err := DecodeNFTCounter(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: nFTCounter: %w", err)
	}

	return out, nil
}

// CheckpointBlockInterval returns the Bor blocks a full-reward checkpoint covers.
func (r *StakeManagerReader) CheckpointBlockInterval(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: checkpointBlockInterval: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCheckpointBlockInterval())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: checkpointBlockInterval: %w", MapRevertError(err))
	}

	out, err := DecodeCheckpointBlockInterval(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: checkpointBlockInterval: %w", err)
	}

	return out, nil
}

// CurrentValidatorSetSize returns the number of active validators.
func (r *StakeManagerReader) CurrentValidatorSetSize(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: currentValidatorSetSize: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCurrentValidatorSetSize())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: currentValidatorSetSize: %w", MapRevertError(err))
	}

	out, err := DecodeCurrentValidatorSetSize(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: currentValidatorSetSize: %w", err)
	}

	return out, nil
}

// CurrentValidatorSetTotalStake returns the POL staked by and delegated to active validators.
func (r *StakeManagerReader) CurrentValidatorSetTotalStake(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: currentValidatorSetTotalStake: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCurrentValidatorSetTotalStake())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: currentValidatorSetTotalStake: %w", MapRevertError(err))
	}

	out, err := DecodeCurrentValidatorSetTotalStake(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: currentValidatorSetTotalStake: %w", err)
	}

	return out, nil
}

// DelegatedAmount returns the POL delegated to the validator, excluding its own stake.
func (r *StakeManagerReader) DelegatedAmount(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: delegatedAmount: %w", err)
	}

	calldata, err := EncodeDelegatedAmount(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: delegatedAmount: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: delegatedAmount: %w", MapRevertError(err))
	}

	out, err := DecodeDelegatedAmount(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: delegatedAmount: %w", err)
	}

	return out, nil
}

// DelegationEnabled returns whether governance allows delegation at all.
func (r *StakeManagerReader) DelegationEnabled(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakemanager: delegationEnabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDelegationEnabled())
	if err != nil {
		return false, fmt.Errorf("stakemanager: delegationEnabled: %w", MapRevertError(err))
	}

	out, err := DecodeDelegationEnabled(data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: delegationEnabled: %w", err)
	}

	return out, nil
}

// DelegatorsReward returns the validator's delegator reward not yet pulled into its ValidatorShare.
func (r *StakeManagerReader) DelegatorsReward(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: delegatorsReward: %w", err)
	}

	calldata, err := EncodeDelegatorsReward(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: delegatorsReward: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: delegatorsReward: %w", MapRevertError(err))
	}

	out, err := DecodeDelegatorsReward(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: delegatorsReward: %w", err)
	}

	return out, nil
}

// Dynasty returns the epochs between a validator's unstake and its deactivation.
func (r *StakeManagerReader) Dynasty(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: dynasty: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeDynasty())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: dynasty: %w", MapRevertError(err))
	}

	out, err := DecodeDynasty(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: dynasty: %w", err)
	}

	return out, nil
}

// Epoch returns the current checkpoint epoch, which unbond withdrawEpochs count against.
func (r *StakeManagerReader) Epoch(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: epoch: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEpoch())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: epoch: %w", MapRevertError(err))
	}

	out, err := DecodeEpoch(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: epoch: %w", err)
	}

	return out, nil
}

// EventsHub returns the EventsHub that logs ShareBurnedWithId, DelegatorUnstakeWithId and SharesTransfer.
func (r *StakeManagerReader) EventsHub(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: eventsHub: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEventsHub())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: eventsHub: %w", MapRevertError(err))
	}

	out, err := DecodeEventsHub(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: eventsHub: %w", err)
	}

	return out, nil
}

// ValidatorContract returns the validator's ValidatorShare, the zero address if delegation was never enabled for it.
func (r *StakeManagerReader) ValidatorContract(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorContract: %w", err)
	}

	calldata, err := EncodeValidatorContract(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorContract: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorContract: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorContract(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorContract: %w", err)
	}

	return out, nil
}

// ValidatorIDOf returns the validator ID of the owner's staking NFT, reverting if the owner has none.
func (r *StakeManagerReader) ValidatorIDOf(ctx context.Context, opts *bind.CallOptions, req *ValidatorOwnerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorIDOf: %w", err)
	}

	calldata, err := EncodeValidatorIDOf(req.Owner)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorIDOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorIDOf: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorIDOf(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorIDOf: %w", err)
	}

	return out, nil
}

// Registry returns the Registry that maps contract names such as pol and eventsHub to addresses.
func (r *StakeManagerReader) Registry(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: registry: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRegistry())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: registry: %w", MapRevertError(err))
	}

	out, err := DecodeRegistry(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: registry: %w", err)
	}

	return out, nil
}

// IsValidator returns whether the validator is active and not jailed.
func (r *StakeManagerReader) IsValidator(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("stakemanager: isValidator: %w", err)
	}

	calldata, err := EncodeIsValidator(req.ValidatorID)
	if err != nil {
		return false, fmt.Errorf("stakemanager: isValidator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("stakemanager: isValidator: %w", MapRevertError(err))
	}

	out, err := DecodeIsValidator(data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: isValidator: %w", err)
	}

	return out, nil
}

// Logger returns the StakingInfo logger that emits ShareMinted, DelegatorClaimedRewards and the other staking events.
func (r *StakeManagerReader) Logger(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: logger: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLogger())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: logger: %w", MapRevertError(err))
	}

	out, err := DecodeLogger(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: logger: %w", err)
	}

	return out, nil
}

// MinDeposit returns the smallest self-stake a validator may start with.
func (r *StakeManagerReader) MinDeposit(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: minDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinDeposit())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: minDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeMinDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: minDeposit: %w", err)
	}

	return out, nil
}

// OwnerOf returns the holder of the validator's staking NFT.
func (r *StakeManagerReader) OwnerOf(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: ownerOf: %w", err)
	}

	calldata, err := EncodeOwnerOf(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: ownerOf: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: ownerOf: %w", MapRevertError(err))
	}

	out, err := DecodeOwnerOf(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: ownerOf: %w", err)
	}

	return out, nil
}

// SignerToValidator returns the validator ID the signer signs for, zero if none.
func (r *StakeManagerReader) SignerToValidator(ctx context.Context, opts *bind.CallOptions, req *SignerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: signerToValidator: %w", err)
	}

	calldata, err := EncodeSignerToValidator(req.Signer)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: signerToValidator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: signerToValidator: %w", MapRevertError(err))
	}

	out, err := DecodeSignerToValidator(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: signerToValidator: %w", err)
	}

	return out, nil
}

// Token returns the POL token that delegations and rewards move in.
func (r *StakeManagerReader) Token(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: token: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeToken())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: token: %w", MapRevertError(err))
	}

	out, err := DecodeToken(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: token: %w", err)
	}

	return out, nil
}

// TokenMatic returns the legacy MATIC token the old entry points still accept.
func (r *StakeManagerReader) TokenMatic(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: tokenMatic: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTokenMatic())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: tokenMatic: %w", MapRevertError(err))
	}

	out, err := DecodeTokenMatic(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: tokenMatic: %w", err)
	}

	return out, nil
}

// TotalRewards returns the checkpoint rewards accrued so far.
func (r *StakeManagerReader) TotalRewards(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: totalRewards: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalRewards())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalRewards: %w", MapRevertError(err))
	}

	out, err := DecodeTotalRewards(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalRewards: %w", err)
	}

	return out, nil
}

// TotalRewardsLiquidated returns the rewards already paid out.
func (r *StakeManagerReader) TotalRewardsLiquidated(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: totalRewardsLiquidated: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalRewardsLiquidated())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalRewardsLiquidated: %w", MapRevertError(err))
	}

	out, err := DecodeTotalRewardsLiquidated(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalRewardsLiquidated: %w", err)
	}

	return out, nil
}

// TotalStaked returns the POL staked by and delegated to every validator.
func (r *StakeManagerReader) TotalStaked(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: totalStaked: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTotalStaked())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalStaked: %w", MapRevertError(err))
	}

	out, err := DecodeTotalStaked(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: totalStaked: %w", err)
	}

	return out, nil
}

// ValidatorReward returns the validator's own unclaimed reward.
func (r *StakeManagerReader) ValidatorReward(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorReward: %w", err)
	}

	calldata, err := EncodeValidatorReward(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorReward: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorReward: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorReward(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorReward: %w", err)
	}

	return out, nil
}

// ValidatorShareFactory returns the factory that deploys each validator's ValidatorShare proxy.
func (r *StakeManagerReader) ValidatorShareFactory(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorShareFactory: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeValidatorShareFactory())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorShareFactory: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorShareFactory(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorShareFactory: %w", err)
	}

	return out, nil
}

// ValidatorStake returns the validator's own stake, excluding delegations.
func (r *StakeManagerReader) ValidatorStake(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorStake: %w", err)
	}

	calldata, err := EncodeValidatorStake(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorStake: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorStake: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorStake(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorStake: %w", err)
	}

	return out, nil
}

// ValidatorState returns the total stake and staker count of the validator set.
func (r *StakeManagerReader) ValidatorState(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*ValidatorState, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorState: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeValidatorState())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorState: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorState(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorState: %w", err)
	}

	return out, nil
}

// ValidatorThreshold returns the maximum number of validators.
func (r *StakeManagerReader) ValidatorThreshold(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validatorThreshold: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeValidatorThreshold())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorThreshold: %w", MapRevertError(err))
	}

	out, err := DecodeValidatorThreshold(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validatorThreshold: %w", err)
	}

	return out, nil
}

// Validator returns the validator's stake, epochs, signer, ValidatorShare, status, commission and reward state.
func (r *StakeManagerReader) Validator(ctx context.Context, opts *bind.CallOptions, req *ValidatorIDRequest) (*Validator, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: validator: %w", err)
	}

	calldata, err := EncodeValidator(req.ValidatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validator: %w", MapRevertError(err))
	}

	out, err := DecodeValidator(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: validator: %w", err)
	}

	return out, nil
}

// WithdrawalDelay returns the epochs an unbond waits after its withdrawEpoch before it can be claimed.
func (r *StakeManagerReader) WithdrawalDelay(ctx context.Context, opts *bind.CallOptions, req *StakeManagerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawalDelay: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWithdrawalDelay())
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawalDelay: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawalDelay(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: withdrawalDelay: %w", err)
	}

	return out, nil
}
