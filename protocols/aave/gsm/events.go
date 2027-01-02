package gsm

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the GSM trades and freezes and the GsmRegistry listing.
var (
	buyAssetEvent = abi.NewEvent("BuyAsset", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	sellAssetEvent = abi.NewEvent("SellAsset", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	swapFreezeEvent = abi.NewEvent("SwapFreeze", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	gsmAddedEvent = abi.NewEvent("GsmAdded", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
	gsmRemovedEvent = abi.NewEvent("GsmRemoved", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
	}, false)
)

// BuyAssetEvent is a decoded BuyAsset log: Originator paid GhoAmount GHO, Fee included, for UnderlyingAmount sent to Receiver.
type BuyAssetEvent struct {
	Contract         *types.Address
	Originator       *types.Address
	Receiver         *types.Address
	UnderlyingAmount *big.Int
	GhoAmount        *big.Int
	Fee              *big.Int
}

func NewBuyAssetEvent(contract *types.Address, originator *types.Address, receiver *types.Address, underlyingAmount *big.Int, ghoAmount *big.Int, fee *big.Int) *BuyAssetEvent {
	return &BuyAssetEvent{
		Contract:         contract,
		Originator:       originator,
		Receiver:         receiver,
		UnderlyingAmount: underlyingAmount,
		GhoAmount:        ghoAmount,
		Fee:              fee,
	}
}

// SellAssetEvent is a decoded SellAsset log: Originator sold UnderlyingAmount and Receiver got GhoAmount minus Fee, since GhoAmount is the gross GHO.
type SellAssetEvent struct {
	Contract         *types.Address
	Originator       *types.Address
	Receiver         *types.Address
	UnderlyingAmount *big.Int
	GhoAmount        *big.Int
	Fee              *big.Int
}

func NewSellAssetEvent(contract *types.Address, originator *types.Address, receiver *types.Address, underlyingAmount *big.Int, ghoAmount *big.Int, fee *big.Int) *SellAssetEvent {
	return &SellAssetEvent{
		Contract:         contract,
		Originator:       originator,
		Receiver:         receiver,
		UnderlyingAmount: underlyingAmount,
		GhoAmount:        ghoAmount,
		Fee:              fee,
	}
}

// SwapFreezeEvent is a decoded SwapFreeze log: Freezer froze swaps when Enabled, else unfroze them.
type SwapFreezeEvent struct {
	Contract *types.Address
	Freezer  *types.Address
	Enabled  bool
}

func NewSwapFreezeEvent(contract *types.Address, freezer *types.Address, enabled bool) *SwapFreezeEvent {
	return &SwapFreezeEvent{
		Contract: contract,
		Freezer:  freezer,
		Enabled:  enabled,
	}
}

// GsmAddedEvent is a decoded GsmAdded log from a GsmRegistry.
type GsmAddedEvent struct {
	Contract   *types.Address
	GsmAddress *types.Address
}

func NewGsmAddedEvent(contract *types.Address, gsmAddress *types.Address) *GsmAddedEvent {
	return &GsmAddedEvent{
		Contract:   contract,
		GsmAddress: gsmAddress,
	}
}

// GsmRemovedEvent is a decoded GsmRemoved log from a GsmRegistry.
type GsmRemovedEvent struct {
	Contract   *types.Address
	GsmAddress *types.Address
}

func NewGsmRemovedEvent(contract *types.Address, gsmAddress *types.Address) *GsmRemovedEvent {
	return &GsmRemovedEvent{
		Contract:   contract,
		GsmAddress: gsmAddress,
	}
}

// ExtractBuyAsset pulls every BuyAsset log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractBuyAsset(logs []core.Log) ([]BuyAssetEvent, error) {
	var events []BuyAssetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !buyAssetEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != buyAssetEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := buyAssetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("gsm: extractBuyAsset: logs[%d]: %w", i, err)
		}
		originator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractBuyAsset: logs[%d]: unexpected decoded type for originator: %T", i, vals[0])
		}
		receiver, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractBuyAsset: logs[%d]: unexpected decoded type for receiver: %T", i, vals[1])
		}
		underlyingAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("gsm: extractBuyAsset: logs[%d]: unexpected decoded type for underlyingAmount: %T", i, vals[2])
		}
		ghoAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("gsm: extractBuyAsset: logs[%d]: unexpected decoded type for ghoAmount: %T", i, vals[3])
		}
		fee, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("gsm: extractBuyAsset: logs[%d]: unexpected decoded type for fee: %T", i, vals[4])
		}
		events = append(events, *NewBuyAssetEvent(log.Address, originator, receiver, underlyingAmount, ghoAmount, fee))
	}
	return events, nil
}

// ExtractSellAsset pulls every SellAsset log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSellAsset(logs []core.Log) ([]SellAssetEvent, error) {
	var events []SellAssetEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !sellAssetEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != sellAssetEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := sellAssetEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("gsm: extractSellAsset: logs[%d]: %w", i, err)
		}
		originator, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSellAsset: logs[%d]: unexpected decoded type for originator: %T", i, vals[0])
		}
		receiver, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSellAsset: logs[%d]: unexpected decoded type for receiver: %T", i, vals[1])
		}
		underlyingAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSellAsset: logs[%d]: unexpected decoded type for underlyingAmount: %T", i, vals[2])
		}
		ghoAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSellAsset: logs[%d]: unexpected decoded type for ghoAmount: %T", i, vals[3])
		}
		fee, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSellAsset: logs[%d]: unexpected decoded type for fee: %T", i, vals[4])
		}
		events = append(events, *NewSellAssetEvent(log.Address, originator, receiver, underlyingAmount, ghoAmount, fee))
	}
	return events, nil
}

// ExtractSwapFreeze pulls every SwapFreeze log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractSwapFreeze(logs []core.Log) ([]SwapFreezeEvent, error) {
	var events []SwapFreezeEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !swapFreezeEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != swapFreezeEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := swapFreezeEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("gsm: extractSwapFreeze: logs[%d]: %w", i, err)
		}
		freezer, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSwapFreeze: logs[%d]: unexpected decoded type for freezer: %T", i, vals[0])
		}
		enabled, ok := vals[1].(bool)
		if !ok {
			return nil, fmt.Errorf("gsm: extractSwapFreeze: logs[%d]: unexpected decoded type for enabled: %T", i, vals[1])
		}
		events = append(events, *NewSwapFreezeEvent(log.Address, freezer, enabled))
	}
	return events, nil
}

// ExtractGsmAdded pulls every GsmAdded log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractGsmAdded(logs []core.Log) ([]GsmAddedEvent, error) {
	var events []GsmAddedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !gsmAddedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != gsmAddedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := gsmAddedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("gsm: extractGsmAdded: logs[%d]: %w", i, err)
		}
		gsmAddress, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractGsmAdded: logs[%d]: unexpected decoded type for gsmAddress: %T", i, vals[0])
		}
		events = append(events, *NewGsmAddedEvent(log.Address, gsmAddress))
	}
	return events, nil
}

// ExtractGsmRemoved pulls every GsmRemoved log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractGsmRemoved(logs []core.Log) ([]GsmRemovedEvent, error) {
	var events []GsmRemovedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !gsmRemovedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != gsmRemovedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := gsmRemovedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("gsm: extractGsmRemoved: logs[%d]: %w", i, err)
		}
		gsmAddress, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("gsm: extractGsmRemoved: logs[%d]: unexpected decoded type for gsmAddress: %T", i, vals[0])
		}
		events = append(events, *NewGsmRemovedEvent(log.Address, gsmAddress))
	}
	return events, nil
}
