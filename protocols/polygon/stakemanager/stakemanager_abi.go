package stakemanager

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from StakeManager that delegators read, without the validator-operator and governance ones.
var (
	checkpointRewardFn              = abi.NewFunction("CHECKPOINT_REWARD", nil, abi.NewTypes(abi.Uint256))
	nFTContractFn                   = abi.NewFunction("NFTContract", nil, abi.NewTypes(abi.Address))
	nFTCounterFn                    = abi.NewFunction("NFTCounter", nil, abi.NewTypes(abi.Uint256))
	checkpointBlockIntervalFn       = abi.NewFunction("checkPointBlockInterval", nil, abi.NewTypes(abi.Uint256))
	currentValidatorSetSizeFn       = abi.NewFunction("currentValidatorSetSize", nil, abi.NewTypes(abi.Uint256))
	currentValidatorSetTotalStakeFn = abi.NewFunction("currentValidatorSetTotalStake", nil, abi.NewTypes(abi.Uint256))
	delegatedAmountFn               = abi.NewFunction("delegatedAmount", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	delegationEnabledFn             = abi.NewFunction("delegationEnabled", nil, abi.NewTypes(abi.Bool))
	delegatorsRewardFn              = abi.NewFunction("delegatorsReward", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	dynastyFn                       = abi.NewFunction("dynasty", nil, abi.NewTypes(abi.Uint256))
	epochFn                         = abi.NewFunction("epoch", nil, abi.NewTypes(abi.Uint256))
	eventsHubFn                     = abi.NewFunction("eventsHub", nil, abi.NewTypes(abi.Address))
	validatorContractFn             = abi.NewFunction("getValidatorContract", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	validatorIDOfFn                 = abi.NewFunction("getValidatorId", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	registryFn                      = abi.NewFunction("getRegistry", nil, abi.NewTypes(abi.Address))
	isValidatorFn                   = abi.NewFunction("isValidator", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	loggerFn                        = abi.NewFunction("logger", nil, abi.NewTypes(abi.Address))
	minDepositFn                    = abi.NewFunction("minDeposit", nil, abi.NewTypes(abi.Uint256))
	ownerOfFn                       = abi.NewFunction("ownerOf", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address))
	signerToValidatorFn             = abi.NewFunction("signerToValidator", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	tokenFn                         = abi.NewFunction("token", nil, abi.NewTypes(abi.Address))
	tokenMaticFn                    = abi.NewFunction("tokenMatic", nil, abi.NewTypes(abi.Address))
	totalRewardsFn                  = abi.NewFunction("totalRewards", nil, abi.NewTypes(abi.Uint256))
	totalRewardsLiquidatedFn        = abi.NewFunction("totalRewardsLiquidated", nil, abi.NewTypes(abi.Uint256))
	totalStakedFn                   = abi.NewFunction("totalStaked", nil, abi.NewTypes(abi.Uint256))
	validatorRewardFn               = abi.NewFunction("validatorReward", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	validatorShareFactoryFn         = abi.NewFunction("validatorShareFactory", nil, abi.NewTypes(abi.Address))
	validatorStakeFn                = abi.NewFunction("validatorStake", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	validatorStateFn                = abi.NewFunction("validatorState", nil, abi.NewTypes(abi.Uint256, abi.Uint256))
	validatorThresholdFn            = abi.NewFunction("validatorThreshold", nil, abi.NewTypes(abi.Uint256))
	validatorFn                     = abi.NewFunction("validators", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Address, abi.Address, abi.Uint8, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	withdrawalDelayFn               = abi.NewFunction("withdrawalDelay", nil, abi.NewTypes(abi.Uint256))
)

// EncodeCheckpointReward returns the calldata for CHECKPOINT_REWARD().
func EncodeCheckpointReward() []byte {
	return checkpointRewardFn.SelectorBytes()
}

// DecodeCheckpointReward decodes the return data of CHECKPOINT_REWARD, the POL reward minted for each checkpoint before proposer bonus and delegator splits.
func DecodeCheckpointReward(data []byte) (*big.Int, error) {
	out, err := checkpointRewardFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeCheckpointReward: %w", err)
	}
	return out, nil
}

// EncodeNFTContract returns the calldata for NFTContract().
func EncodeNFTContract() []byte {
	return nFTContractFn.SelectorBytes()
}

// DecodeNFTContract decodes the return data of NFTContract, the StakingNFT whose token IDs are validator IDs.
func DecodeNFTContract(data []byte) (*types.Address, error) {
	out, err := nFTContractFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeNFTContract: %w", err)
	}
	return out, nil
}

// EncodeNFTCounter returns the calldata for NFTCounter().
func EncodeNFTCounter() []byte {
	return nFTCounterFn.SelectorBytes()
}

// DecodeNFTCounter decodes the return data of NFTCounter, the next validator ID, so existing IDs run from 1 below it.
func DecodeNFTCounter(data []byte) (*big.Int, error) {
	out, err := nFTCounterFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeNFTCounter: %w", err)
	}
	return out, nil
}

// EncodeCheckpointBlockInterval returns the calldata for checkPointBlockInterval().
func EncodeCheckpointBlockInterval() []byte {
	return checkpointBlockIntervalFn.SelectorBytes()
}

// DecodeCheckpointBlockInterval decodes the return data of checkPointBlockInterval, the Bor blocks a full-reward checkpoint covers.
func DecodeCheckpointBlockInterval(data []byte) (*big.Int, error) {
	out, err := checkpointBlockIntervalFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeCheckpointBlockInterval: %w", err)
	}
	return out, nil
}

// EncodeCurrentValidatorSetSize returns the calldata for currentValidatorSetSize().
func EncodeCurrentValidatorSetSize() []byte {
	return currentValidatorSetSizeFn.SelectorBytes()
}

// DecodeCurrentValidatorSetSize decodes the return data of currentValidatorSetSize, the number of active validators.
func DecodeCurrentValidatorSetSize(data []byte) (*big.Int, error) {
	out, err := currentValidatorSetSizeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeCurrentValidatorSetSize: %w", err)
	}
	return out, nil
}

// EncodeCurrentValidatorSetTotalStake returns the calldata for currentValidatorSetTotalStake().
func EncodeCurrentValidatorSetTotalStake() []byte {
	return currentValidatorSetTotalStakeFn.SelectorBytes()
}

// DecodeCurrentValidatorSetTotalStake decodes the return data of currentValidatorSetTotalStake, the POL staked by and delegated to active validators.
func DecodeCurrentValidatorSetTotalStake(data []byte) (*big.Int, error) {
	out, err := currentValidatorSetTotalStakeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeCurrentValidatorSetTotalStake: %w", err)
	}
	return out, nil
}

// EncodeDelegatedAmount returns the calldata for delegatedAmount(validatorID).
func EncodeDelegatedAmount(validatorID *big.Int) ([]byte, error) {
	data, err := delegatedAmountFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeDelegatedAmount: %w", err)
	}
	return data, nil
}

// DecodeDelegatedAmount decodes the return data of delegatedAmount, the POL delegated to the validator, excluding its own stake.
func DecodeDelegatedAmount(data []byte) (*big.Int, error) {
	out, err := delegatedAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeDelegatedAmount: %w", err)
	}
	return out, nil
}

