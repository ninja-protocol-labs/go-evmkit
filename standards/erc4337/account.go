package erc4337

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
)

var (
	accountExecuteFn      = abi.NewFunction("execute", abi.NewTypes(abi.Address, abi.Uint256, abi.Bytes), nil)
	accountExecuteBatchFn = abi.NewFunction("executeBatch", abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Uint256, abi.Bytes))), nil)
	errExecuteError       = abi.NewError("ExecuteError", abi.NewTypes(abi.Uint256, abi.Bytes))
)

// EncodeAccountExecute returns BaseAccount execute(target, value, data) calldata, the UserOperation callData of Simple7702Account and SimpleAccount; a self-call passes the account address as target.
func EncodeAccountExecute(target *types.Address, value *big.Int, data []byte) ([]byte, error) {
	if target == nil {
		return nil, fmt.Errorf("erc4337: encodeAccountExecute: %w: target is nil", bind.ErrInvalidRequest)
	}
	if value != nil && (value.Sign() < 0 || value.BitLen() > 256) {
		return nil, fmt.Errorf("erc4337: encodeAccountExecute: %w: value is out of uint256 range", bind.ErrInvalidRequest)
	}
	if value == nil {
		value = new(big.Int)
	}
	if data == nil {
		data = []byte{}
	}
	calldata, err := accountExecuteFn.EncodeCall(target, value, data)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeAccountExecute: %w", err)
	}
	return calldata, nil
}

// EncodeAccountExecuteBatch returns BaseAccount executeBatch(calls) calldata; the batch stops at the first failing call, and unlike ERC-7821 a nil To is rejected rather than read as the account.
func EncodeAccountExecuteBatch(calls []erc7821.Call) ([]byte, error) {
	tuples := make([][]any, len(calls))
	for i := range calls {
		to, value, data := (&calls[i]).To, (&calls[i]).Value, (&calls[i]).Data
		if to == nil {
			return nil, fmt.Errorf("erc4337: encodeAccountExecuteBatch: calls[%d]: %w: to is nil", i, bind.ErrInvalidRequest)
		}
		if value != nil && (value.Sign() < 0 || value.BitLen() > 256) {
			return nil, fmt.Errorf("erc4337: encodeAccountExecuteBatch: calls[%d]: %w: value is out of uint256 range", i, bind.ErrInvalidRequest)
		}
		if value == nil {
			value = new(big.Int)
		}
		if data == nil {
			data = []byte{}
		}
		tuples[i] = []any{to, value, data}
	}
	calldata, err := accountExecuteBatchFn.EncodeCall(tuples)
	if err != nil {
		return nil, fmt.Errorf("erc4337: encodeAccountExecuteBatch: %w", err)
	}
	return calldata, nil
}

// DecodeExecuteError returns the failing call index and its revert data from BaseAccount's ExecuteError(index, error), raised by a batch of two or more calls.
func DecodeExecuteError(data []byte) (*big.Int, []byte, bool) {
	vals, err := errExecuteError.Decode(data)
	if err != nil {
		return nil, nil, false
	}
	index, ok := vals[0].(*big.Int)
	if !ok {
		return nil, nil, false
	}
	reason, ok := vals[1].([]byte)
	if !ok {
		return nil, nil, false
	}
	return index, reason, true
}
