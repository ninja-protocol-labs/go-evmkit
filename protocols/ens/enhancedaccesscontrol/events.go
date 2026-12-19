package enhancedaccesscontrol

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractRolesChanged pulls every EACRolesChanged log out of logs, so filter by Contract afterward.
func ExtractRolesChanged(logs []core.Log) ([]RolesChangedEvent, error) {
	var events []RolesChangedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !rolesChangedEvent.Matches(topic0) || len(log.Topics) != rolesChangedEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("enhancedaccesscontrol: extractRolesChanged: logs[%d]: %w", i, err)
		}
		vals, err := rolesChangedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("enhancedaccesscontrol: extractRolesChanged: logs[%d]: %w", i, err)
		}
		resource, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("enhancedaccesscontrol: extractRolesChanged: logs[%d]: unexpected decoded type for resource: %T", i, vals[0])
		}
		account, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("enhancedaccesscontrol: extractRolesChanged: logs[%d]: unexpected decoded type for account: %T", i, vals[1])
		}
		oldRoleBitmap, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("enhancedaccesscontrol: extractRolesChanged: logs[%d]: unexpected decoded type for oldRoleBitmap: %T", i, vals[2])
		}
		newRoleBitmap, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("enhancedaccesscontrol: extractRolesChanged: logs[%d]: unexpected decoded type for newRoleBitmap: %T", i, vals[3])
		}
		events = append(events, *NewRolesChangedEvent(log.Address, resource, account, oldRoleBitmap, newRoleBitmap))
	}
	return events, nil
}
