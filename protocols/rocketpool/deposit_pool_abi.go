package rocketpool

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures from RocketDepositPool.
var (
	depositFn                 = abi.NewFunction("deposit", nil, nil)
	getBalanceFn              = abi.NewFunction("getBalance", nil, abi.NewTypes(abi.Uint256))
	getExcessBalanceFn        = abi.NewFunction("getExcessBalance", nil, abi.NewTypes(abi.Uint256))
	getMaximumDepositAmountFn = abi.NewFunction("getMaximumDepositAmount", nil, abi.NewTypes(abi.Uint256))
)

// Event signatures from RocketDepositPool.
var (
	depositReceivedEvent = abi.NewEvent("DepositReceived", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// EncodeDeposit returns the calldata for deposit().
func EncodeDeposit() []byte {
	return depositFn.SelectorBytes()
}

// EncodeGetBalance returns the calldata for getBalance().
func EncodeGetBalance() []byte {
	return getBalanceFn.SelectorBytes()
}

// DecodeGetBalance decodes the return data of getBalance, in wei.
func DecodeGetBalance(data []byte) (*big.Int, error) {
	out, err := getBalanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetBalance: %w", err)
	}
	return out, nil
}

// EncodeGetExcessBalance returns the calldata for getExcessBalance().
func EncodeGetExcessBalance() []byte {
	return getExcessBalanceFn.SelectorBytes()
}

// DecodeGetExcessBalance decodes the return data of getExcessBalance, in wei.
func DecodeGetExcessBalance(data []byte) (*big.Int, error) {
	out, err := getExcessBalanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetExcessBalance: %w", err)
	}
	return out, nil
}

// EncodeGetMaximumDepositAmount returns the calldata for getMaximumDepositAmount().
func EncodeGetMaximumDepositAmount() []byte {
	return getMaximumDepositAmountFn.SelectorBytes()
}

// DecodeGetMaximumDepositAmount decodes the return data of getMaximumDepositAmount, in wei.
func DecodeGetMaximumDepositAmount(data []byte) (*big.Int, error) {
	out, err := getMaximumDepositAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetMaximumDepositAmount: %w", err)
	}
	return out, nil
}
