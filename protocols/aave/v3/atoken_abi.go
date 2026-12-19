package v3

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IAToken and IScaledBalanceToken, where POOL() shares dpPoolFn with the data provider.
var (
	underlyingAssetAddressFn        = abi.NewFunction("UNDERLYING_ASSET_ADDRESS", nil, abi.NewTypes(abi.Address))
	reserveTreasuryAddressFn        = abi.NewFunction("RESERVE_TREASURY_ADDRESS", nil, abi.NewTypes(abi.Address))
	getIncentivesControllerFn       = abi.NewFunction("getIncentivesController", nil, abi.NewTypes(abi.Address))
	scaledBalanceOfFn               = abi.NewFunction("scaledBalanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getScaledUserBalanceAndSupplyFn = abi.NewFunction("getScaledUserBalanceAndSupply", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	scaledTotalSupplyFn             = abi.NewFunction("scaledTotalSupply", nil, abi.NewTypes(abi.Uint256))
	getPreviousIndexFn              = abi.NewFunction("getPreviousIndex", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
)

// Events from IAToken and IScaledBalanceToken, and variable debt tokens emit Mint and Burn with the same signatures.
var (
	balanceTransferEvent = abi.NewEvent("BalanceTransfer", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	scaledMintEvent = abi.NewEvent("Mint", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	scaledBurnEvent = abi.NewEvent("Burn", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// EncodeUnderlyingAssetAddress returns the calldata for UNDERLYING_ASSET_ADDRESS().
func EncodeUnderlyingAssetAddress() []byte {
	return underlyingAssetAddressFn.SelectorBytes()
}

// DecodeUnderlyingAssetAddress decodes the return data of UNDERLYING_ASSET_ADDRESS: the reserve's underlying asset.
func DecodeUnderlyingAssetAddress(data []byte) (*types.Address, error) {
	out, err := underlyingAssetAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeUnderlyingAssetAddress: %w", err)
	}
	return out, nil
}

// EncodeReserveTreasuryAddress returns the calldata for RESERVE_TREASURY_ADDRESS().
func EncodeReserveTreasuryAddress() []byte {
	return reserveTreasuryAddressFn.SelectorBytes()
}

// DecodeReserveTreasuryAddress decodes the return data of RESERVE_TREASURY_ADDRESS: the treasury receiving the reserve factor.
func DecodeReserveTreasuryAddress(data []byte) (*types.Address, error) {
	out, err := reserveTreasuryAddressFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeReserveTreasuryAddress: %w", err)
	}
	return out, nil
}

// EncodeGetIncentivesController returns the calldata for getIncentivesController().
func EncodeGetIncentivesController() []byte {
	return getIncentivesControllerFn.SelectorBytes()
}

// DecodeGetIncentivesController decodes the return data of getIncentivesController: the incentives controller, the zero address when none is set.
func DecodeGetIncentivesController(data []byte) (*types.Address, error) {
	out, err := getIncentivesControllerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetIncentivesController: %w", err)
	}
	return out, nil
}

// EncodeScaledBalanceOf returns the calldata for scaledBalanceOf(user).
func EncodeScaledBalanceOf(user *types.Address) ([]byte, error) {
	data, err := scaledBalanceOfFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeScaledBalanceOf: %w", err)
	}
	return data, nil
}

// DecodeScaledBalanceOf decodes the return data of scaledBalanceOf: the user's balance divided by the liquidity index at the last update.
func DecodeScaledBalanceOf(data []byte) (*big.Int, error) {
	out, err := scaledBalanceOfFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeScaledBalanceOf: %w", err)
	}
	return out, nil
}

// EncodeScaledTotalSupply returns the calldata for scaledTotalSupply().
func EncodeScaledTotalSupply() []byte {
	return scaledTotalSupplyFn.SelectorBytes()
}

// DecodeScaledTotalSupply decodes the return data of scaledTotalSupply: the total supply divided by the liquidity index.
func DecodeScaledTotalSupply(data []byte) (*big.Int, error) {
	out, err := scaledTotalSupplyFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeScaledTotalSupply: %w", err)
	}
	return out, nil
}

// EncodeGetPreviousIndex returns the calldata for getPreviousIndex(user).
func EncodeGetPreviousIndex(user *types.Address) ([]byte, error) {
	data, err := getPreviousIndexFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetPreviousIndex: %w", err)
	}
	return data, nil
}

// DecodeGetPreviousIndex decodes the return data of getPreviousIndex: the liquidity index at the user's last balance update, in RAY.
func DecodeGetPreviousIndex(data []byte) (*big.Int, error) {
	out, err := getPreviousIndexFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetPreviousIndex: %w", err)
	}
	return out, nil
}

