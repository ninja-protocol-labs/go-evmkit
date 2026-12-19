package weth

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// ExtractDeposits pulls every Deposit-shaped log out of logs from any WETH9-shaped contract, so filter by Contract afterward.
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
			return nil, fmt.Errorf("weth: extractDeposits: logs[%d]: %w", i, err)
		}
		vals, err := depositEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("weth: extractDeposits: logs[%d]: %w", i, err)
		}
		dst, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("weth: extractDeposits: logs[%d]: unexpected decoded type for dst: %T", i, vals[0])
		}
		wad, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("weth: extractDeposits: logs[%d]: unexpected decoded type for wad: %T", i, vals[1])
		}
		deposits = append(deposits, *NewDepositEvent(log.Address, dst, wad))
	}
	return deposits, nil
}

// ExtractWithdrawals pulls every Withdrawal-shaped log out of logs from any WETH9-shaped contract, so filter by Contract afterward.
func ExtractWithdrawals(logs []core.Log) ([]WithdrawalEvent, error) {
	var withdrawals []WithdrawalEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !withdrawalEvent.Matches(topic0) || len(log.Topics) != withdrawalEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("weth: extractWithdrawals: logs[%d]: %w", i, err)
		}
		vals, err := withdrawalEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("weth: extractWithdrawals: logs[%d]: %w", i, err)
		}
		src, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("weth: extractWithdrawals: logs[%d]: unexpected decoded type for src: %T", i, vals[0])
		}
		wad, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("weth: extractWithdrawals: logs[%d]: unexpected decoded type for wad: %T", i, vals[1])
		}
		withdrawals = append(withdrawals, *NewWithdrawalEvent(log.Address, src, wad))
	}
	return withdrawals, nil
}

// ExtractTransfers pulls every ERC-20 Transfer log out of logs.
// WETH without Deposit/Withdrawal (e.g. Arbitrum's aeWETH) wraps as a mint from and unwraps as a burn to the zero address.
func ExtractTransfers(logs []core.Log) ([]erc20.TransferEvent, error) {
	transfers, err := erc20.ExtractTransfers(logs)
	if err != nil {
		return nil, fmt.Errorf("weth: extractTransfers: %w", err)
	}
	return transfers, nil
}
