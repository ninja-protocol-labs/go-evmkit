package savax

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the StakedAvax staking, withdrawal and reward logs, with Transfer and Approval left to erc20.
var (
	submittedEvent = abi.NewEvent("Submitted", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	unlockRequestedEvent = abi.NewEvent("UnlockRequested", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	withdrawalRequestedEvent = abi.NewEvent("WithdrawalRequested", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	redeemEvent = abi.NewEvent("Redeem", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	withdrawalRedeemedEvent = abi.NewEvent("WithdrawalRedeemed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	redeemOverdueSharesEvent = abi.NewEvent("RedeemOverdueShares", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	accrueRewardsEvent = abi.NewEvent("AccrueRewards", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	cooldownPeriodUpdatedEvent = abi.NewEvent("CooldownPeriodUpdated", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// SubmittedEvent is a decoded Submitted log: User staked AvaxAmount AVAX for ShareAmount sAVAX.
type SubmittedEvent struct {
	Contract    *types.Address
	User        *types.Address
	AvaxAmount  *big.Int
	ShareAmount *big.Int
}

func NewSubmittedEvent(contract *types.Address, user *types.Address, avaxAmount *big.Int, shareAmount *big.Int) *SubmittedEvent {
	return &SubmittedEvent{
		Contract:    contract,
		User:        user,
		AvaxAmount:  avaxAmount,
		ShareAmount: shareAmount,
	}
}

// UnlockRequestedEvent is a decoded UnlockRequested log: User queued ShareAmount sAVAX for unlock.
type UnlockRequestedEvent struct {
	Contract    *types.Address
	User        *types.Address
	ShareAmount *big.Int
}

func NewUnlockRequestedEvent(contract *types.Address, user *types.Address, shareAmount *big.Int) *UnlockRequestedEvent {
	return &UnlockRequestedEvent{
		Contract:    contract,
		User:        user,
		ShareAmount: shareAmount,
	}
}

// WithdrawalRequestedEvent is a decoded WithdrawalRequested log: User burned ShareAmount sAVAX into an AvaxAmount withdrawal started at StartedAt, ending the queue at CumulativeEnd.
type WithdrawalRequestedEvent struct {
	Contract      *types.Address
	User          *types.Address
	StartedAt     *big.Int
	ShareAmount   *big.Int
	AvaxAmount    *big.Int
	CumulativeEnd *big.Int
}

func NewWithdrawalRequestedEvent(contract *types.Address, user *types.Address, startedAt *big.Int, shareAmount *big.Int, avaxAmount *big.Int, cumulativeEnd *big.Int) *WithdrawalRequestedEvent {
	return &WithdrawalRequestedEvent{
		Contract:      contract,
		User:          user,
		StartedAt:     startedAt,
		ShareAmount:   shareAmount,
		AvaxAmount:    avaxAmount,
		CumulativeEnd: cumulativeEnd,
	}
}

// RedeemEvent is a decoded Redeem log: User was paid AvaxAmount AVAX for the ShareAmount unlock requested at UnlockRequestedAt.
type RedeemEvent struct {
	Contract          *types.Address
	User              *types.Address
	UnlockRequestedAt *big.Int
	ShareAmount       *big.Int
	AvaxAmount        *big.Int
}

func NewRedeemEvent(contract *types.Address, user *types.Address, unlockRequestedAt *big.Int, shareAmount *big.Int, avaxAmount *big.Int) *RedeemEvent {
	return &RedeemEvent{
		Contract:          contract,
		User:              user,
		UnlockRequestedAt: unlockRequestedAt,
		ShareAmount:       shareAmount,
		AvaxAmount:        avaxAmount,
	}
}

// WithdrawalRedeemedEvent is a decoded WithdrawalRedeemed log: User claimed the AvaxAmount withdrawal ending the queue at CumulativeEnd.
type WithdrawalRedeemedEvent struct {
	Contract      *types.Address
	User          *types.Address
	CumulativeEnd *big.Int
	AvaxAmount    *big.Int
}

func NewWithdrawalRedeemedEvent(contract *types.Address, user *types.Address, cumulativeEnd *big.Int, avaxAmount *big.Int) *WithdrawalRedeemedEvent {
	return &WithdrawalRedeemedEvent{
		Contract:      contract,
		User:          user,
		CumulativeEnd: cumulativeEnd,
		AvaxAmount:    avaxAmount,
	}
}

// RedeemOverdueSharesEvent is a decoded RedeemOverdueShares log: User got back ShareAmount sAVAX from expired legacy unlock requests.
type RedeemOverdueSharesEvent struct {
	Contract    *types.Address
	User        *types.Address
	ShareAmount *big.Int
}

func NewRedeemOverdueSharesEvent(contract *types.Address, user *types.Address, shareAmount *big.Int) *RedeemOverdueSharesEvent {
	return &RedeemOverdueSharesEvent{
		Contract:    contract,
		User:        user,
		ShareAmount: shareAmount,
	}
}

// AccrueRewardsEvent is a decoded AccrueRewards log: stakers gained UserRewardAmount AVAX and the protocol ProtocolRewardAmount.
type AccrueRewardsEvent struct {
	Contract             *types.Address
	UserRewardAmount     *big.Int
	ProtocolRewardAmount *big.Int
}

func NewAccrueRewardsEvent(contract *types.Address, userRewardAmount *big.Int, protocolRewardAmount *big.Int) *AccrueRewardsEvent {
	return &AccrueRewardsEvent{
		Contract:             contract,
		UserRewardAmount:     userRewardAmount,
		ProtocolRewardAmount: protocolRewardAmount,
	}
}

// CooldownPeriodUpdatedEvent is a decoded CooldownPeriodUpdated log: the unlock cooldown changed from OldCooldownPeriod to NewCooldownPeriod seconds.
type CooldownPeriodUpdatedEvent struct {
	Contract          *types.Address
	OldCooldownPeriod *big.Int
	NewCooldownPeriod *big.Int
}

func NewCooldownPeriodUpdatedEvent(contract *types.Address, oldCooldownPeriod *big.Int, newCooldownPeriod *big.Int) *CooldownPeriodUpdatedEvent {
	return &CooldownPeriodUpdatedEvent{
		Contract:          contract,
		OldCooldownPeriod: oldCooldownPeriod,
		NewCooldownPeriod: newCooldownPeriod,
	}
}

// ExtractSubmitted pulls every Submitted log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSubmitted(logs []core.Log) ([]SubmittedEvent, error) {
	var events []SubmittedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !submittedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != submittedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := submittedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractSubmitted: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("savax: extractSubmitted: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		avaxAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractSubmitted: logs[%d]: unexpected decoded type for avaxAmount: %T", i, vals[1])
		}
		shareAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractSubmitted: logs[%d]: unexpected decoded type for shareAmount: %T", i, vals[2])
		}
		events = append(events, *NewSubmittedEvent(log.Address, user, avaxAmount, shareAmount))
	}
	return events, nil
}

// ExtractUnlockRequested pulls every UnlockRequested log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractUnlockRequested(logs []core.Log) ([]UnlockRequestedEvent, error) {
	var events []UnlockRequestedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !unlockRequestedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != unlockRequestedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := unlockRequestedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractUnlockRequested: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("savax: extractUnlockRequested: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		shareAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractUnlockRequested: logs[%d]: unexpected decoded type for shareAmount: %T", i, vals[1])
		}
		events = append(events, *NewUnlockRequestedEvent(log.Address, user, shareAmount))
	}
	return events, nil
}

