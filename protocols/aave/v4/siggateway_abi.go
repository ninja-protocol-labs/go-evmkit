package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures from ISignatureGateway's user-facing surface.
var (
	supplyWithSigFn                   = abi.NewFunction("supplyWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	withdrawWithSigFn                 = abi.NewFunction("withdrawWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	borrowWithSigFn                   = abi.NewFunction("borrowWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	repayWithSigFn                    = abi.NewFunction("repayWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	setUsingAsCollateralWithSigFn     = abi.NewFunction("setUsingAsCollateralWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Bool, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	updateUserRiskPremiumWithSigFn    = abi.NewFunction("updateUserRiskPremiumWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	updateUserDynamicConfigWithSigFn  = abi.NewFunction("updateUserDynamicConfigWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	supplyTypehashFn                  = abi.NewFunction("SUPPLY_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	withdrawTypehashFn                = abi.NewFunction("WITHDRAW_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	borrowTypehashFn                  = abi.NewFunction("BORROW_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	repayTypehashFn                   = abi.NewFunction("REPAY_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	setUsingAsCollateralTypehashFn    = abi.NewFunction("SET_USING_AS_COLLATERAL_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	updateUserRiskPremiumTypehashFn   = abi.NewFunction("UPDATE_USER_RISK_PREMIUM_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	updateUserDynamicConfigTypehashFn = abi.NewFunction("UPDATE_USER_DYNAMIC_CONFIG_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
)

// EncodeSupplyWithSig returns the calldata for supplyWithSig(params, signature).
func EncodeSupplyWithSig(params *SupplyIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSupplyWithSig: params are nil")
	}

	data, err := supplyWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.Amount, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSupplyWithSig: %w", err)
	}
	return data, nil
}

// DecodeSupplyWithSig decodes the shares and amount supplyWithSig returns.
func DecodeSupplyWithSig(data []byte) (*ActionResult, error) {
	vals, err := supplyWithSigFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeSupplyWithSig: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeSupplyWithSig: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyWithSig: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeSupplyWithSig: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeWithdrawWithSig returns the calldata for withdrawWithSig(params, signature).
func EncodeWithdrawWithSig(params *WithdrawIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeWithdrawWithSig: params are nil")
	}

	data, err := withdrawWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.Amount, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeWithdrawWithSig: %w", err)
	}
	return data, nil
}

// DecodeWithdrawWithSig decodes the shares and amount withdrawWithSig returns.
func DecodeWithdrawWithSig(data []byte) (*ActionResult, error) {
	vals, err := withdrawWithSigFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeWithdrawWithSig: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeWithdrawWithSig: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdrawWithSig: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdrawWithSig: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeBorrowWithSig returns the calldata for borrowWithSig(params, signature).
func EncodeBorrowWithSig(params *BorrowIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeBorrowWithSig: params are nil")
	}

	data, err := borrowWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.Amount, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeBorrowWithSig: %w", err)
	}
	return data, nil
}

// DecodeBorrowWithSig decodes the shares and amount borrowWithSig returns.
func DecodeBorrowWithSig(data []byte) (*ActionResult, error) {
	vals, err := borrowWithSigFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeBorrowWithSig: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeBorrowWithSig: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrowWithSig: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrowWithSig: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeRepayWithSig returns the calldata for repayWithSig(params, signature).
func EncodeRepayWithSig(params *RepayIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeRepayWithSig: params are nil")
	}

	data, err := repayWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.Amount, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRepayWithSig: %w", err)
	}
	return data, nil
}

// DecodeRepayWithSig decodes the shares and amount repayWithSig returns.
func DecodeRepayWithSig(data []byte) (*ActionResult, error) {
	vals, err := repayWithSigFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeRepayWithSig: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeRepayWithSig: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepayWithSig: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeRepayWithSig: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeSetUsingAsCollateralWithSig returns the calldata for setUsingAsCollateralWithSig(params, signature).
func EncodeSetUsingAsCollateralWithSig(params *SetUsingAsCollateralIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeSetUsingAsCollateralWithSig: params are nil")
	}

	data, err := setUsingAsCollateralWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.UseAsCollateral, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeSetUsingAsCollateralWithSig: %w", err)
	}
	return data, nil
}

// EncodeUpdateUserRiskPremiumWithSig returns the calldata for updateUserRiskPremiumWithSig(params, signature).
func EncodeUpdateUserRiskPremiumWithSig(params *UpdateUserRiskPremiumIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeUpdateUserRiskPremiumWithSig: params are nil")
	}

	data, err := updateUserRiskPremiumWithSigFn.EncodeCall([]any{params.Spoke, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeUpdateUserRiskPremiumWithSig: %w", err)
	}
	return data, nil
}

// EncodeUpdateUserDynamicConfigWithSig returns the calldata for updateUserDynamicConfigWithSig(params, signature).
func EncodeUpdateUserDynamicConfigWithSig(params *UpdateUserDynamicConfigIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeUpdateUserDynamicConfigWithSig: params are nil")
	}

	data, err := updateUserDynamicConfigWithSigFn.EncodeCall([]any{params.Spoke, params.OnBehalfOf, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeUpdateUserDynamicConfigWithSig: %w", err)
	}
	return data, nil
}

// EncodeSupplyTypehash returns the calldata for SUPPLY_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSupplyTypehash() []byte {
	return supplyTypehashFn.SelectorBytes()
}

// EncodeWithdrawTypehash returns the calldata for WITHDRAW_TYPEHASH(), decoded by DecodeTypehash.
func EncodeWithdrawTypehash() []byte {
	return withdrawTypehashFn.SelectorBytes()
}

// EncodeBorrowTypehash returns the calldata for BORROW_TYPEHASH(), decoded by DecodeTypehash.
func EncodeBorrowTypehash() []byte {
	return borrowTypehashFn.SelectorBytes()
}

// EncodeRepayTypehash returns the calldata for REPAY_TYPEHASH(), decoded by DecodeTypehash.
func EncodeRepayTypehash() []byte {
	return repayTypehashFn.SelectorBytes()
}

// EncodeSetUsingAsCollateralTypehash returns the calldata for SET_USING_AS_COLLATERAL_TYPEHASH(), decoded by DecodeTypehash.
func EncodeSetUsingAsCollateralTypehash() []byte {
	return setUsingAsCollateralTypehashFn.SelectorBytes()
}

// EncodeUpdateUserRiskPremiumTypehash returns the calldata for UPDATE_USER_RISK_PREMIUM_TYPEHASH(), decoded by DecodeTypehash.
func EncodeUpdateUserRiskPremiumTypehash() []byte {
	return updateUserRiskPremiumTypehashFn.SelectorBytes()
}

// EncodeUpdateUserDynamicConfigTypehash returns the calldata for UPDATE_USER_DYNAMIC_CONFIG_TYPEHASH(), decoded by DecodeTypehash.
func EncodeUpdateUserDynamicConfigTypehash() []byte {
	return updateUserDynamicConfigTypehashFn.SelectorBytes()
}
