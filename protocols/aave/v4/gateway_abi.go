package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from INativeTokenGateway's user-facing surface.
var (
	nativeTokenWrapperFn       = abi.NewFunction("NATIVE_TOKEN_WRAPPER", nil, abi.NewTypes(abi.Address))
	isSpokeRegisteredFn        = abi.NewFunction("isSpokeRegistered", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	rescueGuardianFn           = abi.NewFunction("rescueGuardian", nil, abi.NewTypes(abi.Address))
	supplyNativeFn             = abi.NewFunction("supplyNative", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	supplyAsCollateralNativeFn = abi.NewFunction("supplyAsCollateralNative", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	withdrawNativeFn           = abi.NewFunction("withdrawNative", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	borrowNativeFn             = abi.NewFunction("borrowNative", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
	repayNativeFn              = abi.NewFunction("repayNative", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256))
)

// setSelfAsUserPositionManagerWithSigFn is from IPositionManagerBase, shared by every position manager.
var setSelfAsUserPositionManagerWithSigFn = abi.NewFunction("setSelfAsUserPositionManagerWithSig", abi.NewTypes(abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256, abi.Bytes), nil)

// EncodeNativeTokenWrapper returns the calldata for NATIVE_TOKEN_WRAPPER().
func EncodeNativeTokenWrapper() []byte {
	return nativeTokenWrapperFn.SelectorBytes()
}

// DecodeNativeTokenWrapper decodes the return data of NATIVE_TOKEN_WRAPPER.
func DecodeNativeTokenWrapper(data []byte) (*types.Address, error) {
	out, err := nativeTokenWrapperFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeNativeTokenWrapper: %w", err)
	}
	return out, nil
}

// EncodeIsSpokeRegistered returns the calldata for isSpokeRegistered(spoke).
func EncodeIsSpokeRegistered(spoke *types.Address) ([]byte, error) {
	data, err := isSpokeRegisteredFn.EncodeCall(spoke)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeIsSpokeRegistered: %w", err)
	}
	return data, nil
}

// DecodeIsSpokeRegistered decodes the return data of isSpokeRegistered.
func DecodeIsSpokeRegistered(data []byte) (bool, error) {
	out, err := isSpokeRegisteredFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("aavev4: decodeIsSpokeRegistered: %w", err)
	}
	return out, nil
}

// EncodeRescueGuardian returns the calldata for rescueGuardian().
func EncodeRescueGuardian() []byte {
	return rescueGuardianFn.SelectorBytes()
}

// DecodeRescueGuardian decodes the return data of rescueGuardian.
func DecodeRescueGuardian(data []byte) (*types.Address, error) {
	out, err := rescueGuardianFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeRescueGuardian: %w", err)
	}
	return out, nil
}

// EncodeSetSelfAsUserPositionManagerWithSig returns the calldata for setSelfAsUserPositionManagerWithSig(spoke, onBehalfOf, approve, nonce, deadline, signature).
func EncodeSetSelfAsUserPositionManagerWithSig(spoke, onBehalfOf *types.Address, approve bool, nonce, deadline *big.Int, signature []byte) ([]byte, error) {
	data, err := setSelfAsUserPositionManagerWithSigFn.EncodeCall(spoke, onBehalfOf, approve, nonce, deadline, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetSelfAsUserPositionManagerWithSig: %w", err)
	}
	return data, nil
}

// EncodeSupplyNative returns the calldata for supplyNative(spoke, reserveId, amount).
func EncodeSupplyNative(spoke *types.Address, reserveID, amount *big.Int) ([]byte, error) {
	data, err := supplyNativeFn.EncodeCall(spoke, reserveID, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSupplyNative: %w", err)
	}
	return data, nil
}

// DecodeSupplyNative decodes the shares and amount supplyNative returns.
func DecodeSupplyNative(data []byte) (*ActionResult, error) {
	vals, err := supplyNativeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeSupplyNative: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeSupplyNative: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyNative: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyNative: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeSupplyAsCollateralNative returns the calldata for supplyAsCollateralNative(spoke, reserveId, amount).
func EncodeSupplyAsCollateralNative(spoke *types.Address, reserveID, amount *big.Int) ([]byte, error) {
	data, err := supplyAsCollateralNativeFn.EncodeCall(spoke, reserveID, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSupplyAsCollateralNative: %w", err)
	}
	return data, nil
}

// DecodeSupplyAsCollateralNative decodes the shares and amount supplyAsCollateralNative returns.
func DecodeSupplyAsCollateralNative(data []byte) (*ActionResult, error) {
	vals, err := supplyAsCollateralNativeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeSupplyAsCollateralNative: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeSupplyAsCollateralNative: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyAsCollateralNative: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyAsCollateralNative: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeWithdrawNative returns the calldata for withdrawNative(spoke, reserveId, amount).
func EncodeWithdrawNative(spoke *types.Address, reserveID, amount *big.Int) ([]byte, error) {
	data, err := withdrawNativeFn.EncodeCall(spoke, reserveID, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeWithdrawNative: %w", err)
	}
	return data, nil
}

// DecodeWithdrawNative decodes the shares and amount withdrawNative returns.
func DecodeWithdrawNative(data []byte) (*ActionResult, error) {
	vals, err := withdrawNativeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeWithdrawNative: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeWithdrawNative: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdrawNative: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdrawNative: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeBorrowNative returns the calldata for borrowNative(spoke, reserveId, amount).
func EncodeBorrowNative(spoke *types.Address, reserveID, amount *big.Int) ([]byte, error) {
	data, err := borrowNativeFn.EncodeCall(spoke, reserveID, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeBorrowNative: %w", err)
	}
	return data, nil
}

// DecodeBorrowNative decodes the shares and amount borrowNative returns.
func DecodeBorrowNative(data []byte) (*ActionResult, error) {
	vals, err := borrowNativeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeBorrowNative: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeBorrowNative: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrowNative: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrowNative: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeRepayNative returns the calldata for repayNative(spoke, reserveId, amount).
func EncodeRepayNative(spoke *types.Address, reserveID, amount *big.Int) ([]byte, error) {
	data, err := repayNativeFn.EncodeCall(spoke, reserveID, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRepayNative: %w", err)
	}
	return data, nil
}

// DecodeRepayNative decodes the shares and amount repayNative returns.
func DecodeRepayNative(data []byte) (*ActionResult, error) {
	vals, err := repayNativeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeRepayNative: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeRepayNative: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepayNative: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepayNative: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}
