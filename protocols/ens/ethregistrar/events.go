package ethregistrar

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Events from IETHRegistrar, IETHRenewer and AbstractETHRegistrar, for decoding logs via Event.Decode.
var (
	commitmentMadeEvent = abi.NewEvent("CommitmentMade", []abi.EventParam{
		{Type: abi.Bytes32},
	}, false)
	nameRegisteredEvent = abi.NewEvent("NameRegistered", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.String},
		{Type: abi.Address},
		{Type: abi.Address},
		{Type: abi.Address},
		{Type: abi.Uint64},
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	nameRenewedEvent = abi.NewEvent("NameRenewed", []abi.EventParam{
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.String},
		{Type: abi.Uint64},
		{Type: abi.Uint64},
		{Type: abi.Address},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	rentPriceOracleUpdatedEvent = abi.NewEvent("RentPriceOracleUpdated", []abi.EventParam{
		{Type: abi.Address},
	}, false)
)

// ExtractCommitmentsMade pulls every CommitmentMade log out of logs, so filter by Contract afterward.
func ExtractCommitmentsMade(logs []core.Log) ([]CommitmentMadeEvent, error) {
	var events []CommitmentMadeEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !commitmentMadeEvent.Matches(topic0) || len(log.Topics) != commitmentMadeEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractCommitmentsMade: logs[%d]: %w", i, err)
		}
		vals, err := commitmentMadeEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractCommitmentsMade: logs[%d]: %w", i, err)
		}
		commitment, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractCommitmentsMade: logs[%d]: unexpected decoded type for commitment: %T", i, vals[0])
		}
		events = append(events, *NewCommitmentMadeEvent(log.Address, types.NewHashFromBytes(commitment)))
	}
	return events, nil
}

// ExtractNamesRegistered pulls every NameRegistered log out of logs, so filter by Contract afterward.
func ExtractNamesRegistered(logs []core.Log) ([]NameRegisteredEvent, error) {
	var events []NameRegisteredEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !nameRegisteredEvent.Matches(topic0) || len(log.Topics) != nameRegisteredEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: %w", i, err)
		}
		vals, err := nameRegisteredEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		label, ok := vals[1].(string)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for label: %T", i, vals[1])
		}
		owner, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for owner: %T", i, vals[2])
		}
		subregistry, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for subregistry: %T", i, vals[3])
		}
		resolver, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for resolver: %T", i, vals[4])
		}
		duration, ok := vals[5].(uint64)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for duration: %T", i, vals[5])
		}
		paymentToken, ok := vals[6].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for paymentToken: %T", i, vals[6])
		}
		referrer, ok := vals[7].([]byte)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for referrer: %T", i, vals[7])
		}
		base, ok := vals[8].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for base: %T", i, vals[8])
		}
		premium, ok := vals[9].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRegistered: logs[%d]: unexpected decoded type for premium: %T", i, vals[9])
		}
		events = append(events, *NewNameRegisteredEvent(log.Address, tokenID, label, owner, subregistry, resolver, duration, paymentToken, types.NewHashFromBytes(referrer), base, premium))
	}
	return events, nil
}

// ExtractNamesRenewed pulls every NameRenewed log out of logs, so filter by Contract afterward.
func ExtractNamesRenewed(logs []core.Log) ([]NameRenewedEvent, error) {
	var events []NameRenewedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !nameRenewedEvent.Matches(topic0) || len(log.Topics) != nameRenewedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: %w", i, err)
		}
		vals, err := nameRenewedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: %w", i, err)
		}
		tokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[0])
		}
		label, ok := vals[1].(string)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for label: %T", i, vals[1])
		}
		duration, ok := vals[2].(uint64)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for duration: %T", i, vals[2])
		}
		newExpiry, ok := vals[3].(uint64)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for newExpiry: %T", i, vals[3])
		}
		paymentToken, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for paymentToken: %T", i, vals[4])
		}
		referrer, ok := vals[5].([]byte)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for referrer: %T", i, vals[5])
		}
		amount, ok := vals[6].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractNamesRenewed: logs[%d]: unexpected decoded type for amount: %T", i, vals[6])
		}
		events = append(events, *NewNameRenewedEvent(log.Address, tokenID, label, duration, newExpiry, paymentToken, types.NewHashFromBytes(referrer), amount))
	}
	return events, nil
}

// ExtractRentPriceOracleUpdates pulls every RentPriceOracleUpdated log out of logs, so filter by Contract afterward.
func ExtractRentPriceOracleUpdates(logs []core.Log) ([]RentPriceOracleUpdatedEvent, error) {
	var events []RentPriceOracleUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !rentPriceOracleUpdatedEvent.Matches(topic0) || len(log.Topics) != rentPriceOracleUpdatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractRentPriceOracleUpdates: logs[%d]: %w", i, err)
		}
		vals, err := rentPriceOracleUpdatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("ethregistrar: extractRentPriceOracleUpdates: logs[%d]: %w", i, err)
		}
		oracle, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ethregistrar: extractRentPriceOracleUpdates: logs[%d]: unexpected decoded type for oracle: %T", i, vals[0])
		}
		events = append(events, *NewRentPriceOracleUpdatedEvent(log.Address, oracle))
	}
	return events, nil
}
