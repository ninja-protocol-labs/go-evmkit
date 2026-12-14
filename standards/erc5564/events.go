package erc5564

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractAnnouncements decodes every Announcement log in logs.
func ExtractAnnouncements(logs []core.Log) ([]AnnouncementEvent, error) {
	var events []AnnouncementEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !announcementEvent.Matches(topic0) || len(log.Topics) != announcementEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: %w", i, err)
		}
		vals, err := announcementEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: %w", i, err)
		}
		schemeID, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: unexpected decoded type for schemeId: %T", i, vals[0])
		}
		stealthAddress, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: unexpected decoded type for stealthAddress: %T", i, vals[1])
		}
		caller, ok := vals[2].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: unexpected decoded type for caller: %T", i, vals[2])
		}
		ephemeralPubKey, ok := vals[3].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: unexpected decoded type for ephemeralPubKey: %T", i, vals[3])
		}
		metadata, ok := vals[4].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc5564: extractAnnouncements: logs[%d]: unexpected decoded type for metadata: %T", i, vals[4])
		}
		events = append(events, *NewAnnouncementEvent(log.Address, schemeID, stealthAddress, caller, ephemeralPubKey, metadata))
	}
	return events, nil
}
