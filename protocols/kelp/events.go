package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Event signatures of the Kelp deposit, withdrawal and price logs, with rsETH Transfer and Approval left to erc20.
var (
	ethDepositEvent = abi.NewEvent("ETHDeposit", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.String},
	}, false)
	assetDepositEvent = abi.NewEvent("AssetDeposit", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.String},
	}, false)
	assetWithdrawalQueuedEvent = abi.NewEvent("AssetWithdrawalQueued", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256, Indexed: true},
	}, false)
	assetWithdrawalFinalizedEvent = abi.NewEvent("AssetWithdrawalFinalized", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	instantWithdrawalFeeCollectedEvent = abi.NewEvent("InstantWithdrawalFeeCollected", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	referralIDEmittedEvent = abi.NewEvent("ReferralIdEmitted", []abi.EventParam{
		{Type: abi.String},
	}, false)
	assetUnlockedEvent = abi.NewEvent("AssetUnlocked", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	rsETHPriceUpdateEvent = abi.NewEvent("RsETHPriceUpdate", []abi.EventParam{
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// ETHDepositEvent is a decoded ETHDeposit log: Depositor deposited DepositAmount ETH for RSETHMintAmount rsETH under ReferralID.
type ETHDepositEvent struct {
	Contract        *types.Address
	Depositor       *types.Address
	DepositAmount   *big.Int
	RSETHMintAmount *big.Int
	ReferralID      string
}

func NewETHDepositEvent(contract *types.Address, depositor *types.Address, depositAmount *big.Int, rsETHMintAmount *big.Int, referralID string) *ETHDepositEvent {
	return &ETHDepositEvent{
		Contract:        contract,
		Depositor:       depositor,
		DepositAmount:   depositAmount,
		RSETHMintAmount: rsETHMintAmount,
		ReferralID:      referralID,
	}
}

// AssetDepositEvent is a decoded AssetDeposit log: Depositor deposited DepositAmount of Asset for RSETHMintAmount rsETH under ReferralID.
type AssetDepositEvent struct {
	Contract        *types.Address
	Depositor       *types.Address
	Asset           *types.Address
	DepositAmount   *big.Int
	RSETHMintAmount *big.Int
	ReferralID      string
}

func NewAssetDepositEvent(contract *types.Address, depositor *types.Address, asset *types.Address, depositAmount *big.Int, rsETHMintAmount *big.Int, referralID string) *AssetDepositEvent {
	return &AssetDepositEvent{
		Contract:        contract,
		Depositor:       depositor,
		Asset:           asset,
		DepositAmount:   depositAmount,
		RSETHMintAmount: rsETHMintAmount,
		ReferralID:      referralID,
	}
}

// AssetWithdrawalQueuedEvent is a decoded AssetWithdrawalQueued log: Withdrawer queued RSETHUnstaked rsETH for Asset under UserNonce.
type AssetWithdrawalQueuedEvent struct {
	Contract      *types.Address
	Withdrawer    *types.Address
	Asset         *types.Address
	RSETHUnstaked *big.Int
	UserNonce     *big.Int
}

func NewAssetWithdrawalQueuedEvent(contract *types.Address, withdrawer *types.Address, asset *types.Address, rsETHUnstaked *big.Int, userNonce *big.Int) *AssetWithdrawalQueuedEvent {
	return &AssetWithdrawalQueuedEvent{
		Contract:      contract,
		Withdrawer:    withdrawer,
		Asset:         asset,
		RSETHUnstaked: rsETHUnstaked,
		UserNonce:     userNonce,
	}
}

// AssetWithdrawalFinalizedEvent is a decoded AssetWithdrawalFinalized log: Withdrawer received AmountReceived of Asset for AmountBurned rsETH, by claim or instant withdrawal.
type AssetWithdrawalFinalizedEvent struct {
	Contract       *types.Address
	Withdrawer     *types.Address
	Asset          *types.Address
	AmountBurned   *big.Int
	AmountReceived *big.Int
}

func NewAssetWithdrawalFinalizedEvent(contract *types.Address, withdrawer *types.Address, asset *types.Address, amountBurned *big.Int, amountReceived *big.Int) *AssetWithdrawalFinalizedEvent {
	return &AssetWithdrawalFinalizedEvent{
		Contract:       contract,
		Withdrawer:     withdrawer,
		Asset:          asset,
		AmountBurned:   amountBurned,
		AmountReceived: amountReceived,
	}
}

// InstantWithdrawalFeeCollectedEvent is a decoded InstantWithdrawalFeeCollected log: User paid Fee of Asset on an instant withdrawal.
type InstantWithdrawalFeeCollectedEvent struct {
	Contract *types.Address
	User     *types.Address
	Asset    *types.Address
	Fee      *big.Int
}

func NewInstantWithdrawalFeeCollectedEvent(contract *types.Address, user *types.Address, asset *types.Address, fee *big.Int) *InstantWithdrawalFeeCollectedEvent {
	return &InstantWithdrawalFeeCollectedEvent{
		Contract: contract,
		User:     user,
		Asset:    asset,
		Fee:      fee,
	}
}

// ReferralIDEmittedEvent is a decoded ReferralIdEmitted log: a withdrawal call was tagged with ReferralID.
type ReferralIDEmittedEvent struct {
	Contract   *types.Address
	ReferralID string
}

func NewReferralIDEmittedEvent(contract *types.Address, referralID string) *ReferralIDEmittedEvent {
	return &ReferralIDEmittedEvent{
		Contract:   contract,
		ReferralID: referralID,
	}
}

// AssetUnlockedEvent is a decoded AssetUnlocked log: the operator unlocked AssetAmount of Asset for RSETHAmount rsETH at RSETHPrice and AssetPrice.
type AssetUnlockedEvent struct {
	Contract    *types.Address
	Asset       *types.Address
	RSETHAmount *big.Int
	AssetAmount *big.Int
	RSETHPrice  *big.Int
	AssetPrice  *big.Int
}

func NewAssetUnlockedEvent(contract *types.Address, asset *types.Address, rsETHAmount *big.Int, assetAmount *big.Int, rsETHPrice *big.Int, assetPrice *big.Int) *AssetUnlockedEvent {
	return &AssetUnlockedEvent{
		Contract:    contract,
		Asset:       asset,
		RSETHAmount: rsETHAmount,
		AssetAmount: assetAmount,
		RSETHPrice:  rsETHPrice,
		AssetPrice:  assetPrice,
	}
}

// RSETHPriceUpdateEvent is a decoded RsETHPriceUpdate log: the rsETH price moved from OldPrice to NewPrice.
type RSETHPriceUpdateEvent struct {
	Contract *types.Address
	NewPrice *big.Int
	OldPrice *big.Int
}

func NewRSETHPriceUpdateEvent(contract *types.Address, newPrice *big.Int, oldPrice *big.Int) *RSETHPriceUpdateEvent {
	return &RSETHPriceUpdateEvent{
		Contract: contract,
		NewPrice: newPrice,
		OldPrice: oldPrice,
	}
}

// ExtractETHDeposit pulls every ETHDeposit log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractETHDeposit(logs []core.Log) ([]ETHDepositEvent, error) {
	var events []ETHDepositEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !ethDepositEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != ethDepositEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := ethDepositEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractETHDeposit: logs[%d]: %w", i, err)
		}
		depositor, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractETHDeposit: logs[%d]: unexpected decoded type for depositor: %T", i, vals[0])
		}
		depositAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractETHDeposit: logs[%d]: unexpected decoded type for depositAmount: %T", i, vals[1])
		}
		rsETHMintAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractETHDeposit: logs[%d]: unexpected decoded type for rsETHMintAmount: %T", i, vals[2])
		}
		referralID, ok := vals[3].(string)
		if !ok {
			return nil, fmt.Errorf("kelp: extractETHDeposit: logs[%d]: unexpected decoded type for referralID: %T", i, vals[3])
		}
		events = append(events, *NewETHDepositEvent(log.Address, depositor, depositAmount, rsETHMintAmount, referralID))
	}
	return events, nil
}

