package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function and event signatures from the OffRamp 2.0.0 views and manual execution.
var (
	getExecutionStateFn       = abi.NewFunction("getExecutionState", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint8))
	executeFn                 = abi.NewFunction("execute", abi.NewTypes(abi.Bytes, abi.Slice(abi.Address), abi.Slice(abi.Bytes), abi.Uint32), nil)
	getCCVsForMessageFn       = abi.NewFunction("getCCVsForMessage", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Uint8))
	offRampGetStaticConfigFn  = abi.NewFunction("getStaticConfig", nil, abi.NewTypes(abi.Tuple(abi.Uint64, abi.Uint16, abi.Address, abi.Address, abi.Uint32)))
	getSourceChainConfigFn    = abi.NewFunction("getSourceChainConfig", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Tuple(abi.Address, abi.Bool, abi.Slice(abi.Bytes), abi.Slice(abi.Address), abi.Slice(abi.Address))))
	executionStateChangedEvnt = abi.NewEvent("ExecutionStateChanged", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint8},
		{Type: abi.Bytes},
	}, false)
)

// EncodeGetExecutionState returns the calldata for getExecutionState(messageId).
func EncodeGetExecutionState(messageID *types.Hash) ([]byte, error) {
	if messageID == nil {
		return nil, fmt.Errorf("ccip: encodeGetExecutionState: message id is nil")
	}
	data, err := getExecutionStateFn.EncodeCall(messageID.Bytes())
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetExecutionState: %w", err)
	}
	return data, nil
}

// DecodeGetExecutionState decodes Internal.MessageExecutionState, rejecting values past FAILURE.
func DecodeGetExecutionState(data []byte) (MessageExecutionState, error) {
	out, err := getExecutionStateFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("ccip: decodeGetExecutionState: %w", err)
	}
	if out > uint8(ExecutionStateFailure) {
		return 0, fmt.Errorf("ccip: decodeGetExecutionState: state %d, not at most %d", out, ExecutionStateFailure)
	}
	return MessageExecutionState(out), nil
}

// EncodeExecute returns the calldata for execute(encodedMessage, ccvs, verifierResults, gasLimitOverride).
func EncodeExecute(encodedMessage []byte, ccvs []types.Address, verifierResults [][]byte, gasLimitOverride uint32) ([]byte, error) {
	if encodedMessage == nil {
		encodedMessage = []byte{}
	}
	if ccvs == nil {
		ccvs = []types.Address{}
	}
	if verifierResults == nil {
		verifierResults = [][]byte{}
	}
	data, err := executeFn.EncodeCall(encodedMessage, ccvs, verifierResults, gasLimitOverride)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeExecute: %w", err)
	}
	return data, nil
}

// EncodeGetCCVsForMessage returns the calldata for getCCVsForMessage(encodedMessage).
func EncodeGetCCVsForMessage(encodedMessage []byte) ([]byte, error) {
	if encodedMessage == nil {
		encodedMessage = []byte{}
	}
	data, err := getCCVsForMessageFn.EncodeCall(encodedMessage)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetCCVsForMessage: %w", err)
	}
	return data, nil
}

// DecodeGetCCVsForMessage decodes the required and optional verifiers and the optional threshold.
func DecodeGetCCVsForMessage(data []byte) (*MessageCCVs, error) {
	vals, err := getCCVsForMessageFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: %d results, not 3", len(vals))
	}
	requiredRaw, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: unexpected decoded type for requiredCCVs: %T", vals[0])
	}
	required := make([]types.Address, len(requiredRaw))
	for i, raw := range requiredRaw {
		ccv, ok := raw.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: requiredCCVs[%d]: unexpected decoded type: %T", i, raw)
		}
		required[i] = *ccv
	}
	optionalRaw, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: unexpected decoded type for optionalCCVs: %T", vals[1])
	}
	optional := make([]types.Address, len(optionalRaw))
	for i, raw := range optionalRaw {
		ccv, ok := raw.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: optionalCCVs[%d]: unexpected decoded type: %T", i, raw)
		}
		optional[i] = *ccv
	}
	threshold, ok := vals[2].(uint8)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCCVsForMessage: unexpected decoded type for threshold: %T", vals[2])
	}
	return &MessageCCVs{RequiredCCVs: required, OptionalCCVs: optional, Threshold: threshold}, nil
}

