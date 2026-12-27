package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractMessageExecutions decodes every Router MessageExecuted log in logs, skipping other events.
func ExtractMessageExecutions(logs []core.Log) ([]MessageExecutedEvent, error) {
	var events []MessageExecutedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !routerMessageExecutedEvt.Matches(log.Topics[0].Array()) || len(log.Topics) != routerMessageExecutedEvt.TopicCount() {
			continue
		}

		vals, err := routerMessageExecutedEvt.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("ccip: extractMessageExecutions: logs[%d]: %w", i, err)
		}
		messageID, ok := vals[0].([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: extractMessageExecutions: logs[%d]: unexpected decoded type for messageId: %T", i, vals[0])
		}
		sourceChainSelector, ok := vals[1].(uint64)
		if !ok {
			return nil, fmt.Errorf("ccip: extractMessageExecutions: logs[%d]: unexpected decoded type for sourceChainSelector: %T", i, vals[1])
		}
		offRamp, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: extractMessageExecutions: logs[%d]: unexpected decoded type for offRamp: %T", i, vals[2])
		}
		calldataHash, ok := vals[3].([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: extractMessageExecutions: logs[%d]: unexpected decoded type for calldataHash: %T", i, vals[3])
		}
		events = append(events, MessageExecutedEvent{
			Contract:            log.Address,
			MessageID:           *types.NewHashFromBytes(messageID),
			SourceChainSelector: sourceChainSelector,
			OffRamp:             *offRamp,
			CalldataHash:        *types.NewHashFromBytes(calldataHash),
		})
	}
	return events, nil
}
