package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from IGiverPositionManager's user-facing surface.
var (
	supplyOnBehalfOfFn = abi.NewFunction("supplyOnBehalfOf", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	repayOnBehalfOfFn  = abi.NewFunction("repayOnBehalfOf", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
)

// Events from IGiverPositionManager.
var (
	supplyOnBehalfOfEvent = abi.NewEvent("SupplyOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	repayOnBehalfOfEvent = abi.NewEvent("RepayOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// EncodeSupplyOnBehalfOf returns the calldata for supplyOnBehalfOf(spoke, reserveId, amount, onBehalfOf).
func EncodeSupplyOnBehalfOf(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := supplyOnBehalfOfFn.EncodeCall(spoke, reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSupplyOnBehalfOf: %w", err)
	}
	return data, nil
}

// DecodeSupplyOnBehalfOf decodes the shares and amount supplyOnBehalfOf returns.
func DecodeSupplyOnBehalfOf(data []byte) (*ActionResult, error) {
	vals, err := supplyOnBehalfOfFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeSupplyOnBehalfOf: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeSupplyOnBehalfOf: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyOnBehalfOf: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyOnBehalfOf: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeRepayOnBehalfOf returns the calldata for repayOnBehalfOf(spoke, reserveId, amount, onBehalfOf).
func EncodeRepayOnBehalfOf(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := repayOnBehalfOfFn.EncodeCall(spoke, reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRepayOnBehalfOf: %w", err)
	}
	return data, nil
}

// DecodeRepayOnBehalfOf decodes the shares and amount repayOnBehalfOf returns.
func DecodeRepayOnBehalfOf(data []byte) (*ActionResult, error) {
	vals, err := repayOnBehalfOfFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeRepayOnBehalfOf: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeRepayOnBehalfOf: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepayOnBehalfOf: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepayOnBehalfOf: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}
