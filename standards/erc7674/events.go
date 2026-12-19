package erc7674

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractTransientApprovals decodes every TransientApproval log in logs, though tokens may skip the event, as OpenZeppelin's does.
func ExtractTransientApprovals(logs []core.Log) ([]TransientApprovalEvent, error) {
	var events []TransientApprovalEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !transientApprovalEvent.Matches(topic0) || len(log.Topics) != transientApprovalEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc7674: extractTransientApprovals: logs[%d]: %w", i, err)
		}
		vals, err := transientApprovalEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc7674: extractTransientApprovals: logs[%d]: %w", i, err)
		}
		owner, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7674: extractTransientApprovals: logs[%d]: unexpected decoded type for owner: %T", i, vals[0])
		}
		spender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7674: extractTransientApprovals: logs[%d]: unexpected decoded type for spender: %T", i, vals[1])
		}
		value, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7674: extractTransientApprovals: logs[%d]: unexpected decoded type for value: %T", i, vals[2])
		}
		events = append(events, *NewTransientApprovalEvent(log.Address, owner, spender, value))
	}
	return events, nil
}
