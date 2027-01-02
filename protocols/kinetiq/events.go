package kinetiq

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the StakingManager staking and withdrawal logs, with kHYPE Transfer and Approval left to erc20.
var (
	stakeReceivedEvent = abi.NewEvent("StakeReceived", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	withdrawalQueuedEvent = abi.NewEvent("WithdrawalQueued", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	withdrawalConfirmedEvent = abi.NewEvent("WithdrawalConfirmed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	instantUnstakeExecutedEvent = abi.NewEvent("InstantUnstakeExecuted", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// StakeReceivedEvent is a decoded StakeReceived log: Staker staked Amount HYPE through the Staking manager.
type StakeReceivedEvent struct {
	Contract *types.Address
	Staking  *types.Address
	Staker   *types.Address
	Amount   *big.Int
}

func NewStakeReceivedEvent(contract *types.Address, staking *types.Address, staker *types.Address, amount *big.Int) *StakeReceivedEvent {
	return &StakeReceivedEvent{
		Contract: contract,
		Staking:  staking,
		Staker:   staker,
		Amount:   amount,
	}
}

// WithdrawalQueuedEvent is a decoded WithdrawalQueued log: User queued KHYPEAmount kHYPE as withdrawal WithdrawalID worth HYPEAmount HYPE after a FeeAmount kHYPE fee.
type WithdrawalQueuedEvent struct {
	Contract     *types.Address
	Staking      *types.Address
	User         *types.Address
	WithdrawalID *big.Int
	KHYPEAmount  *big.Int
	HYPEAmount   *big.Int
	FeeAmount    *big.Int
}

func NewWithdrawalQueuedEvent(contract *types.Address, staking *types.Address, user *types.Address, withdrawalID *big.Int, kHYPEAmount *big.Int, hypeAmount *big.Int, feeAmount *big.Int) *WithdrawalQueuedEvent {
	return &WithdrawalQueuedEvent{
		Contract:     contract,
		Staking:      staking,
		User:         user,
		WithdrawalID: withdrawalID,
		KHYPEAmount:  kHYPEAmount,
		HYPEAmount:   hypeAmount,
		FeeAmount:    feeAmount,
	}
}

// WithdrawalConfirmedEvent is a decoded WithdrawalConfirmed log: User was paid Amount HYPE for withdrawal WithdrawalID.
type WithdrawalConfirmedEvent struct {
	Contract     *types.Address
	User         *types.Address
	WithdrawalID *big.Int
	Amount       *big.Int
}

func NewWithdrawalConfirmedEvent(contract *types.Address, user *types.Address, withdrawalID *big.Int, amount *big.Int) *WithdrawalConfirmedEvent {
	return &WithdrawalConfirmedEvent{
		Contract:     contract,
		User:         user,
		WithdrawalID: withdrawalID,
		Amount:       amount,
	}
}

// InstantUnstakeExecutedEvent is a decoded InstantUnstakeExecuted log: User swapped KHYPEAmount kHYPE for HYPEReceived HYPE, paying KHYPEFee at FeeRateBps, of which KHYPEFeeBurned was burned and KHYPEFeeToTreasury sent to the treasury.
type InstantUnstakeExecutedEvent struct {
	Contract           *types.Address
	User               *types.Address
	KHYPEAmount        *big.Int
	HYPEReceived       *big.Int
	KHYPEFee           *big.Int
	FeeRateBps         *big.Int
	KHYPEFeeBurned     *big.Int
	KHYPEFeeToTreasury *big.Int
}

func NewInstantUnstakeExecutedEvent(contract *types.Address, user *types.Address, kHYPEAmount *big.Int, hypeReceived *big.Int, kHYPEFee *big.Int, feeRateBps *big.Int, kHYPEFeeBurned *big.Int, kHYPEFeeToTreasury *big.Int) *InstantUnstakeExecutedEvent {
	return &InstantUnstakeExecutedEvent{
		Contract:           contract,
		User:               user,
		KHYPEAmount:        kHYPEAmount,
		HYPEReceived:       hypeReceived,
		KHYPEFee:           kHYPEFee,
		FeeRateBps:         feeRateBps,
		KHYPEFeeBurned:     kHYPEFeeBurned,
		KHYPEFeeToTreasury: kHYPEFeeToTreasury,
	}
}

// ExtractStakeReceived pulls every StakeReceived log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractStakeReceived(logs []core.Log) ([]StakeReceivedEvent, error) {
	var events []StakeReceivedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !stakeReceivedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != stakeReceivedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := stakeReceivedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kinetiq: extractStakeReceived: logs[%d]: %w", i, err)
		}
		staking, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractStakeReceived: logs[%d]: unexpected decoded type for staking: %T", i, vals[0])
		}
		staker, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractStakeReceived: logs[%d]: unexpected decoded type for staker: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractStakeReceived: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewStakeReceivedEvent(log.Address, staking, staker, amount))
	}
	return events, nil
}