// ExtractWithdrawalRequested pulls every WithdrawalRequested log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalRequested(logs []core.Log) ([]WithdrawalRequestedEvent, error) {
	var events []WithdrawalRequestedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalRequestedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalRequestedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalRequestedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractWithdrawalRequested: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRequested: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		startedAt, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRequested: logs[%d]: unexpected decoded type for startedAt: %T", i, vals[1])
		}
		shareAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRequested: logs[%d]: unexpected decoded type for shareAmount: %T", i, vals[2])
		}
		avaxAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRequested: logs[%d]: unexpected decoded type for avaxAmount: %T", i, vals[3])
		}
		cumulativeEnd, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRequested: logs[%d]: unexpected decoded type for cumulativeEnd: %T", i, vals[4])
		}
		events = append(events, *NewWithdrawalRequestedEvent(log.Address, user, startedAt, shareAmount, avaxAmount, cumulativeEnd))
	}
	return events, nil
}

// ExtractRedeem pulls every Redeem log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRedeem(logs []core.Log) ([]RedeemEvent, error) {
	var events []RedeemEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !redeemEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != redeemEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := redeemEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractRedeem: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("savax: extractRedeem: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		unlockRequestedAt, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractRedeem: logs[%d]: unexpected decoded type for unlockRequestedAt: %T", i, vals[1])
		}
		shareAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractRedeem: logs[%d]: unexpected decoded type for shareAmount: %T", i, vals[2])
		}
		avaxAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractRedeem: logs[%d]: unexpected decoded type for avaxAmount: %T", i, vals[3])
		}
		events = append(events, *NewRedeemEvent(log.Address, user, unlockRequestedAt, shareAmount, avaxAmount))
	}
	return events, nil
}

