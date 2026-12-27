package vrf

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractSubscriptionsCreated pulls every SubscriptionCreated log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionsCreated(logs []core.Log) ([]SubscriptionCreatedEvent, error) {
	var events []SubscriptionCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionCreatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionCreatedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionCreatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCreated: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCreated: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCreated: logs[%d]: unexpected decoded type for owner: %T", i, vals[1])
		}
		events = append(events, *NewSubscriptionCreatedEvent(log.Address, subID, owner))
	}
	return events, nil
}

// ExtractSubscriptionsFunded pulls every SubscriptionFunded (LINK) log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionsFunded(logs []core.Log) ([]SubscriptionFundedEvent, error) {
	var events []SubscriptionFundedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionFundedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionFundedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionFundedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFunded: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFunded: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		oldBalance, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFunded: logs[%d]: unexpected decoded type for oldBalance: %T", i, vals[1])
		}
		newBalance, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFunded: logs[%d]: unexpected decoded type for newBalance: %T", i, vals[2])
		}
		events = append(events, *NewSubscriptionFundedEvent(log.Address, subID, oldBalance, newBalance))
	}
	return events, nil
}

// ExtractSubscriptionsFundedWithNative pulls every SubscriptionFundedWithNative log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionsFundedWithNative(logs []core.Log) ([]SubscriptionFundedEvent, error) {
	var events []SubscriptionFundedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionFundedWithNativeEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionFundedWithNativeEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionFundedWithNativeEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFundedWithNative: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFundedWithNative: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		oldBalance, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFundedWithNative: logs[%d]: unexpected decoded type for oldNativeBalance: %T", i, vals[1])
		}
		newBalance, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsFundedWithNative: logs[%d]: unexpected decoded type for newNativeBalance: %T", i, vals[2])
		}
		events = append(events, *NewSubscriptionFundedEvent(log.Address, subID, oldBalance, newBalance))
	}
	return events, nil
}

// ExtractSubscriptionConsumersAdded pulls every SubscriptionConsumerAdded log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionConsumersAdded(logs []core.Log) ([]SubscriptionConsumerEvent, error) {
	var events []SubscriptionConsumerEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionConsumerAddedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionConsumerAddedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionConsumerAddedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionConsumersAdded: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionConsumersAdded: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		consumer, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionConsumersAdded: logs[%d]: unexpected decoded type for consumer: %T", i, vals[1])
		}
		events = append(events, *NewSubscriptionConsumerEvent(log.Address, subID, consumer))
	}
	return events, nil
}

// ExtractSubscriptionConsumersRemoved pulls every SubscriptionConsumerRemoved log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionConsumersRemoved(logs []core.Log) ([]SubscriptionConsumerEvent, error) {
	var events []SubscriptionConsumerEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionConsumerRemovedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionConsumerRemovedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionConsumerRemovedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionConsumersRemoved: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionConsumersRemoved: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		consumer, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionConsumersRemoved: logs[%d]: unexpected decoded type for consumer: %T", i, vals[1])
		}
		events = append(events, *NewSubscriptionConsumerEvent(log.Address, subID, consumer))
	}
	return events, nil
}

// ExtractSubscriptionsCanceled pulls every SubscriptionCanceled log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionsCanceled(logs []core.Log) ([]SubscriptionCanceledEvent, error) {
	var events []SubscriptionCanceledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionCanceledEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionCanceledEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionCanceledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCanceled: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCanceled: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCanceled: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		amountLink, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCanceled: logs[%d]: unexpected decoded type for amountLink: %T", i, vals[2])
		}
		amountNative, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionsCanceled: logs[%d]: unexpected decoded type for amountNative: %T", i, vals[3])
		}
		events = append(events, *NewSubscriptionCanceledEvent(log.Address, subID, to, amountLink, amountNative))
	}
	return events, nil
}

// ExtractSubscriptionOwnerTransferRequests pulls every SubscriptionOwnerTransferRequested log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionOwnerTransferRequests(logs []core.Log) ([]SubscriptionOwnerTransferEvent, error) {
	var events []SubscriptionOwnerTransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionOwnerTransferRequestedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionOwnerTransferRequestedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionOwnerTransferRequestedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransferRequests: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransferRequests: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		from, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransferRequests: logs[%d]: unexpected decoded type for from: %T", i, vals[1])
		}
		to, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransferRequests: logs[%d]: unexpected decoded type for to: %T", i, vals[2])
		}
		events = append(events, *NewSubscriptionOwnerTransferEvent(log.Address, subID, from, to))
	}
	return events, nil
}

