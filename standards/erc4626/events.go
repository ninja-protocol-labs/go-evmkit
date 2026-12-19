package erc4626

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractDeposits pulls every ERC-4626 Deposit log out of logs, skipping logs whose topic count differs, so filter by Contract afterward.
func ExtractDeposits(logs []core.Log) ([]DepositEvent, error) {
	var deposits []DepositEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !depositEvent.Matches(topic0) || len(log.Topics) != depositEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4626: extractDeposits: logs[%d]: %w", i, err)
		}
		vals, err := depositEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4626: extractDeposits: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractDeposits: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		owner, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractDeposits: logs[%d]: unexpected decoded type for owner: %T", i, vals[1])
		}
		assets, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractDeposits: logs[%d]: unexpected decoded type for assets: %T", i, vals[2])
		}
		shares, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractDeposits: logs[%d]: unexpected decoded type for shares: %T", i, vals[3])
		}
		deposits = append(deposits, *NewDepositEvent(log.Address, sender, owner, assets, shares))
	}
	return deposits, nil
}

// ExtractWithdrawals pulls every ERC-4626 Withdraw log out of logs, like ExtractDeposits.
func ExtractWithdrawals(logs []core.Log) ([]WithdrawEvent, error) {
	var withdrawals []WithdrawEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !withdrawEvent.Matches(topic0) || len(log.Topics) != withdrawEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: %w", i, err)
		}
		vals, err := withdrawEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: %w", i, err)
		}
		sender, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: unexpected decoded type for sender: %T", i, vals[0])
		}
		receiver, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: unexpected decoded type for receiver: %T", i, vals[1])
		}
		owner, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: unexpected decoded type for owner: %T", i, vals[2])
		}
		assets, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: unexpected decoded type for assets: %T", i, vals[3])
		}
		shares, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc4626: extractWithdrawals: logs[%d]: unexpected decoded type for shares: %T", i, vals[4])
		}
		withdrawals = append(withdrawals, *NewWithdrawEvent(log.Address, sender, receiver, owner, assets, shares))
	}
	return withdrawals, nil
}
