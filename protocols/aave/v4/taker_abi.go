package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from ITakerPositionManager's user-facing surface.
var (
	withdrawAllowanceFn         = abi.NewFunction("withdrawAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	borrowAllowanceFn           = abi.NewFunction("borrowAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	approveWithdrawFn           = abi.NewFunction("approveWithdraw", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint256), nil)
	approveBorrowFn             = abi.NewFunction("approveBorrow", abi.NewTypes(abi.Address, abi.Uint256, abi.Address, abi.Uint256), nil)
	renounceWithdrawAllowanceFn = abi.NewFunction("renounceWithdrawAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Address), nil)
	renounceBorrowAllowanceFn   = abi.NewFunction("renounceBorrowAllowance", abi.NewTypes(abi.Address, abi.Uint256, abi.Address), nil)
	withdrawOnBehalfOfFn        = abi.NewFunction("withdrawOnBehalfOf", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	borrowOnBehalfOfFn          = abi.NewFunction("borrowOnBehalfOf", abi.NewTypes(abi.Address, abi.Uint256, abi.Uint256, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
)

// Events from ITakerPositionManager.
var (
	withdrawApprovalEvent = abi.NewEvent("WithdrawApproval", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	borrowApprovalEvent = abi.NewEvent("BorrowApproval", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
	}, false)
	withdrawOnBehalfOfEvent = abi.NewEvent("WithdrawOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	borrowOnBehalfOfEvent = abi.NewEvent("BorrowOnBehalfOf", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// EncodeWithdrawAllowance returns the calldata for withdrawAllowance(spoke, reserveId, owner, spender).
func EncodeWithdrawAllowance(spoke *types.Address, reserveID *big.Int, owner, spender *types.Address) ([]byte, error) {
	data, err := withdrawAllowanceFn.EncodeCall(spoke, reserveID, owner, spender)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeWithdrawAllowance: %w", err)
	}
	return data, nil
}

// DecodeWithdrawAllowance decodes the return data of withdrawAllowance.
func DecodeWithdrawAllowance(data []byte) (*big.Int, error) {
	out, err := withdrawAllowanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeWithdrawAllowance: %w", err)
	}
	return out, nil
}

// EncodeBorrowAllowance returns the calldata for borrowAllowance(spoke, reserveId, owner, spender).
func EncodeBorrowAllowance(spoke *types.Address, reserveID *big.Int, owner, spender *types.Address) ([]byte, error) {
	data, err := borrowAllowanceFn.EncodeCall(spoke, reserveID, owner, spender)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeBorrowAllowance: %w", err)
	}
	return data, nil
}

// DecodeBorrowAllowance decodes the return data of borrowAllowance.
func DecodeBorrowAllowance(data []byte) (*big.Int, error) {
	out, err := borrowAllowanceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeBorrowAllowance: %w", err)
	}
	return out, nil
}

// EncodeApproveWithdraw returns the calldata for approveWithdraw(spoke, reserveId, spender, amount).
func EncodeApproveWithdraw(spoke *types.Address, reserveID *big.Int, spender *types.Address, amount *big.Int) ([]byte, error) {
	data, err := approveWithdrawFn.EncodeCall(spoke, reserveID, spender, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeApproveWithdraw: %w", err)
	}
	return data, nil
}

// EncodeApproveBorrow returns the calldata for approveBorrow(spoke, reserveId, spender, amount).
func EncodeApproveBorrow(spoke *types.Address, reserveID *big.Int, spender *types.Address, amount *big.Int) ([]byte, error) {
	data, err := approveBorrowFn.EncodeCall(spoke, reserveID, spender, amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeApproveBorrow: %w", err)
	}
	return data, nil
}

// EncodeRenounceWithdrawAllowance returns the calldata for renounceWithdrawAllowance(spoke, reserveId, owner).
func EncodeRenounceWithdrawAllowance(spoke *types.Address, reserveID *big.Int, owner *types.Address) ([]byte, error) {
	data, err := renounceWithdrawAllowanceFn.EncodeCall(spoke, reserveID, owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceWithdrawAllowance: %w", err)
	}
	return data, nil
}

// EncodeRenounceBorrowAllowance returns the calldata for renounceBorrowAllowance(spoke, reserveId, owner).
func EncodeRenounceBorrowAllowance(spoke *types.Address, reserveID *big.Int, owner *types.Address) ([]byte, error) {
	data, err := renounceBorrowAllowanceFn.EncodeCall(spoke, reserveID, owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceBorrowAllowance: %w", err)
	}
	return data, nil
}

// EncodeWithdrawOnBehalfOf returns the calldata for withdrawOnBehalfOf(spoke, reserveId, amount, onBehalfOf).
func EncodeWithdrawOnBehalfOf(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := withdrawOnBehalfOfFn.EncodeCall(spoke, reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeWithdrawOnBehalfOf: %w", err)
	}
	return data, nil
}

// DecodeWithdrawOnBehalfOf decodes the shares and amount withdrawOnBehalfOf returns.
func DecodeWithdrawOnBehalfOf(data []byte) (*ActionResult, error) {
	vals, err := withdrawOnBehalfOfFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeWithdrawOnBehalfOf: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeWithdrawOnBehalfOf: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdrawOnBehalfOf: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeWithdrawOnBehalfOf: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// EncodeBorrowOnBehalfOf returns the calldata for borrowOnBehalfOf(spoke, reserveId, amount, onBehalfOf).
func EncodeBorrowOnBehalfOf(spoke *types.Address, reserveID, amount *big.Int, onBehalfOf *types.Address) ([]byte, error) {
	data, err := borrowOnBehalfOfFn.EncodeCall(spoke, reserveID, amount, onBehalfOf)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeBorrowOnBehalfOf: %w", err)
	}
	return data, nil
}

// DecodeBorrowOnBehalfOf decodes the shares and amount borrowOnBehalfOf returns.
func DecodeBorrowOnBehalfOf(data []byte) (*ActionResult, error) {
	vals, err := borrowOnBehalfOfFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeBorrowOnBehalfOf: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("aavev4: decodeBorrowOnBehalfOf: expected 2 return values, got %d", len(vals))
	}

	shares, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrowOnBehalfOf: unexpected decoded type for shares: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("aavev4: decodeBorrowOnBehalfOf: unexpected decoded type for amount: %T", vals[1])
	}

	return NewActionResult(shares, amount), nil
}