// EncodeDelegationEnabled returns the calldata for delegationEnabled().
func EncodeDelegationEnabled() []byte {
	return delegationEnabledFn.SelectorBytes()
}

// DecodeDelegationEnabled decodes the return data of delegationEnabled, whether governance allows delegation at all.
func DecodeDelegationEnabled(data []byte) (bool, error) {
	out, err := delegationEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: decodeDelegationEnabled: %w", err)
	}
	return out, nil
}

// EncodeDelegatorsReward returns the calldata for delegatorsReward(validatorID).
func EncodeDelegatorsReward(validatorID *big.Int) ([]byte, error) {
	data, err := delegatorsRewardFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeDelegatorsReward: %w", err)
	}
	return data, nil
}

// DecodeDelegatorsReward decodes the return data of delegatorsReward, the validator's delegator reward not yet pulled into its ValidatorShare.
func DecodeDelegatorsReward(data []byte) (*big.Int, error) {
	out, err := delegatorsRewardFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeDelegatorsReward: %w", err)
	}
	return out, nil
}

// EncodeDynasty returns the calldata for dynasty().
func EncodeDynasty() []byte {
	return dynastyFn.SelectorBytes()
}

// DecodeDynasty decodes the return data of dynasty, the epochs between a validator's unstake and its deactivation.
func DecodeDynasty(data []byte) (*big.Int, error) {
	out, err := dynastyFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeDynasty: %w", err)
	}
	return out, nil
}

