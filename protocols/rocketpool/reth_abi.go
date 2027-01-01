package rocketpool

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures from RocketTokenRETH.
var (
	burnFn               = abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil)
	getEthValueFn        = abi.NewFunction("getEthValue", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getRethValueFn       = abi.NewFunction("getRethValue", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getExchangeRateFn    = abi.NewFunction("getExchangeRate", nil, abi.NewTypes(abi.Uint256))
	getTotalCollateralFn = abi.NewFunction("getTotalCollateral", nil, abi.NewTypes(abi.Uint256))
	getCollateralRateFn  = abi.NewFunction("getCollateralRate", nil, abi.NewTypes(abi.Uint256))
)

// Event signatures from RocketTokenRETH.
var (
	tokensMintedEvent = abi.NewEvent("TokensMinted", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	tokensBurnedEvent = abi.NewEvent("TokensBurned", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// EncodeBurn returns the calldata for burn(rethAmount).
func EncodeBurn(rethAmount *big.Int) ([]byte, error) {
	data, err := burnFn.EncodeCall(rethAmount)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: encodeBurn: %w", err)
	}
	return data, nil
}

// EncodeGetEthValue returns the calldata for getEthValue(rethAmount).
func EncodeGetEthValue(rethAmount *big.Int) ([]byte, error) {
	data, err := getEthValueFn.EncodeCall(rethAmount)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: encodeGetEthValue: %w", err)
	}
	return data, nil
}

// DecodeGetEthValue decodes the return data of getEthValue, rounded down.
func DecodeGetEthValue(data []byte) (*big.Int, error) {
	out, err := getEthValueFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetEthValue: %w", err)
	}
	return out, nil
}

// EncodeGetRethValue returns the calldata for getRethValue(ethAmount).
func EncodeGetRethValue(ethAmount *big.Int) ([]byte, error) {
	data, err := getRethValueFn.EncodeCall(ethAmount)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: encodeGetRethValue: %w", err)
	}
	return data, nil
}

// DecodeGetRethValue decodes the return data of getRethValue, rounded down.
func DecodeGetRethValue(data []byte) (*big.Int, error) {
	out, err := getRethValueFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetRethValue: %w", err)
	}
	return out, nil
}

// EncodeGetExchangeRate returns the calldata for getExchangeRate().
func EncodeGetExchangeRate() []byte {
	return getExchangeRateFn.SelectorBytes()
}

// DecodeGetExchangeRate decodes the return data of getExchangeRate, the wei backing 1e18 rETH.
func DecodeGetExchangeRate(data []byte) (*big.Int, error) {
	out, err := getExchangeRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetExchangeRate: %w", err)
	}
	return out, nil
}

// EncodeGetTotalCollateral returns the calldata for getTotalCollateral().
func EncodeGetTotalCollateral() []byte {
	return getTotalCollateralFn.SelectorBytes()
}

// DecodeGetTotalCollateral decodes the return data of getTotalCollateral, in wei.
func DecodeGetTotalCollateral(data []byte) (*big.Int, error) {
	out, err := getTotalCollateralFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetTotalCollateral: %w", err)
	}
	return out, nil
}

// EncodeGetCollateralRate returns the calldata for getCollateralRate().
func EncodeGetCollateralRate() []byte {
	return getCollateralRateFn.SelectorBytes()
}

// DecodeGetCollateralRate decodes the return data of getCollateralRate, a fraction of 1e18.
func DecodeGetCollateralRate(data []byte) (*big.Int, error) {
	out, err := getCollateralRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("rocketpool: decodeGetCollateralRate: %w", err)
	}
	return out, nil
}
