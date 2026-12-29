package merkl

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractClaims pulls every Distributor Claimed log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractClaims(logs []core.Log) ([]ClaimedEvent, error) {
	var events []ClaimedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !claimedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != claimedEvent.TopicCount() {
			continue
		}

		vals, err := claimedEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("merkl: extractClaims: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractClaims: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		token, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractClaims: logs[%d]: unexpected decoded type for token: %T", i, vals[1])
		}
		amount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("merkl: extractClaims: logs[%d]: unexpected decoded type for amount: %T", i, vals[2])
		}
		events = append(events, *NewClaimedEvent(log.Address, user, token, amount))
	}
	return events, nil
}

// ExtractClaimRecipientUpdates pulls every Distributor ClaimRecipientUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractClaimRecipientUpdates(logs []core.Log) ([]ClaimRecipientUpdatedEvent, error) {
	var events []ClaimRecipientUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !claimRecipientUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != claimRecipientUpdatedEvent.TopicCount() {
			continue
		}

		vals, err := claimRecipientUpdatedEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("merkl: extractClaimRecipientUpdates: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractClaimRecipientUpdates: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		token, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractClaimRecipientUpdates: logs[%d]: unexpected decoded type for token: %T", i, vals[1])
		}
		recipient, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractClaimRecipientUpdates: logs[%d]: unexpected decoded type for recipient: %T", i, vals[2])
		}
		events = append(events, *NewClaimRecipientUpdatedEvent(log.Address, user, token, recipient))
	}
	return events, nil
}

// ExtractOperatorToggles pulls every Distributor OperatorToggled log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractOperatorToggles(logs []core.Log) ([]OperatorToggledEvent, error) {
	var events []OperatorToggledEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !operatorToggledEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != operatorToggledEvent.TopicCount() {
			continue
		}

		vals, err := operatorToggledEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("merkl: extractOperatorToggles: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractOperatorToggles: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		operator, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("merkl: extractOperatorToggles: logs[%d]: unexpected decoded type for operator: %T", i, vals[1])
		}
		isWhitelisted, ok := vals[2].(bool)
		if !ok {
			return nil, fmt.Errorf("merkl: extractOperatorToggles: logs[%d]: unexpected decoded type for isWhitelisted: %T", i, vals[2])
		}
		events = append(events, *NewOperatorToggledEvent(log.Address, user, operator, isWhitelisted))
	}
	return events, nil
}

// ExtractTreeUpdates pulls every Distributor TreeUpdated log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractTreeUpdates(logs []core.Log) ([]TreeUpdatedEvent, error) {
	var events []TreeUpdatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !treeUpdatedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != treeUpdatedEvent.TopicCount() {
			continue
		}

		vals, err := treeUpdatedEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("merkl: extractTreeUpdates: logs[%d]: %w", i, err)
		}
		merkleRoot, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("merkl: extractTreeUpdates: logs[%d]: unexpected decoded type for merkleRoot: %T", i, vals[0])
		}
		ipfsHash, ok := vals[1].([]byte)
		if !ok {
			return nil, fmt.Errorf("merkl: extractTreeUpdates: logs[%d]: unexpected decoded type for ipfsHash: %T", i, vals[1])
		}
		endOfDisputePeriod, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("merkl: extractTreeUpdates: logs[%d]: unexpected decoded type for endOfDisputePeriod: %T", i, vals[2])
		}
		events = append(events, *NewTreeUpdatedEvent(log.Address, types.NewHashFromBytes(merkleRoot), types.NewHashFromBytes(ipfsHash), endOfDisputePeriod.Uint64()))
	}
	return events, nil
}
