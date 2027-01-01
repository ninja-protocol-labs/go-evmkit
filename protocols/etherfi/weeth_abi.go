package etherfi

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from WeETH; eETH() and paused() reuse the LiquidityPool encoders.
var (
	wrapFn           = abi.NewFunction("wrap", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	unwrapFn         = abi.NewFunction("unwrap", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getRateFn        = abi.NewFunction("getRate", nil, abi.NewTypes(abi.Uint256))
	getEETHByWeETHFn = abi.NewFunction("getEETHByWeETH", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	getWeETHByeETHFn = abi.NewFunction("getWeETHByeETH", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	liquidityPoolFn  = abi.NewFunction("liquidityPool", nil, abi.NewTypes(abi.Address))
	wrapWithPermitFn = abi.NewFunction("wrapWithPermit", abi.NewTypes(abi.Uint256, permitInputType), abi.NewTypes(abi.Uint256))
)

// EncodeWrap returns the calldata for wrap(eETHAmount).
func EncodeWrap(eETHAmount *big.Int) ([]byte, error) {
	data, err := wrapFn.EncodeCall(eETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeWrap: %w", err)
	}
	return data, nil
}

// DecodeWrap decodes the return data of wrap, the weETH minted.
func DecodeWrap(data []byte) (*big.Int, error) {
	out, err := wrapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeWrap: %w", err)
	}
	return out, nil
}

// EncodeUnwrap returns the calldata for unwrap(weETHAmount).
func EncodeUnwrap(weETHAmount *big.Int) ([]byte, error) {
	data, err := unwrapFn.EncodeCall(weETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeUnwrap: %w", err)
	}
	return data, nil
}

// DecodeUnwrap decodes the return data of unwrap, the eETH returned.
func DecodeUnwrap(data []byte) (*big.Int, error) {
	out, err := unwrapFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeUnwrap: %w", err)
	}
	return out, nil
}

// EncodeGetRate returns the calldata for getRate().
func EncodeGetRate() []byte {
	return getRateFn.SelectorBytes()
}

// DecodeGetRate decodes the return data of getRate, the eETH per 1e18 weETH.
func DecodeGetRate(data []byte) (*big.Int, error) {
	out, err := getRateFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetRate: %w", err)
	}
	return out, nil
}

// EncodeGetEETHByWeETH returns the calldata for getEETHByWeETH(weETHAmount).
func EncodeGetEETHByWeETH(weETHAmount *big.Int) ([]byte, error) {
	data, err := getEETHByWeETHFn.EncodeCall(weETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeGetEETHByWeETH: %w", err)
	}
	return data, nil
}

// DecodeGetEETHByWeETH decodes the return data of getEETHByWeETH, rounded down.
func DecodeGetEETHByWeETH(data []byte) (*big.Int, error) {
	out, err := getEETHByWeETHFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetEETHByWeETH: %w", err)
	}
	return out, nil
}

// EncodeGetWeETHByEETH returns the calldata for getWeETHByeETH(eETHAmount).
func EncodeGetWeETHByEETH(eETHAmount *big.Int) ([]byte, error) {
	data, err := getWeETHByeETHFn.EncodeCall(eETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeGetWeETHByEETH: %w", err)
	}
	return data, nil
}

// DecodeGetWeETHByEETH decodes the return data of getWeETHByeETH, rounded down.
func DecodeGetWeETHByEETH(data []byte) (*big.Int, error) {
	out, err := getWeETHByeETHFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeGetWeETHByEETH: %w", err)
	}
	return out, nil
}

// EncodeLiquidityPool returns the calldata for liquidityPool().
func EncodeLiquidityPool() []byte {
	return liquidityPoolFn.SelectorBytes()
}

// DecodeLiquidityPool decodes the return data of liquidityPool.
func DecodeLiquidityPool(data []byte) (*types.Address, error) {
	out, err := liquidityPoolFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: decodeLiquidityPool: %w", err)
	}
	return out, nil
}

// EncodeWrapWithPermit returns the calldata for wrapWithPermit(eETHAmount, permit).
func EncodeWrapWithPermit(eETHAmount *big.Int, permit *PermitInput) ([]byte, error) {
	if permit == nil || permit.Signature == nil || permit.Signature.IsZero() {
		return nil, fmt.Errorf("etherfi: encodeWrapWithPermit: permit signature is nil or empty")
	}
	r, s := permit.Signature.RBytes(), permit.Signature.SBytes()
	data, err := wrapWithPermitFn.EncodeCall(eETHAmount, []any{permit.Value, permit.Deadline, permit.Signature.LegacyVByte(), r[:], s[:]})
	if err != nil {
		return nil, fmt.Errorf("etherfi: encodeWrapWithPermit: %w", err)
	}
	return data, nil
}