// ExtractSubscriptionOwnerTransfers pulls every SubscriptionOwnerTransferred log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractSubscriptionOwnerTransfers(logs []core.Log) ([]SubscriptionOwnerTransferEvent, error) {
	var events []SubscriptionOwnerTransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !subscriptionOwnerTransferredEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != subscriptionOwnerTransferredEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := subscriptionOwnerTransferredEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransfers: logs[%d]: %w", i, err)
		}
		subID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransfers: logs[%d]: unexpected decoded type for subId: %T", i, vals[0])
		}
		from, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransfers: logs[%d]: unexpected decoded type for from: %T", i, vals[1])
		}
		to, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractSubscriptionOwnerTransfers: logs[%d]: unexpected decoded type for to: %T", i, vals[2])
		}
		events = append(events, *NewSubscriptionOwnerTransferEvent(log.Address, subID, from, to))
	}
	return events, nil
}

// ExtractRandomWordsRequests pulls every RandomWordsRequested log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractRandomWordsRequests(logs []core.Log) ([]RandomWordsRequestedEvent, error) {
	var events []RandomWordsRequestedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !randomWordsRequestedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != randomWordsRequestedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := randomWordsRequestedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: %w", i, err)
		}
		keyHash, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for keyHash: %T", i, vals[0])
		}
		requestID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for requestId: %T", i, vals[1])
		}
		preSeed, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for preSeed: %T", i, vals[2])
		}
		subID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for subId: %T", i, vals[3])
		}
		confirmations, ok := vals[4].(uint16)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for minimumRequestConfirmations: %T", i, vals[4])
		}
		callbackGasLimit, ok := vals[5].(uint32)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for callbackGasLimit: %T", i, vals[5])
		}
		numWords, ok := vals[6].(uint32)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for numWords: %T", i, vals[6])
		}
		extraArgs, ok := vals[7].([]byte)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for extraArgs: %T", i, vals[7])
		}
		sender, ok := vals[8].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsRequests: logs[%d]: unexpected decoded type for sender: %T", i, vals[8])
		}
		events = append(events, *NewRandomWordsRequestedEvent(log.Address, types.NewHashFromBytes(keyHash), requestID, preSeed, subID, confirmations, callbackGasLimit, numWords, extraArgs, sender))
	}
	return events, nil
}

// ExtractRandomWordsFulfillments pulls every RandomWordsFulfilled log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractRandomWordsFulfillments(logs []core.Log) ([]RandomWordsFulfilledEvent, error) {
	var events []RandomWordsFulfilledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !randomWordsFulfilledEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != randomWordsFulfilledEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := randomWordsFulfilledEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for requestId: %T", i, vals[0])
		}
		outputSeed, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for outputSeed: %T", i, vals[1])
		}
		subID, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for subId: %T", i, vals[2])
		}
		payment, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for payment: %T", i, vals[3])
		}
		nativePayment, ok := vals[4].(bool)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for nativePayment: %T", i, vals[4])
		}
		success, ok := vals[5].(bool)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for success: %T", i, vals[5])
		}
		onlyPremium, ok := vals[6].(bool)
		if !ok {
			return nil, fmt.Errorf("vrf: extractRandomWordsFulfillments: logs[%d]: unexpected decoded type for onlyPremium: %T", i, vals[6])
		}
		events = append(events, *NewRandomWordsFulfilledEvent(log.Address, requestID, outputSeed, subID, payment, nativePayment, success, onlyPremium))
	}
	return events, nil
}

// ExtractMigrationsCompleted pulls every MigrationCompleted log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractMigrationsCompleted(logs []core.Log) ([]MigrationCompletedEvent, error) {
	var events []MigrationCompletedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !migrationCompletedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != migrationCompletedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := migrationCompletedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractMigrationsCompleted: logs[%d]: %w", i, err)
		}
		newCoordinator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("vrf: extractMigrationsCompleted: logs[%d]: unexpected decoded type for newCoordinator: %T", i, vals[0])
		}
		subID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractMigrationsCompleted: logs[%d]: unexpected decoded type for subId: %T", i, vals[1])
		}
		events = append(events, *NewMigrationCompletedEvent(log.Address, newCoordinator, subID))
	}
	return events, nil
}

// ExtractFallbackWeiPerUnitLinkUsages pulls every FallbackWeiPerUnitLinkUsed log out of logs from any VRF v2.5 coordinator and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractFallbackWeiPerUnitLinkUsages(logs []core.Log) ([]FallbackWeiPerUnitLinkUsedEvent, error) {
	var events []FallbackWeiPerUnitLinkUsedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !fallbackWeiPerUnitLinkUsedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != fallbackWeiPerUnitLinkUsedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := fallbackWeiPerUnitLinkUsedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("vrf: extractFallbackWeiPerUnitLinkUsages: logs[%d]: %w", i, err)
		}
		requestID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractFallbackWeiPerUnitLinkUsages: logs[%d]: unexpected decoded type for requestId: %T", i, vals[0])
		}
		fallback, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("vrf: extractFallbackWeiPerUnitLinkUsages: logs[%d]: unexpected decoded type for fallbackWeiPerUnitLink: %T", i, vals[1])
		}
		events = append(events, *NewFallbackWeiPerUnitLinkUsedEvent(log.Address, requestID, fallback))
	}
	return events, nil
}
