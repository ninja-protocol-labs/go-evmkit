package erc7821

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	callT = abi.Tuple(abi.Address, abi.Uint256, abi.Bytes)

	executeFn               = abi.NewFunction("execute", abi.NewTypes(abi.Bytes32, abi.Bytes), nil)
	supportsExecutionModeFn = abi.NewFunction("supportsExecutionMode", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Bool))

	batchTypes           = abi.NewTypes(abi.Slice(callT))
	batchWithOpDataTypes = abi.NewTypes(abi.Slice(callT), abi.Bytes)
	batchOfBatchesTypes  = abi.NewTypes(abi.Slice(abi.Bytes))

	errUnsupportedExecutionMode    = abi.NewError("UnsupportedExecutionMode", nil)
	errBatchOfBatchesDecodingError = abi.NewError("BatchOfBatchesDecodingError", nil)
	errFnSelectorNotRecognized     = abi.NewError("FnSelectorNotRecognized", nil)
)

// ErrUnsupportedExecutionMode, ErrBatchOfBatchesDecoding and ErrFnSelectorNotRecognized mirror the executor's own custom errors.
var (
	ErrUnsupportedExecutionMode = errors.New("unsupported execution mode")
	ErrBatchOfBatchesDecoding   = errors.New("batch of batches decoding error")
	ErrFnSelectorNotRecognized  = errors.New("function selector not recognized")
)

// EncodeExecutionData returns abi.encode(calls), the executionData of a batch without opData.
func EncodeExecutionData(calls []Call) ([]byte, error) {
	tuples := make([][]any, len(calls))
	for i := range calls {
		if err := calls[i].Validate(); err != nil {
			return nil, fmt.Errorf("erc7821: encodeExecutionData: calls[%d]: %w", i, err)
		}
		tuples[i] = calls[i].tuple()
	}

	data, err := abi.Pack(batchTypes, tuples)
	if err != nil {
		return nil, fmt.Errorf("erc7821: encodeExecutionData: %w", err)
	}
	return data, nil
}

// EncodeExecutionDataWithOpData returns abi.encode(calls, opData) for ModeBatchWithOpData, where opData's meaning is the executor's.
func EncodeExecutionDataWithOpData(calls []Call, opData []byte) ([]byte, error) {
	tuples := make([][]any, len(calls))
	for i := range calls {
		if err := calls[i].Validate(); err != nil {
			return nil, fmt.Errorf("erc7821: encodeExecutionDataWithOpData: calls[%d]: %w", i, err)
		}
		tuples[i] = calls[i].tuple()
	}
	if opData == nil {
		opData = []byte{}
	}

	data, err := abi.Pack(batchWithOpDataTypes, tuples, opData)
	if err != nil {
		return nil, fmt.Errorf("erc7821: encodeExecutionDataWithOpData: %w", err)
	}
	return data, nil
}

// EncodeBatchOfBatches returns abi.encode(batches) for ModeBatchOfBatches, where each batch is one executionData.
func EncodeBatchOfBatches(batches [][]byte) ([]byte, error) {
	if len(batches) == 0 {
		return nil, fmt.Errorf("erc7821: encodeBatchOfBatches: batches is empty")
	}
	for i, b := range batches {
		if len(b) == 0 {
			return nil, fmt.Errorf("erc7821: encodeBatchOfBatches: batch %d is empty", i)
		}
	}

	data, err := abi.Pack(batchOfBatchesTypes, batches)
	if err != nil {
		return nil, fmt.Errorf("erc7821: encodeBatchOfBatches: %w", err)
	}
	return data, nil
}

// DecodeExecutionData decodes abi.encode(calls), returning a self call with To set to the zero address.
func DecodeExecutionData(data []byte) ([]Call, error) {
	out, err := abi.Unpack(batchTypes, data)
	if err != nil {
		return nil, fmt.Errorf("erc7821: decodeExecutionData: %w", err)
	}

	elems, ok := out[0].([]any)
	if !ok {
		return nil, fmt.Errorf("erc7821: decodeExecutionData: unexpected calls type %T", out[0])
	}
	calls := make([]Call, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 3 {
			return nil, fmt.Errorf("erc7821: decodeExecutionData: calls[%d]: unexpected type %T", i, e)
		}
		to, ok := fields[0].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("erc7821: decodeExecutionData: calls[%d]: unexpected to type %T", i, fields[0])
		}
		value, ok := fields[1].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("erc7821: decodeExecutionData: calls[%d]: unexpected value type %T", i, fields[1])
		}
		data, ok := fields[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("erc7821: decodeExecutionData: calls[%d]: unexpected data type %T", i, fields[2])
		}
		calls[i] = Call{To: to, Value: value, Data: data}
	}
	return calls, nil
}