// EncodeOffRampGetStaticConfig returns the calldata for getStaticConfig().
func EncodeOffRampGetStaticConfig() []byte {
	return offRampGetStaticConfigFn.SelectorBytes()
}

// DecodeOffRampGetStaticConfig decodes the OffRamp's StaticConfig.
func DecodeOffRampGetStaticConfig(data []byte) (*OffRampStaticConfig, error) {
	fields, err := offRampGetStaticConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: %d fields, not 5", len(fields))
	}
	localChainSelector, ok := fields[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: unexpected decoded type for localChainSelector: %T", fields[0])
	}
	gasForCallExactCheck, ok := fields[1].(uint16)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: unexpected decoded type for gasForCallExactCheck: %T", fields[1])
	}
	rmnRemote, ok := fields[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: unexpected decoded type for rmnRemote: %T", fields[2])
	}
	tokenAdminRegistry, ok := fields[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: unexpected decoded type for tokenAdminRegistry: %T", fields[3])
	}
	maxGasBufferToUpdateState, ok := fields[4].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOffRampGetStaticConfig: unexpected decoded type for maxGasBufferToUpdateState: %T", fields[4])
	}
	return &OffRampStaticConfig{
		LocalChainSelector:        localChainSelector,
		GasForCallExactCheck:      gasForCallExactCheck,
		RMNRemote:                 *rmnRemote,
		TokenAdminRegistry:        *tokenAdminRegistry,
		MaxGasBufferToUpdateState: maxGasBufferToUpdateState,
	}, nil
}

// EncodeGetSourceChainConfig returns the calldata for getSourceChainConfig(sourceChainSelector).
func EncodeGetSourceChainConfig(sourceChainSelector uint64) ([]byte, error) {
	data, err := getSourceChainConfigFn.EncodeCall(sourceChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetSourceChainConfig: %w", err)
	}
	return data, nil
}

// DecodeGetSourceChainConfig decodes one SourceChainConfig, all zero for an unknown source.
func DecodeGetSourceChainConfig(data []byte) (*SourceChainConfig, error) {
	fields, err := getSourceChainConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: %d fields, not 5", len(fields))
	}
	router, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: unexpected decoded type for router: %T", fields[0])
	}
	isEnabled, ok := fields[1].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: unexpected decoded type for isEnabled: %T", fields[1])
	}
	onRampsRaw, ok := fields[2].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: unexpected decoded type for onRamps: %T", fields[2])
	}
	onRamps := make([][]byte, len(onRampsRaw))
	for i, raw := range onRampsRaw {
		onRamp, ok := raw.([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: onRamps[%d]: unexpected decoded type: %T", i, raw)
		}
		onRamps[i] = onRamp
	}
	defaultRaw, ok := fields[3].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: unexpected decoded type for defaultCCVs: %T", fields[3])
	}
	defaultCCVs := make([]types.Address, len(defaultRaw))
	for i, raw := range defaultRaw {
		ccv, ok := raw.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: defaultCCVs[%d]: unexpected decoded type: %T", i, raw)
		}
		defaultCCVs[i] = *ccv
	}
	mandatedRaw, ok := fields[4].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: unexpected decoded type for laneMandatedCCVs: %T", fields[4])
	}
	mandated := make([]types.Address, len(mandatedRaw))
	for i, raw := range mandatedRaw {
		ccv, ok := raw.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetSourceChainConfig: laneMandatedCCVs[%d]: unexpected decoded type: %T", i, raw)
		}
		mandated[i] = *ccv
	}
	return &SourceChainConfig{
		Router:           *router,
		IsEnabled:        isEnabled,
		OnRamps:          onRamps,
		DefaultCCVs:      defaultCCVs,
		LaneMandatedCCVs: mandated,
	}, nil
}