// ExtractAssetDeposit pulls every AssetDeposit log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAssetDeposit(logs []core.Log) ([]AssetDepositEvent, error) {
	var events []AssetDepositEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !assetDepositEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != assetDepositEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := assetDepositEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractAssetDeposit: logs[%d]: %w", i, err)
		}
		depositor, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetDeposit: logs[%d]: unexpected decoded type for depositor: %T", i, vals[0])
		}
		asset, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetDeposit: logs[%d]: unexpected decoded type for asset: %T", i, vals[1])
		}
		depositAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetDeposit: logs[%d]: unexpected decoded type for depositAmount: %T", i, vals[2])
		}
		rsETHMintAmount, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetDeposit: logs[%d]: unexpected decoded type for rsETHMintAmount: %T", i, vals[3])
		}
		referralID, ok := vals[4].(string)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetDeposit: logs[%d]: unexpected decoded type for referralID: %T", i, vals[4])
		}
		events = append(events, *NewAssetDepositEvent(log.Address, depositor, asset, depositAmount, rsETHMintAmount, referralID))
	}
	return events, nil
}

// ExtractAssetWithdrawalQueued pulls every AssetWithdrawalQueued log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAssetWithdrawalQueued(logs []core.Log) ([]AssetWithdrawalQueuedEvent, error) {
	var events []AssetWithdrawalQueuedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !assetWithdrawalQueuedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != assetWithdrawalQueuedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := assetWithdrawalQueuedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalQueued: logs[%d]: %w", i, err)
		}
		withdrawer, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalQueued: logs[%d]: unexpected decoded type for withdrawer: %T", i, vals[0])
		}
		asset, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalQueued: logs[%d]: unexpected decoded type for asset: %T", i, vals[1])
		}
		rsETHUnstaked, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalQueued: logs[%d]: unexpected decoded type for rsETHUnstaked: %T", i, vals[2])
		}
		userNonce, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalQueued: logs[%d]: unexpected decoded type for userNonce: %T", i, vals[3])
		}
		events = append(events, *NewAssetWithdrawalQueuedEvent(log.Address, withdrawer, asset, rsETHUnstaked, userNonce))
	}
	return events, nil
}