// EncodeEpoch returns the calldata for epoch().
func EncodeEpoch() []byte {
	return epochFn.SelectorBytes()
}

// DecodeEpoch decodes the return data of epoch, the current checkpoint epoch, which unbond withdrawEpochs count against.
func DecodeEpoch(data []byte) (*big.Int, error) {
	out, err := epochFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeEpoch: %w", err)
	}
	return out, nil
}

// EncodeEventsHub returns the calldata for eventsHub().
func EncodeEventsHub() []byte {
	return eventsHubFn.SelectorBytes()
}

// DecodeEventsHub decodes the return data of eventsHub, the EventsHub that logs ShareBurnedWithId, DelegatorUnstakeWithId and SharesTransfer.
func DecodeEventsHub(data []byte) (*types.Address, error) {
	out, err := eventsHubFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeEventsHub: %w", err)
	}
	return out, nil
}

// EncodeValidatorContract returns the calldata for getValidatorContract(validatorID).
func EncodeValidatorContract(validatorID *big.Int) ([]byte, error) {
	data, err := validatorContractFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeValidatorContract: %w", err)
	}
	return data, nil
}

// DecodeValidatorContract decodes the return data of getValidatorContract, the validator's ValidatorShare, the zero address if delegation was never enabled for it.
func DecodeValidatorContract(data []byte) (*types.Address, error) {
	out, err := validatorContractFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorContract: %w", err)
	}
	return out, nil
}

// EncodeValidatorIDOf returns the calldata for getValidatorId(owner).
func EncodeValidatorIDOf(owner *types.Address) ([]byte, error) {
	data, err := validatorIDOfFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeValidatorIDOf: %w", err)
	}
	return data, nil
}

// DecodeValidatorIDOf decodes the return data of getValidatorId, the validator ID of the owner's staking NFT, reverting if the owner has none.
func DecodeValidatorIDOf(data []byte) (*big.Int, error) {
	out, err := validatorIDOfFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorIDOf: %w", err)
	}
	return out, nil
}

// EncodeRegistry returns the calldata for getRegistry().
func EncodeRegistry() []byte {
	return registryFn.SelectorBytes()
}

// DecodeRegistry decodes the return data of getRegistry, the Registry that maps contract names such as pol and eventsHub to addresses.
func DecodeRegistry(data []byte) (*types.Address, error) {
	out, err := registryFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeRegistry: %w", err)
	}
	return out, nil
}

// EncodeIsValidator returns the calldata for isValidator(validatorID).
func EncodeIsValidator(validatorID *big.Int) ([]byte, error) {
	data, err := isValidatorFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeIsValidator: %w", err)
	}
	return data, nil
}

// DecodeIsValidator decodes the return data of isValidator, whether the validator is active and not jailed.
func DecodeIsValidator(data []byte) (bool, error) {
	out, err := isValidatorFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("stakemanager: decodeIsValidator: %w", err)
	}
	return out, nil
}

// EncodeLogger returns the calldata for logger().
func EncodeLogger() []byte {
	return loggerFn.SelectorBytes()
}

// DecodeLogger decodes the return data of logger, the StakingInfo logger that emits ShareMinted, DelegatorClaimedRewards and the other staking events.
func DecodeLogger(data []byte) (*types.Address, error) {
	out, err := loggerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeLogger: %w", err)
	}
	return out, nil
}

// EncodeMinDeposit returns the calldata for minDeposit().
func EncodeMinDeposit() []byte {
	return minDepositFn.SelectorBytes()
}

// DecodeMinDeposit decodes the return data of minDeposit, the smallest self-stake a validator may start with.
func DecodeMinDeposit(data []byte) (*big.Int, error) {
	out, err := minDepositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeMinDeposit: %w", err)
	}
	return out, nil
}

