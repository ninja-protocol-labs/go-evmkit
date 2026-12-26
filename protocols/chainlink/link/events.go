package link

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractTransfers pulls every ERC-677 Transfer log out of logs, skipping the ERC-20 Transfer each transferAndCall also emits, so filter by Contract afterward.
func ExtractTransfers(logs []core.Log) ([]TransferEvent, error) {
	var transfers []TransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !transferEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != transferEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := transferEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("link: extractTransfers: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("link: extractTransfers: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("link: extractTransfers: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		value, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("link: extractTransfers: logs[%d]: unexpected decoded type for value: %T", i, vals[2])
		}
		data, ok := vals[3].([]byte)
		if !ok {
			return nil, fmt.Errorf("link: extractTransfers: logs[%d]: unexpected decoded type for data: %T", i, vals[3])
		}
		transfers = append(transfers, *NewTransferEvent(log.Address, from, to, value, data))
	}
	return transfers, nil
}