// EncodeGetScaledUserBalanceAndSupply returns the calldata for getScaledUserBalanceAndSupply(user).
func EncodeGetScaledUserBalanceAndSupply(user *types.Address) ([]byte, error) {
	data, err := getScaledUserBalanceAndSupplyFn.EncodeCall(user)
	if err != nil {
		return nil, fmt.Errorf("aavev3: encodeGetScaledUserBalanceAndSupply: %w", err)
	}
	return data, nil
}

// DecodeGetScaledUserBalanceAndSupply decodes the return data of getScaledUserBalanceAndSupply.
func DecodeGetScaledUserBalanceAndSupply(data []byte) (*ScaledUserBalanceAndSupply, error) {
	vals, err := getScaledUserBalanceAndSupplyFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: decodeGetScaledUserBalanceAndSupply: %w", err)
	}
	balance, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetScaledUserBalanceAndSupply: unexpected decoded type for scaledBalance: %T", vals[0])
	}
	supply, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev3: decodeGetScaledUserBalanceAndSupply: unexpected decoded type for scaledTotalSupply: %T", vals[1])
	}
	return NewScaledUserBalanceAndSupply(balance, supply), nil
}

// ExtractBalanceTransfers pulls every aToken BalanceTransfer log out of logs from any Aave V3 aToken and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractBalanceTransfers(logs []core.Log) ([]BalanceTransferEvent, error) {
	var events []BalanceTransferEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !balanceTransferEvent.Matches(topic0) || len(log.Topics) != balanceTransferEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractBalanceTransfers: logs[%d]: %w", i, err)
		}
		vals, err := balanceTransferEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractBalanceTransfers: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBalanceTransfers: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		to, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBalanceTransfers: logs[%d]: unexpected decoded type for to: %T", i, vals[1])
		}
		value, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBalanceTransfers: logs[%d]: unexpected decoded type for value: %T", i, vals[2])
		}
		index, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractBalanceTransfers: logs[%d]: unexpected decoded type for index: %T", i, vals[3])
		}
		events = append(events, *NewBalanceTransferEvent(log.Address, from, to, value, index))
	}
	return events, nil
}

// ExtractScaledMints pulls every scaled Mint log out of logs from any Aave V3 aToken or variable debt token and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractScaledMints(logs []core.Log) ([]ScaledMintEvent, error) {
	var events []ScaledMintEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !scaledMintEvent.Matches(topic0) || len(log.Topics) != scaledMintEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: %w", i, err)
		}
		vals, err := scaledMintEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: %w", i, err)
		}
		caller, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: unexpected decoded type for caller: %T", i, vals[0])
		}
		onBehalfOf, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: unexpected decoded type for onBehalfOf: %T", i, vals[1])
		}
		value, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: unexpected decoded type for value: %T", i, vals[2])
		}
		balanceIncrease, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: unexpected decoded type for balanceIncrease: %T", i, vals[3])
		}
		index, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledMints: logs[%d]: unexpected decoded type for index: %T", i, vals[4])
		}
		events = append(events, *NewScaledMintEvent(log.Address, caller, onBehalfOf, value, balanceIncrease, index))
	}
	return events, nil
}

// ExtractScaledBurns pulls every scaled Burn log out of logs from any Aave V3 aToken or variable debt token and fails the whole call on one malformed match, so pass only non-removed logs from trusted contracts.
func ExtractScaledBurns(logs []core.Log) ([]ScaledBurnEvent, error) {
	var events []ScaledBurnEvent
	for i, log := range logs {
		if len(log.Topics) == 0 || log.Topics[0] == nil {
			continue
		}
		var topic0 abi.Topic
		copy(topic0[:], log.Topics[0].Bytes())
		if !scaledBurnEvent.Matches(topic0) || len(log.Topics) != scaledBurnEvent.TopicCount() {
			continue
		}

		topics, err := abi.TopicsFromHashes(log.Topics)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: %w", i, err)
		}
		vals, err := scaledBurnEvent.Decode(topics, log.Data)
		if err != nil {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: %w", i, err)
		}
		from, ok := vals[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: unexpected decoded type for from: %T", i, vals[0])
		}
		target, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: unexpected decoded type for target: %T", i, vals[1])
		}
		value, ok := vals[2].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: unexpected decoded type for value: %T", i, vals[2])
		}
		balanceIncrease, ok := vals[3].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: unexpected decoded type for balanceIncrease: %T", i, vals[3])
		}
		index, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("aavev3: extractScaledBurns: logs[%d]: unexpected decoded type for index: %T", i, vals[4])
		}
		events = append(events, *NewScaledBurnEvent(log.Address, from, target, value, balanceIncrease, index))
	}
	return events, nil
}
