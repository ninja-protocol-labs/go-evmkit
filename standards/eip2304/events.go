package eip2304

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractAddressChanges pulls every AddressChanged-shaped log out of logs, from any contract, so filter by Contract afterward.
func ExtractAddressChanges(logs []core.Log) ([]AddressChangedEvent, error) {
	var events []AddressChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !addressChangedEvent.Matches(topic0) || len(log.Topics) != addressChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("eip2304: extractAddressChanges: logs[%d]: %w", i, err)
		}
		vals, err := addressChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("eip2304: extractAddressChanges: logs[%d]: %w", i, err)
		}
		node, ok := vals[0].([]byte)
		if !ok || len(node) != types.HashLength {
			return nil, fmt.Errorf("eip2304: extractAddressChanges: logs[%d]: unexpected decoded type for node: %T", i, vals[0])
		}
		coinType, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("eip2304: extractAddressChanges: logs[%d]: unexpected decoded type for coinType: %T", i, vals[1])
		}
		newAddress, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("eip2304: extractAddressChanges: logs[%d]: unexpected decoded type for newAddress: %T", i, vals[2])
		}
		events = append(events, *NewAddressChangedEvent(log.Address, types.NewHashFromBytes(node), coinType, newAddress))
	}
	return events, nil
}