// ExtractWithdrawalRedeemed pulls every WithdrawalRedeemed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractWithdrawalRedeemed(logs []core.Log) ([]WithdrawalRedeemedEvent, error) {
	var events []WithdrawalRedeemedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !withdrawalRedeemedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != withdrawalRedeemedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := withdrawalRedeemedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractWithdrawalRedeemed: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRedeemed: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		cumulativeEnd, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRedeemed: logs[%d]: unexpected decoded type for cumulativeEnd: %T", i, vals[1])
		}
		avaxAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractWithdrawalRedeemed: logs[%d]: unexpected decoded type for avaxAmount: %T", i, vals[2])
		}
		events = append(events, *NewWithdrawalRedeemedEvent(log.Address, user, cumulativeEnd, avaxAmount))
	}
	return events, nil
}

// ExtractRedeemOverdueShares pulls every RedeemOverdueShares log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRedeemOverdueShares(logs []core.Log) ([]RedeemOverdueSharesEvent, error) {
	var events []RedeemOverdueSharesEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !redeemOverdueSharesEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != redeemOverdueSharesEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := redeemOverdueSharesEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractRedeemOverdueShares: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("savax: extractRedeemOverdueShares: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		shareAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractRedeemOverdueShares: logs[%d]: unexpected decoded type for shareAmount: %T", i, vals[1])
		}
		events = append(events, *NewRedeemOverdueSharesEvent(log.Address, user, shareAmount))
	}
	return events, nil
}

// ExtractAccrueRewards pulls every AccrueRewards log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAccrueRewards(logs []core.Log) ([]AccrueRewardsEvent, error) {
	var events []AccrueRewardsEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !accrueRewardsEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != accrueRewardsEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := accrueRewardsEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractAccrueRewards: logs[%d]: %w", i, err)
		}
		userRewardAmount, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractAccrueRewards: logs[%d]: unexpected decoded type for userRewardAmount: %T", i, vals[0])
		}
		protocolRewardAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractAccrueRewards: logs[%d]: unexpected decoded type for protocolRewardAmount: %T", i, vals[1])
		}
		events = append(events, *NewAccrueRewardsEvent(log.Address, userRewardAmount, protocolRewardAmount))
	}
	return events, nil
}

// ExtractCooldownPeriodUpdated pulls every CooldownPeriodUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractCooldownPeriodUpdated(logs []core.Log) ([]CooldownPeriodUpdatedEvent, error) {
	var events []CooldownPeriodUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !cooldownPeriodUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != cooldownPeriodUpdatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := cooldownPeriodUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("savax: extractCooldownPeriodUpdated: logs[%d]: %w", i, err)
		}
		oldCooldownPeriod, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractCooldownPeriodUpdated: logs[%d]: unexpected decoded type for oldCooldownPeriod: %T", i, vals[0])
		}
		newCooldownPeriod, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("savax: extractCooldownPeriodUpdated: logs[%d]: unexpected decoded type for newCooldownPeriod: %T", i, vals[1])
		}
		events = append(events, *NewCooldownPeriodUpdatedEvent(log.Address, oldCooldownPeriod, newCooldownPeriod))
	}
	return events, nil
}