// DecodeExecutionDataWithOpData decodes abi.encode(calls, opData).
func DecodeExecutionDataWithOpData(data []byte) ([]Call, []byte, error) {
	out, err := abi.Unpack(batchWithOpDataTypes, data)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: %w", err)
	}

	elems, ok := out[0].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: unexpected calls type %T", out[0])
	}
	calls := make([]Call, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 3 {
			return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: calls[%d]: unexpected type %T", i, e)
		}
		to, ok := fields[0].(*types.Address)
		if !ok {
			return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: calls[%d]: unexpected to type %T", i, fields[0])
		}
		value, ok := fields[1].(*big.Int)
		if !ok {
			return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: calls[%d]: unexpected value type %T", i, fields[1])
		}
		data, ok := fields[2].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: calls[%d]: unexpected data type %T", i, fields[2])
		}
		calls[i] = Call{To: to, Value: value, Data: data}
	}
	opData, ok := out[1].([]byte)
	if !ok {
		return nil, nil, fmt.Errorf("erc7821: decodeExecutionDataWithOpData: unexpected opData type %T", out[1])
	}
	return calls, opData, nil
}

// DecodeBatchOfBatches decodes abi.encode(batches).
func DecodeBatchOfBatches(data []byte) ([][]byte, error) {
	out, err := abi.Unpack(batchOfBatchesTypes, data)
	if err != nil {
		return nil, fmt.Errorf("erc7821: decodeBatchOfBatches: %w", err)
	}

	elems, ok := out[0].([]any)
	if !ok {
		return nil, fmt.Errorf("erc7821: decodeBatchOfBatches: unexpected type %T", out[0])
	}
	batches := make([][]byte, len(elems))
	for i, e := range elems {
		b, ok := e.([]byte)
		if !ok {
			return nil, fmt.Errorf("erc7821: decodeBatchOfBatches: batch %d: unexpected type %T", i, e)
		}
		batches[i] = b
	}
	return batches, nil
}

// EncodeExecute returns the calldata for execute(mode, executionData).
func EncodeExecute(mode Mode, executionData []byte) ([]byte, error) {
	data, err := executeFn.EncodeCall(mode[:], executionData)
	if err != nil {
		return nil, fmt.Errorf("erc7821: encodeExecute: %w", err)
	}
	return data, nil
}

// DecodeExecute decodes execute(mode, executionData) calldata.
func DecodeExecute(calldata []byte) (Mode, []byte, error) {
	out, err := executeFn.DecodeCall(calldata)
	if err != nil {
		return Mode{}, nil, fmt.Errorf("erc7821: decodeExecute: %w", err)
	}

	modeBytes, ok := out[0].([]byte)
	if !ok || len(modeBytes) != len(Mode{}) {
		return Mode{}, nil, fmt.Errorf("erc7821: decodeExecute: unexpected mode type %T", out[0])
	}
	executionData, ok := out[1].([]byte)
	if !ok {
		return Mode{}, nil, fmt.Errorf("erc7821: decodeExecute: unexpected executionData type %T", out[1])
	}

	var mode Mode
	copy(mode[:], modeBytes)
	return mode, executionData, nil
}

// EncodeSupportsExecutionMode returns the calldata for supportsExecutionMode(mode).
func EncodeSupportsExecutionMode(mode Mode) ([]byte, error) {
	data, err := supportsExecutionModeFn.EncodeCall(mode[:])
	if err != nil {
		return nil, fmt.Errorf("erc7821: encodeSupportsExecutionMode: %w", err)
	}
	return data, nil
}

// DecodeSupportsExecutionMode decodes the return data of supportsExecutionMode.
func DecodeSupportsExecutionMode(data []byte) (bool, error) {
	out, err := supportsExecutionModeFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("erc7821: decodeSupportsExecutionMode: %w", err)
	}
	return out, nil
}

// MapRevertError maps the executor's own custom errors to sentinels and returns any other revert, an inner call's, unchanged for that contract's mapper.
func MapRevertError(err error) error {
	if rpcErr, ok := errors.AsType[*rpc.ResponseError](err); ok && rpcErr == nil {
		return nil
	}

	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) != 4 {
		return err
	}

	var sel abi.Selector
	copy(sel[:], data)

	switch sel {
	case errUnsupportedExecutionMode.Selector():
		return fmt.Errorf("%w: %w", ErrUnsupportedExecutionMode, err)
	case errBatchOfBatchesDecodingError.Selector():
		return fmt.Errorf("%w: %w", ErrBatchOfBatchesDecoding, err)
	case errFnSelectorNotRecognized.Selector():
		return fmt.Errorf("%w: %w", ErrFnSelectorNotRecognized, err)
	default:
		return err
	}
}