// EncodeOwnerOf returns the calldata for ownerOf(validatorID).
func EncodeOwnerOf(validatorID *big.Int) ([]byte, error) {
	data, err := ownerOfFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeOwnerOf: %w", err)
	}
	return data, nil
}

// DecodeOwnerOf decodes the return data of ownerOf, the holder of the validator's staking NFT.
func DecodeOwnerOf(data []byte) (*types.Address, error) {
	out, err := ownerOfFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeOwnerOf: %w", err)
	}
	return out, nil
}

// EncodeSignerToValidator returns the calldata for signerToValidator(signer).
func EncodeSignerToValidator(signer *types.Address) ([]byte, error) {
	data, err := signerToValidatorFn.EncodeCall(signer)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeSignerToValidator: %w", err)
	}
	return data, nil
}

// DecodeSignerToValidator decodes the return data of signerToValidator, the validator ID the signer signs for, zero if none.
func DecodeSignerToValidator(data []byte) (*big.Int, error) {
	out, err := signerToValidatorFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeSignerToValidator: %w", err)
	}
	return out, nil
}

// EncodeToken returns the calldata for token().
func EncodeToken() []byte {
	return tokenFn.SelectorBytes()
}

// DecodeToken decodes the return data of token, the POL token that delegations and rewards move in.
func DecodeToken(data []byte) (*types.Address, error) {
	out, err := tokenFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeToken: %w", err)
	}
	return out, nil
}

// EncodeTokenMatic returns the calldata for tokenMatic().
func EncodeTokenMatic() []byte {
	return tokenMaticFn.SelectorBytes()
}

// DecodeTokenMatic decodes the return data of tokenMatic, the legacy MATIC token the old entry points still accept.
func DecodeTokenMatic(data []byte) (*types.Address, error) {
	out, err := tokenMaticFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeTokenMatic: %w", err)
	}
	return out, nil
}

// EncodeTotalRewards returns the calldata for totalRewards().
func EncodeTotalRewards() []byte {
	return totalRewardsFn.SelectorBytes()
}

// DecodeTotalRewards decodes the return data of totalRewards, the checkpoint rewards accrued so far.
func DecodeTotalRewards(data []byte) (*big.Int, error) {
	out, err := totalRewardsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeTotalRewards: %w", err)
	}
	return out, nil
}

// EncodeTotalRewardsLiquidated returns the calldata for totalRewardsLiquidated().
func EncodeTotalRewardsLiquidated() []byte {
	return totalRewardsLiquidatedFn.SelectorBytes()
}

// DecodeTotalRewardsLiquidated decodes the return data of totalRewardsLiquidated, the rewards already paid out.
func DecodeTotalRewardsLiquidated(data []byte) (*big.Int, error) {
	out, err := totalRewardsLiquidatedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeTotalRewardsLiquidated: %w", err)
	}
	return out, nil
}

// EncodeTotalStaked returns the calldata for totalStaked().
func EncodeTotalStaked() []byte {
	return totalStakedFn.SelectorBytes()
}

// DecodeTotalStaked decodes the return data of totalStaked, the POL staked by and delegated to every validator.
func DecodeTotalStaked(data []byte) (*big.Int, error) {
	out, err := totalStakedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeTotalStaked: %w", err)
	}
	return out, nil
}

// EncodeValidatorReward returns the calldata for validatorReward(validatorID).
func EncodeValidatorReward(validatorID *big.Int) ([]byte, error) {
	data, err := validatorRewardFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeValidatorReward: %w", err)
	}
	return data, nil
}

// DecodeValidatorReward decodes the return data of validatorReward, the validator's own unclaimed reward.
func DecodeValidatorReward(data []byte) (*big.Int, error) {
	out, err := validatorRewardFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorReward: %w", err)
	}
	return out, nil
}

// EncodeValidatorShareFactory returns the calldata for validatorShareFactory().
func EncodeValidatorShareFactory() []byte {
	return validatorShareFactoryFn.SelectorBytes()
}

// DecodeValidatorShareFactory decodes the return data of validatorShareFactory, the factory that deploys each validator's ValidatorShare proxy.
func DecodeValidatorShareFactory(data []byte) (*types.Address, error) {
	out, err := validatorShareFactoryFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorShareFactory: %w", err)
	}
	return out, nil
}

