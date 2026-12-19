package erc2309

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractConsecutiveTransfers pulls every ConsecutiveTransfer-shaped log out of logs, from any contract, so filter by Contract afterward.
func ExtractConsecutiveTransfers(logs []core.Log) ([]ConsecutiveTransferEvent, error) {
	var transfers []ConsecutiveTransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !consecutiveTransferEvent.Matches(topic0) || len(log.Topics) != consecutiveTransferEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc2309: extractConsecutiveTransfers: logs[%d]: %w", i, err)
		}
		vals, err := consecutiveTransferEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc2309: extractConsecutiveTransfers: logs[%d]: %w", i, err)
		}
		fromTokenID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc2309: extractConsecutiveTransfers: logs[%d]: unexpected decoded type for fromTokenId: %T", i, vals[0])
		}
		toTokenID, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc2309: extractConsecutiveTransfers: logs[%d]: unexpected decoded type for toTokenId: %T", i, vals[1])
		}
		from, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc2309: extractConsecutiveTransfers: logs[%d]: unexpected decoded type for fromAddress: %T", i, vals[2])
		}
		to, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc2309: extractConsecutiveTransfers: logs[%d]: unexpected decoded type for toAddress: %T", i, vals[3])
		}
		transfers = append(transfers, *NewConsecutiveTransferEvent(log.Address, fromTokenID, toTokenID, from, to))
	}
	return transfers, nil
}
