package erc6538

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractStealthMetaAddressSets decodes every StealthMetaAddressSet log in logs.
func ExtractStealthMetaAddressSets(logs []core.Log) ([]StealthMetaAddressSetEvent, error) {
	var events []StealthMetaAddressSetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !stealthMetaAddressSetEvent.Matches(topic0) || len(log.Topics) != stealthMetaAddressSetEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc6538: extractStealthMetaAddressSets: logs[%d]: %w", i, err)
		}
		vals, err := stealthMetaAddressSetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc6538: extractStealthMetaAddressSets: logs[%d]: %w", i, err)
		}
		registrant, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc6538: extractStealthMetaAddressSets: logs[%d]: unexpected decoded type for registrant: %T", i, vals[0])
		}
		schemeID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc6538: extractStealthMetaAddressSets: logs[%d]: unexpected decoded type for schemeId: %T", i, vals[1])
		}
		stealthMetaAddress, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc6538: extractStealthMetaAddressSets: logs[%d]: unexpected decoded type for stealthMetaAddress: %T", i, vals[2])
		}
		events = append(events, *NewStealthMetaAddressSetEvent(log.Address, registrant, schemeID, stealthMetaAddress))
	}
	return events, nil
}

// ExtractNoncesIncremented decodes every NonceIncremented log in logs.
func ExtractNoncesIncremented(logs []core.Log) ([]NonceIncrementedEvent, error) {
	var events []NonceIncrementedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !nonceIncrementedEvent.Matches(topic0) || len(log.Topics) != nonceIncrementedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc6538: extractNoncesIncremented: logs[%d]: %w", i, err)
		}
		vals, err := nonceIncrementedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc6538: extractNoncesIncremented: logs[%d]: %w", i, err)
		}
		registrant, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc6538: extractNoncesIncremented: logs[%d]: unexpected decoded type for registrant: %T", i, vals[0])
		}
		newNonce, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc6538: extractNoncesIncremented: logs[%d]: unexpected decoded type for newNonce: %T", i, vals[1])
		}
		events = append(events, *NewNonceIncrementedEvent(log.Address, registrant, newNonce))
	}
	return events, nil
}