// EncodeValidatorStake returns the calldata for validatorStake(validatorID).
func EncodeValidatorStake(validatorID *big.Int) ([]byte, error) {
	data, err := validatorStakeFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeValidatorStake: %w", err)
	}
	return data, nil
}

// DecodeValidatorStake decodes the return data of validatorStake, the validator's own stake, excluding delegations.
func DecodeValidatorStake(data []byte) (*big.Int, error) {
	out, err := validatorStakeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorStake: %w", err)
	}
	return out, nil
}

// EncodeValidatorState returns the calldata for validatorState().
func EncodeValidatorState() []byte {
	return validatorStateFn.SelectorBytes()
}

// DecodeValidatorState decodes the return data of validatorState, the total stake and staker count of the validator set.
func DecodeValidatorState(data []byte) (*ValidatorState, error) {
	vals, err := validatorStateFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorState: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("stakemanager: decodeValidatorState: %d values, not 2", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidatorState: unexpected decoded type for amount: %T", vals[0])
	}
	stakerCount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidatorState: unexpected decoded type for stakerCount: %T", vals[1])
	}
	return NewValidatorState(amount, stakerCount), nil
}

// EncodeValidatorThreshold returns the calldata for validatorThreshold().
func EncodeValidatorThreshold() []byte {
	return validatorThresholdFn.SelectorBytes()
}

// DecodeValidatorThreshold decodes the return data of validatorThreshold, the maximum number of validators.
func DecodeValidatorThreshold(data []byte) (*big.Int, error) {
	out, err := validatorThresholdFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidatorThreshold: %w", err)
	}
	return out, nil
}

// EncodeValidator returns the calldata for validators(validatorID).
func EncodeValidator(validatorID *big.Int) ([]byte, error) {
	data, err := validatorFn.EncodeCall(validatorID)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: encodeValidator: %w", err)
	}
	return data, nil
}

// DecodeValidator decodes the return data of validators, the validator's stake, epochs, signer, ValidatorShare, status, commission and reward state.
func DecodeValidator(data []byte) (*Validator, error) {
	vals, err := validatorFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeValidator: %w", err)
	}
	if len(vals) != 13 {
		return nil, fmt.Errorf("stakemanager: decodeValidator: %d values, not 13", len(vals))
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for amount: %T", vals[0])
	}
	reward, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for reward: %T", vals[1])
	}
	activationEpoch, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for activationEpoch: %T", vals[2])
	}
	deactivationEpoch, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for deactivationEpoch: %T", vals[3])
	}
	jailTime, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for jailTime: %T", vals[4])
	}
	signer, ok := vals[5].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for signer: %T", vals[5])
	}
	contractAddress, ok := vals[6].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for contractAddress: %T", vals[6])
	}
	status, ok := vals[7].(uint8)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for status: %T", vals[7])
	}
	commissionRate, ok := vals[8].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for commissionRate: %T", vals[8])
	}
	lastCommissionUpdate, ok := vals[9].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for lastCommissionUpdate: %T", vals[9])
	}
	delegatorsReward, ok := vals[10].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for delegatorsReward: %T", vals[10])
	}
	delegatedAmount, ok := vals[11].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for delegatedAmount: %T", vals[11])
	}
	initialRewardPerStake, ok := vals[12].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("stakemanager: decodeValidator: unexpected decoded type for initialRewardPerStake: %T", vals[12])
	}
	return NewValidator(amount, reward, activationEpoch, deactivationEpoch, jailTime, signer, contractAddress, ValidatorStatus(status), commissionRate, lastCommissionUpdate, delegatorsReward, delegatedAmount, initialRewardPerStake), nil
}

// EncodeWithdrawalDelay returns the calldata for withdrawalDelay().
func EncodeWithdrawalDelay() []byte {
	return withdrawalDelayFn.SelectorBytes()
}

// DecodeWithdrawalDelay decodes the return data of withdrawalDelay, the epochs an unbond waits after its withdrawEpoch before it can be claimed.
func DecodeWithdrawalDelay(data []byte) (*big.Int, error) {
	out, err := withdrawalDelayFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("stakemanager: decodeWithdrawalDelay: %w", err)
	}
	return out, nil
}
