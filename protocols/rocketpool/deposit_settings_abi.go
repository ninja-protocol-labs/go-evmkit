package rocketpool

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures from RocketDAOProtocolSettingsDeposit.
var (
	getDepositEnabledFn         = abi.NewFunction("getDepositEnabled", nil, abi.NewTypes(abi.Bool))
	getAssignDepositsEnabledFn  = abi.NewFunction("getAssignDepositsEnabled", nil, abi.NewTypes(abi.Bool))
	getMinimumDepositFn         = abi.NewFunction("getMinimumDeposit", nil, abi.NewTypes(abi.Uint256))
	getMaximumDepositPoolSizeFn = abi.NewFunction("getMaximumDepositPoolSize", nil, abi.NewTypes(abi.Uint256))
	getDepositFeeFn             = abi.NewFunction("getDepositFee", nil, abi.NewTypes(abi.Uint256))
)

// EncodeGetDepositEnabled returns the calldata for getDepositEnabled().
func EncodeGetDepositEnabled() []byte {
	return getDepositEnabledFn.SelectorBytes()
}

// DecodeGetDepositEnabled decodes the return data of getDepositEnabled.
func DecodeGetDepositEnabled(data []byte) (bool, error) {
	out, err := getDepositEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("rocketpool: decodeGetDepositEnabled: %w", err)
	}
	return out, nil
}

// EncodeGetAssignDepositsEnabled returns the calldata for getAssignDepositsEnabled().
func EncodeGetAssignDepositsEnabled() []byte {
	return getAssignDepositsEnabledFn.SelectorBytes()
}

// DecodeGetAssignDepositsEnabled decodes the return data of getAssignDepositsEnabled.
func DecodeGetAssignDepositsEnabled(data []byte) (bool, error) {
	out, err := getAssignDepositsEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("rocketpool: decodeGetAssignDepositsEnabled: %w", err)
	}
	return out, nil
}

// EncodeGetMinimumDeposit returns the calldata for getMinimumDeposit().
func EncodeGetMinimumDeposit() []byte {
	return getMinimumDepositFn.SelectorBytes()
}

// DecodeGetMinimumDeposit decodes the return data of getMinimumDeposit, in wei.
func DecodeGetMinimumDeposit(data []byte) (*big.Int, error) {
	out, err := getMinimumDepositFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetMinimumDeposit: %w", err)
	}
	return out, nil
}

// EncodeGetMaximumDepositPoolSize returns the calldata for getMaximumDepositPoolSize().
func EncodeGetMaximumDepositPoolSize() []byte {
	return getMaximumDepositPoolSizeFn.SelectorBytes()
}

// DecodeGetMaximumDepositPoolSize decodes the return data of getMaximumDepositPoolSize, in wei.
func DecodeGetMaximumDepositPoolSize(data []byte) (*big.Int, error) {
	out, err := getMaximumDepositPoolSizeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetMaximumDepositPoolSize: %w", err)
	}
	return out, nil
}

// EncodeGetDepositFee returns the calldata for getDepositFee().
func EncodeGetDepositFee() []byte {
	return getDepositFeeFn.SelectorBytes()
}

// DecodeGetDepositFee decodes the return data of getDepositFee, a fraction of 1e18.
func DecodeGetDepositFee(data []byte) (*big.Int, error) {
	out, err := getDepositFeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetDepositFee: %w", err)
	}
	return out, nil
}
