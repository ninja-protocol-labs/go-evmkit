package lido

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from WstETH.
var (
	wrapFn             = abi.NewFunction("wrap", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	unwrapFn           = abi.NewFunction("unwrap", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getWstETHByStETHFn = abi.NewFunction("getWstETHByStETH", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getStETHByWstETHFn = abi.NewFunction("getStETHByWstETH", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	stEthPerTokenFn    = abi.NewFunction("stEthPerToken", nil, abi.NewTypes(abi.Uint256))
	tokensPerStEthFn   = abi.NewFunction("tokensPerStEth", nil, abi.NewTypes(abi.Uint256))
	stETHFn            = abi.NewFunction("stETH", nil, abi.NewTypes(abi.Address))
)

// EncodeWrap returns the calldata for wrap(amount).
func EncodeWrap(amount *big.Int) ([]byte, error) {
	data, err := wrapFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeWrap: %w", err)
	}
	return data, nil
}

// DecodeWrap decodes the return data of wrap: the wstETH minted.
func DecodeWrap(data []byte) (*big.Int, error) {
	out, err := wrapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeWrap: %w", err)
	}
	return out, nil
}

// EncodeUnwrap returns the calldata for unwrap(amount).
func EncodeUnwrap(amount *big.Int) ([]byte, error) {
	data, err := unwrapFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeUnwrap: %w", err)
	}
	return data, nil
}

// DecodeUnwrap decodes the return data of unwrap: the stETH released.
func DecodeUnwrap(data []byte) (*big.Int, error) {
	out, err := unwrapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeUnwrap: %w", err)
	}
	return out, nil
}

// EncodeGetWstETHByStETH returns the calldata for getWstETHByStETH(stETHAmount).
func EncodeGetWstETHByStETH(stETHAmount *big.Int) ([]byte, error) {
	data, err := getWstETHByStETHFn.EncodeCall(stETHAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetWstETHByStETH: %w", err)
	}
	return data, nil
}

// DecodeGetWstETHByStETH decodes the return data of getWstETHByStETH: rounded down.
func DecodeGetWstETHByStETH(data []byte) (*big.Int, error) {
	out, err := getWstETHByStETHFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetWstETHByStETH: %w", err)
	}
	return out, nil
}

// EncodeGetStETHByWstETH returns the calldata for getStETHByWstETH(wstETHAmount).
func EncodeGetStETHByWstETH(wstETHAmount *big.Int) ([]byte, error) {
	data, err := getStETHByWstETHFn.EncodeCall(wstETHAmount)
	if err != nil {
		return nil, fmt.Errorf("lido: encodeGetStETHByWstETH: %w", err)
	}
	return data, nil
}

// DecodeGetStETHByWstETH decodes the return data of getStETHByWstETH: rounded down.
func DecodeGetStETHByWstETH(data []byte) (*big.Int, error) {
	out, err := getStETHByWstETHFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeGetStETHByWstETH: %w", err)
	}
	return out, nil
}

// EncodeStEthPerToken returns the calldata for stEthPerToken().
func EncodeStEthPerToken() []byte {
	return stEthPerTokenFn.SelectorBytes()
}

// DecodeStEthPerToken decodes the return data of stEthPerToken: the stETH one wstETH is worth.
func DecodeStEthPerToken(data []byte) (*big.Int, error) {
	out, err := stEthPerTokenFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeStEthPerToken: %w", err)
	}
	return out, nil
}

// EncodeTokensPerStEth returns the calldata for tokensPerStEth().
func EncodeTokensPerStEth() []byte {
	return tokensPerStEthFn.SelectorBytes()
}

// DecodeTokensPerStEth decodes the return data of tokensPerStEth: the wstETH one stETH is worth.
func DecodeTokensPerStEth(data []byte) (*big.Int, error) {
	out, err := tokensPerStEthFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeTokensPerStEth: %w", err)
	}
	return out, nil
}

// EncodeStETH returns the calldata for stETH().
func EncodeStETH() []byte {
	return stETHFn.SelectorBytes()
}

// DecodeStETH decodes the return data of stETH: the wrapped stETH token.
func DecodeStETH(data []byte) (*types.Address, error) {
	out, err := stETHFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("lido: decodeStETH: %w", err)
	}
	return out, nil
}