// ExtractWithdrawalQueued pulls every WithdrawalQueued log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalQueued(logs []core.Log) ([]WithdrawalQueuedEvent, error) {
	var events []WithdrawalQueuedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalQueuedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalQueuedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalQueuedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: %w", i, err)
		}
		staking, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: unexpected decoded type for staking: %T", i, vals[0])
		}
		user, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: unexpected decoded type for user: %T", i, vals[1])
		}
		withdrawalID, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: unexpected decoded type for withdrawalID: %T", i, vals[2])
		}
		kHYPEAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: unexpected decoded type for kHYPEAmount: %T", i, vals[3])
		}
		hypeAmount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: unexpected decoded type for hypeAmount: %T", i, vals[4])
		}
		feeAmount, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalQueued: logs[%d]: unexpected decoded type for feeAmount: %T", i, vals[5])
		}
		events = append(events, *NewWithdrawalQueuedEvent(log.Address, staking, user, withdrawalID, kHYPEAmount, hypeAmount, feeAmount))
	}
	return events, nil
}

// ExtractWithdrawalConfirmed pulls every WithdrawalConfirmed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalConfirmed(logs []core.Log) ([]WithdrawalConfirmedEvent, error) {
	var events []WithdrawalConfirmedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalConfirmedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalConfirmedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalConfirmedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalConfirmed: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalConfirmed: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		withdrawalID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalConfirmed: logs[%d]: unexpected decoded type for withdrawalID: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractWithdrawalConfirmed: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewWithdrawalConfirmedEvent(log.Address, user, withdrawalID, amount))
	}
	return events, nil
}

// ExtractInstantUnstakeExecuted pulls every InstantUnstakeExecuted log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractInstantUnstakeExecuted(logs []core.Log) ([]InstantUnstakeExecutedEvent, error) {
	var events []InstantUnstakeExecutedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !instantUnstakeExecutedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != instantUnstakeExecutedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := instantUnstakeExecutedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		kHYPEAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for kHYPEAmount: %T", i, vals[1])
		}
		hypeReceived, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for hypeReceived: %T", i, vals[2])
		}
		kHYPEFee, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for kHYPEFee: %T", i, vals[3])
		}
		feeRateBps, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for feeRateBps: %T", i, vals[4])
		}
		kHYPEFeeBurned, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for kHYPEFeeBurned: %T", i, vals[5])
		}
		kHYPEFeeToTreasury, ok := vals[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kinetiq: extractInstantUnstakeExecuted: logs[%d]: unexpected decoded type for kHYPEFeeToTreasury: %T", i, vals[6])
		}
		events = append(events, *NewInstantUnstakeExecutedEvent(log.Address, user, kHYPEAmount, hypeReceived, kHYPEFee, feeRateBps, kHYPEFeeBurned, kHYPEFeeToTreasury))
	}
	return events, nil
}
