package erc6551

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractAccountsCreated decodes every ERC6551AccountCreated log in logs.
func ExtractAccountsCreated(logs []core.Log) ([]AccountCreatedEvent, error) {
	var events []AccountCreatedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !accountCreatedEvent.Matches(topic0) || len(log.Topics) != accountCreatedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: %w", i, err)
		}
		vals, err := accountCreatedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: %w", i, err)
		}
		account, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: unexpected decoded type for account: %T", i, vals[0])
		}
		implementation, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: unexpected decoded type for implementation: %T", i, vals[1])
		}
		salt, ok := vals[2].([]byte)
		if !ok || len(salt) != 32 {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: unexpected decoded value for salt: %T", i, vals[2])
		}
		chainID, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: unexpected decoded type for chainId: %T", i, vals[3])
		}
		tokenContract, ok := vals[4].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: unexpected decoded type for tokenContract: %T", i, vals[4])
		}
		tokenID, ok := vals[5].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc6551: extractAccountsCreated: logs[%d]: unexpected decoded type for tokenId: %T", i, vals[5])
		}
		events = append(events, *NewAccountCreatedEvent(log.Address, account, NewBinding(implementation, [32]byte(salt), chainID, tokenContract, tokenID)))
	}
	return events, nil
}