// ExtractAssetWithdrawalFinalized pulls every AssetWithdrawalFinalized log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAssetWithdrawalFinalized(logs []core.Log) ([]AssetWithdrawalFinalizedEvent, error) {
	var events []AssetWithdrawalFinalizedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !assetWithdrawalFinalizedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != assetWithdrawalFinalizedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := assetWithdrawalFinalizedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalFinalized: logs[%d]: %w", i, err)
		}
		withdrawer, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalFinalized: logs[%d]: unexpected decoded type for withdrawer: %T", i, vals[0])
		}
		asset, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalFinalized: logs[%d]: unexpected decoded type for asset: %T", i, vals[1])
		}
		amountBurned, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalFinalized: logs[%d]: unexpected decoded type for amountBurned: %T", i, vals[2])
		}
		amountReceived, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetWithdrawalFinalized: logs[%d]: unexpected decoded type for amountReceived: %T", i, vals[3])
		}
		events = append(events, *NewAssetWithdrawalFinalizedEvent(log.Address, withdrawer, asset, amountBurned, amountReceived))
	}
	return events, nil
}

// ExtractInstantWithdrawalFeeCollected pulls every InstantWithdrawalFeeCollected log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractInstantWithdrawalFeeCollected(logs []core.Log) ([]InstantWithdrawalFeeCollectedEvent, error) {
	var events []InstantWithdrawalFeeCollectedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !instantWithdrawalFeeCollectedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != instantWithdrawalFeeCollectedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := instantWithdrawalFeeCollectedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractInstantWithdrawalFeeCollected: logs[%d]: %w", i, err)
		}
		user, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractInstantWithdrawalFeeCollected: logs[%d]: unexpected decoded type for user: %T", i, vals[0])
		}
		asset, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractInstantWithdrawalFeeCollected: logs[%d]: unexpected decoded type for asset: %T", i, vals[1])
		}
		fee, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractInstantWithdrawalFeeCollected: logs[%d]: unexpected decoded type for fee: %T", i, vals[2])
		}
		events = append(events, *NewInstantWithdrawalFeeCollectedEvent(log.Address, user, asset, fee))
	}
	return events, nil
}

// ExtractReferralIDEmitted pulls every ReferralIdEmitted log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractReferralIDEmitted(logs []core.Log) ([]ReferralIDEmittedEvent, error) {
	var events []ReferralIDEmittedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !referralIDEmittedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != referralIDEmittedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := referralIDEmittedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractReferralIDEmitted: logs[%d]: %w", i, err)
		}
		referralID, ok := vals[0].(string)
		if !ok {
			return nil, fmt.Errorf("kelp: extractReferralIDEmitted: logs[%d]: unexpected decoded type for referralID: %T", i, vals[0])
		}
		events = append(events, *NewReferralIDEmittedEvent(log.Address, referralID))
	}
	return events, nil
}

// ExtractAssetUnlocked pulls every AssetUnlocked log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractAssetUnlocked(logs []core.Log) ([]AssetUnlockedEvent, error) {
	var events []AssetUnlockedEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !assetUnlockedEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != assetUnlockedEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := assetUnlockedEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractAssetUnlocked: logs[%d]: %w", i, err)
		}
		asset, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetUnlocked: logs[%d]: unexpected decoded type for asset: %T", i, vals[0])
		}
		rsETHAmount, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetUnlocked: logs[%d]: unexpected decoded type for rsETHAmount: %T", i, vals[1])
		}
		assetAmount, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetUnlocked: logs[%d]: unexpected decoded type for assetAmount: %T", i, vals[2])
		}
		rsETHPrice, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetUnlocked: logs[%d]: unexpected decoded type for rsETHPrice: %T", i, vals[3])
		}
		assetPrice, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractAssetUnlocked: logs[%d]: unexpected decoded type for assetPrice: %T", i, vals[4])
		}
		events = append(events, *NewAssetUnlockedEvent(log.Address, asset, rsETHAmount, assetAmount, rsETHPrice, assetPrice))
	}
	return events, nil
}

// ExtractRSETHPriceUpdate pulls every RsETHPriceUpdate log out of logs and fails the whole call on one malformed match, so filter by Contract afterward.
func ExtractRSETHPriceUpdate(logs []core.Log) ([]RSETHPriceUpdateEvent, error) {
	var events []RSETHPriceUpdateEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !rsETHPriceUpdateEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != rsETHPriceUpdateEvent.TopicCount() {
			continue
		}

		topics := abi.TopicsFromHashes(log.Topics)
		vals, err := rsETHPriceUpdateEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("kelp: extractRSETHPriceUpdate: logs[%d]: %w", i, err)
		}
		newPrice, ok := vals[0].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractRSETHPriceUpdate: logs[%d]: unexpected decoded type for newPrice: %T", i, vals[0])
		}
		oldPrice, ok := vals[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("kelp: extractRSETHPriceUpdate: logs[%d]: unexpected decoded type for oldPrice: %T", i, vals[1])
		}
		events = append(events, *NewRSETHPriceUpdateEvent(log.Address, newPrice, oldPrice))
	}
	return events, nil
}