// Function signatures from ITakerPositionManager's EIP-712 surface.
var (
	approveWithdrawWithSigFn = abi.NewFunction("approveWithdrawWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	approveBorrowWithSigFn   = abi.NewFunction("approveBorrowWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Address, abi.Address, abi.Uint256, abi.Uint256, abi.Uint256), abi.Bytes), nil)
	withdrawPermitTypehashFn = abi.NewFunction("WITHDRAW_PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	borrowPermitTypehashFn   = abi.NewFunction("BORROW_PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
)

// EncodeApproveWithdrawWithSig returns the calldata for approveWithdrawWithSig(params, signature).
func EncodeApproveWithdrawWithSig(params *WithdrawPermit, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeApproveWithdrawWithSig: params are nil")
	}

	data, err := approveWithdrawWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.Owner, params.Spender, params.Amount, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeApproveWithdrawWithSig: %w", err)
	}
	return data, nil
}

// EncodeApproveBorrowWithSig returns the calldata for approveBorrowWithSig(params, signature).
func EncodeApproveBorrowWithSig(params *BorrowPermit, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeApproveBorrowWithSig: params are nil")
	}

	data, err := approveBorrowWithSigFn.EncodeCall([]any{params.Spoke, params.ReserveID, params.Owner, params.Spender, params.Amount, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeApproveBorrowWithSig: %w", err)
	}
	return data, nil
}

// EncodeWithdrawPermitTypehash returns the calldata for WITHDRAW_PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeWithdrawPermitTypehash() []byte {
	return withdrawPermitTypehashFn.SelectorBytes()
}

// EncodeBorrowPermitTypehash returns the calldata for BORROW_PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeBorrowPermitTypehash() []byte {
	return borrowPermitTypehashFn.SelectorBytes()
}
