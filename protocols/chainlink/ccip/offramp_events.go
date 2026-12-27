package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractExecutionStateChanges decodes every OffRamp ExecutionStateChanged log in logs, skipping other events.
func ExtractExecutionStateChanges(logs []core.Log) ([]ExecutionStateChangedEvent, error) {
	var events []ExecutionStateChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !executionStateChangedEvnt.Matches(log.Topics[0].Array()) || len(log.Topics) != executionStateChangedEvnt.TopicCount() {
			continue
		}

		vals, err := executionStateChangedEvnt.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: %w", i, err)
		}
		sourceChainSelector, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: unexpected decoded type for sourceChainSelector: %T", i, vals[0])
		}
		messageNumber, ok := vals[1].(uint64)
		if !ok {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: unexpected decoded type for messageNumber: %T", i, vals[1])
		}
		messageID, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: unexpected decoded type for messageId: %T", i, vals[2])
		}
		state, ok := vals[3].(uint8)
		if !ok {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: unexpected decoded type for state: %T", i, vals[3])
		}
		if state > uint8(ExecutionStateFailure) {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: state %d, not at most %d", i, state, ExecutionStateFailure)
		}
		returnData, ok := vals[4].([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: extractExecutionStateChanges: logs[%d]: unexpected decoded type for returnData: %T", i, vals[4])
		}
		events = append(events, ExecutionStateChangedEvent{
			Contract:            log.Address,
			SourceChainSelector: sourceChainSelector,
			MessageNumber:       messageNumber,
			MessageID:           *types.NewHashFromBytes(messageID),
			State:               MessageExecutionState(state),
			ReturnData:          returnData,
		})
	}
	return events, nil
}
