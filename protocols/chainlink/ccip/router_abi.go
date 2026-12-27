package ccip

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// evm2AnyMessageTuple is Client.EVM2AnyMessage as an ABI tuple.
var evm2AnyMessageTuple = abi.Tuple(abi.Bytes, abi.Bytes, abi.Slice(abi.Tuple(abi.Address, abi.Uint256)), abi.Address, abi.Bytes)

// Function signatures from IRouterClient, IRouter and the Router 1.2.0 views.
var (
	routerGetFeeFn           = abi.NewFunction("getFee", abi.NewTypes(abi.Uint64, evm2AnyMessageTuple), abi.NewTypes(abi.Uint256))
	ccipSendFn               = abi.NewFunction("ccipSend", abi.NewTypes(abi.Uint64, evm2AnyMessageTuple), abi.NewTypes(abi.Bytes32))
	isChainSupportedFn       = abi.NewFunction("isChainSupported", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Bool))
	getOnRampFn              = abi.NewFunction("getOnRamp", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Address))
	getWrappedNativeFn       = abi.NewFunction("getWrappedNative", nil, abi.NewTypes(abi.Address))
	getArmProxyFn            = abi.NewFunction("getArmProxy", nil, abi.NewTypes(abi.Address))
	getOffRampsFn            = abi.NewFunction("getOffRamps", nil, abi.NewTypes(abi.Slice(abi.Tuple(abi.Uint64, abi.Address))))
	isOffRampFn              = abi.NewFunction("isOffRamp", abi.NewTypes(abi.Uint64, abi.Address), abi.NewTypes(abi.Bool))
	typeAndVersionFn         = abi.NewFunction("typeAndVersion", nil, abi.NewTypes(abi.String))
	routerMessageExecutedEvt = abi.NewEvent("MessageExecuted", []abi.EventParam{
		{Type: abi.Bytes32},
		{Type: abi.Uint64},
		{Type: abi.Address},
		{Type: abi.Bytes32},
	}, false)
)

// encodeEVM2AnyMessage returns m as the []any tuple value evm2AnyMessageTuple encodes.
func encodeEVM2AnyMessage(m *EVM2AnyMessage) []any {
	tokens := make([]any, len(m.TokenAmounts))
	for i := range m.TokenAmounts {
		tokens[i] = []any{(&m.TokenAmounts[i]).Token, (&m.TokenAmounts[i]).Amount}
	}
	feeToken := m.FeeToken
	if feeToken == nil {
		feeToken = new(types.Address)
	}
	receiver, data, extraArgs := m.Receiver, m.Data, m.ExtraArgs
	if receiver == nil {
		receiver = []byte{}
	}
	if data == nil {
		data = []byte{}
	}
	if extraArgs == nil {
		extraArgs = []byte{}
	}
	return []any{receiver, data, tokens, feeToken, extraArgs}
}

// EncodeRouterGetFee returns the calldata for getFee(destChainSelector, message).
func EncodeRouterGetFee(destChainSelector uint64, m *EVM2AnyMessage) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: encodeRouterGetFee: %w", err)
	}
	data, err := routerGetFeeFn.EncodeCall(destChainSelector, encodeEVM2AnyMessage(m))
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeRouterGetFee: %w", err)
	}
	return data, nil
}

// EncodeCCIPSend returns the calldata for ccipSend(destChainSelector, message).
func EncodeCCIPSend(destChainSelector uint64, m *EVM2AnyMessage) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: encodeCCIPSend: %w", err)
	}
	data, err := ccipSendFn.EncodeCall(destChainSelector, encodeEVM2AnyMessage(m))
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeCCIPSend: %w", err)
	}
	return data, nil
}

// EncodeIsChainSupported returns the calldata for isChainSupported(destChainSelector).
func EncodeIsChainSupported(destChainSelector uint64) ([]byte, error) {
	data, err := isChainSupportedFn.EncodeCall(destChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeIsChainSupported: %w", err)
	}
	return data, nil
}

// EncodeGetOnRamp returns the calldata for getOnRamp(destChainSelector).
func EncodeGetOnRamp(destChainSelector uint64) ([]byte, error) {
	data, err := getOnRampFn.EncodeCall(destChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetOnRamp: %w", err)
	}
	return data, nil
}

// EncodeGetWrappedNative returns the calldata for getWrappedNative().
func EncodeGetWrappedNative() []byte {
	return getWrappedNativeFn.SelectorBytes()
}

// EncodeGetArmProxy returns the calldata for getArmProxy().
func EncodeGetArmProxy() []byte {
	return getArmProxyFn.SelectorBytes()
}

// EncodeGetOffRamps returns the calldata for getOffRamps().
func EncodeGetOffRamps() []byte {
	return getOffRampsFn.SelectorBytes()
}

// EncodeIsOffRamp returns the calldata for isOffRamp(sourceChainSelector, offRamp).
func EncodeIsOffRamp(sourceChainSelector uint64, offRamp *types.Address) ([]byte, error) {
	data, err := isOffRampFn.EncodeCall(sourceChainSelector, offRamp)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeIsOffRamp: %w", err)
	}
	return data, nil
}

// EncodeTypeAndVersion returns the calldata for typeAndVersion(), which every CCIP contract has.
func EncodeTypeAndVersion() []byte {
	return typeAndVersionFn.SelectorBytes()
}

// DecodeUint256 decodes a single uint256 return such as getFee.
func DecodeUint256(data []byte) (*big.Int, error) {
	out, err := routerGetFeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeUint256: %w", err)
	}
	return out, nil
}

// DecodeBytes32 decodes a single bytes32 return such as ccipSend's message id.
func DecodeBytes32(data []byte) (*types.Hash, error) {
	out, err := ccipSendFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeBytes32: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// DecodeBool decodes a single bool return.
func DecodeBool(data []byte) (bool, error) {
	out, err := isChainSupportedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("ccip: decodeBool: %w", err)
	}
	return out, nil
}

// DecodeAddress decodes a single address return.
func DecodeAddress(data []byte) (*types.Address, error) {
	out, err := getOnRampFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeAddress: %w", err)
	}
	return out, nil
}

// DecodeString decodes a single string return such as typeAndVersion.
func DecodeString(data []byte) (string, error) {
	out, err := typeAndVersionFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("ccip: decodeString: %w", err)
	}
	return out, nil
}

// DecodeGetOffRamps decodes getOffRamps' (sourceChainSelector, offRamp) list.
func DecodeGetOffRamps(data []byte) ([]OffRampEntry, error) {
	elems, err := getOffRampsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetOffRamps: %w", err)
	}
	out := make([]OffRampEntry, len(elems))
	for i, e := range elems {
		fields, ok := e.([]any)
		if !ok || len(fields) != 2 {
			return nil, fmt.Errorf("ccip: decodeGetOffRamps: offRamps[%d]: unexpected decoded type: %T", i, e)
		}
		selector, ok := fields[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetOffRamps: offRamps[%d]: unexpected decoded type for sourceChainSelector: %T", i, fields[0])
		}
		offRamp, ok := fields[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetOffRamps: offRamps[%d]: unexpected decoded type for offRamp: %T", i, fields[1])
		}
		out[i] = OffRampEntry{SourceChainSelector: selector, OffRamp: *offRamp}
	}
	return out, nil
}
