package ccip

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// destChainConfigTuple is OnRamp.DestChainConfig as an ABI tuple.
var destChainConfigTuple = abi.Tuple(abi.Address, abi.Uint64, abi.Uint8, abi.Bool, abi.Uint16, abi.Uint16, abi.Uint32, abi.Address, abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Bytes)

// receiptTuple is OnRamp.Receipt as an ABI tuple.
var receiptTuple = abi.Tuple(abi.Address, abi.Uint32, abi.Uint32, abi.Uint256, abi.Bytes)

// Function and event signatures from the OnRamp 2.0.0 views.
var (
	onRampGetStaticConfigFn        = abi.NewFunction("getStaticConfig", nil, abi.NewTypes(abi.Tuple(abi.Uint64, abi.Address, abi.Uint32, abi.Address)))
	onRampGetDynamicConfigFn       = abi.NewFunction("getDynamicConfig", nil, abi.NewTypes(abi.Tuple(abi.Address, abi.Bool, abi.Address)))
	getDestChainConfigFn           = abi.NewFunction("getDestChainConfig", abi.NewTypes(abi.Uint64), abi.NewTypes(destChainConfigTuple))
	getAllDestChainConfigsFn       = abi.NewFunction("getAllDestChainConfigs", nil, abi.NewTypes(abi.Slice(abi.Uint64), abi.Slice(destChainConfigTuple)))
	getExpectedNextMessageNumberFn = abi.NewFunction("getExpectedNextMessageNumber", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Uint64))
	getPoolBySourceTokenFn         = abi.NewFunction("getPoolBySourceToken", abi.NewTypes(abi.Uint64, abi.Address), abi.NewTypes(abi.Address))
	ccipMessageSentEvent           = abi.NewEvent("CCIPMessageSent", []abi.EventParam{
		{Type: abi.Uint64, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Uint256},
		{Type: abi.Bytes},
		{Type: abi.Slice(receiptTuple)},
		{Type: abi.Slice(abi.Bytes)},
	}, false)
)

// EncodeOnRampGetStaticConfig returns the calldata for getStaticConfig().
func EncodeOnRampGetStaticConfig() []byte {
	return onRampGetStaticConfigFn.SelectorBytes()
}

// DecodeOnRampGetStaticConfig decodes the OnRamp's StaticConfig.
func DecodeOnRampGetStaticConfig(data []byte) (*OnRampStaticConfig, error) {
	fields, err := onRampGetStaticConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeOnRampGetStaticConfig: %w", err)
	}
	if len(fields) != 4 {
		return nil, fmt.Errorf("ccip: decodeOnRampGetStaticConfig: %d fields, not 4", len(fields))
	}
	chainSelector, ok := fields[0].(uint64)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetStaticConfig: unexpected decoded type for chainSelector: %T", fields[0])
	}
	rmnRemote, ok := fields[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetStaticConfig: unexpected decoded type for rmnRemote: %T", fields[1])
	}
	maxUSDCentsPerMessage, ok := fields[2].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetStaticConfig: unexpected decoded type for maxUSDCentsPerMessage: %T", fields[2])
	}
	tokenAdminRegistry, ok := fields[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetStaticConfig: unexpected decoded type for tokenAdminRegistry: %T", fields[3])
	}
	return &OnRampStaticConfig{
		ChainSelector:         chainSelector,
		RMNRemote:             *rmnRemote,
		MaxUSDCentsPerMessage: maxUSDCentsPerMessage,
		TokenAdminRegistry:    *tokenAdminRegistry,
	}, nil
}

// EncodeOnRampGetDynamicConfig returns the calldata for getDynamicConfig().
func EncodeOnRampGetDynamicConfig() []byte {
	return onRampGetDynamicConfigFn.SelectorBytes()
}

// DecodeOnRampGetDynamicConfig decodes the OnRamp's DynamicConfig.
func DecodeOnRampGetDynamicConfig(data []byte) (*OnRampDynamicConfig, error) {
	fields, err := onRampGetDynamicConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeOnRampGetDynamicConfig: %w", err)
	}
	if len(fields) != 3 {
		return nil, fmt.Errorf("ccip: decodeOnRampGetDynamicConfig: %d fields, not 3", len(fields))
	}
	feeQuoter, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetDynamicConfig: unexpected decoded type for feeQuoter: %T", fields[0])
	}
	reentrancyGuardEntered, ok := fields[1].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetDynamicConfig: unexpected decoded type for reentrancyGuardEntered: %T", fields[1])
	}
	feeAggregator, ok := fields[2].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeOnRampGetDynamicConfig: unexpected decoded type for feeAggregator: %T", fields[2])
	}
	return &OnRampDynamicConfig{
		FeeQuoter:              *feeQuoter,
		ReentrancyGuardEntered: reentrancyGuardEntered,
		FeeAggregator:          *feeAggregator,
	}, nil
}

// EncodeGetDestChainConfig returns the calldata for getDestChainConfig(destChainSelector).
func EncodeGetDestChainConfig(destChainSelector uint64) ([]byte, error) {
	data, err := getDestChainConfigFn.EncodeCall(destChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetDestChainConfig: %w", err)
	}
	return data, nil
}

// DecodeGetDestChainConfig decodes one DestChainConfig, all zero for an unknown lane.
func DecodeGetDestChainConfig(data []byte) (*DestChainConfig, error) {
	fields, err := getDestChainConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: %w", err)
	}
	if len(fields) != 11 {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: %d fields, not 11", len(fields))
	}
	router, ok := fields[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for router: %T", fields[0])
	}
	messageNumber, ok := fields[1].(uint64)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for messageNumber: %T", fields[1])
	}
	addressBytesLength, ok := fields[2].(uint8)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for addressBytesLength: %T", fields[2])
	}
	tokenReceiverAllowed, ok := fields[3].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for tokenReceiverAllowed: %T", fields[3])
	}
	messageNetworkFeeUSDCents, ok := fields[4].(uint16)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for messageNetworkFeeUSDCents: %T", fields[4])
	}
	tokenNetworkFeeUSDCents, ok := fields[5].(uint16)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for tokenNetworkFeeUSDCents: %T", fields[5])
	}
	baseExecutionGasCost, ok := fields[6].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for baseExecutionGasCost: %T", fields[6])
	}
	defaultExecutor, ok := fields[7].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for defaultExecutor: %T", fields[7])
	}
	laneMandatedCCVsRaw, ok := fields[8].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for laneMandatedCCVs: %T", fields[8])
	}
	laneMandatedCCVs := make([]types.Address, len(laneMandatedCCVsRaw))
	for j, raw := range laneMandatedCCVsRaw {
		ccv, ok := raw.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: laneMandatedCCVs[%d]: unexpected decoded type: %T", j, raw)
		}
		laneMandatedCCVs[j] = *ccv
	}
	defaultCCVsRaw, ok := fields[9].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for defaultCCVs: %T", fields[9])
	}
	defaultCCVs := make([]types.Address, len(defaultCCVsRaw))
	for j, raw := range defaultCCVsRaw {
		ccv, ok := raw.(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: defaultCCVs[%d]: unexpected decoded type: %T", j, raw)
		}
		defaultCCVs[j] = *ccv
	}
	offRamp, ok := fields[10].([]byte)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetDestChainConfig: unexpected decoded type for offRamp: %T", fields[10])
	}
	out := &DestChainConfig{
		Router:                    *router,
		MessageNumber:             messageNumber,
		AddressBytesLength:        addressBytesLength,
		TokenReceiverAllowed:      tokenReceiverAllowed,
		MessageNetworkFeeUSDCents: messageNetworkFeeUSDCents,
		TokenNetworkFeeUSDCents:   tokenNetworkFeeUSDCents,
		BaseExecutionGasCost:      baseExecutionGasCost,
		DefaultExecutor:           *defaultExecutor,
		LaneMandatedCCVs:          laneMandatedCCVs,
		DefaultCCVs:               defaultCCVs,
		OffRamp:                   offRamp,
	}
	return out, nil
}

// EncodeGetAllDestChainConfigs returns the calldata for getAllDestChainConfigs().
func EncodeGetAllDestChainConfigs() []byte {
	return getAllDestChainConfigsFn.SelectorBytes()
}

// DecodeGetAllDestChainConfigs decodes the configured destination selectors and their configs, index for index.
func DecodeGetAllDestChainConfigs(data []byte) ([]uint64, []DestChainConfig, error) {
	vals, err := getAllDestChainConfigsFn.DecodeReturn(data)
	if err != nil {
		return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: %w", err)
	}
	if len(vals) != 2 {
		return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: %d results, not 2", len(vals))
	}
	selectorsRaw, ok := vals[0].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: unexpected decoded type for destChainSelectors: %T", vals[0])
	}
	configsRaw, ok := vals[1].([]any)
	if !ok {
		return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: unexpected decoded type for destChainConfigs: %T", vals[1])
	}
	if len(selectorsRaw) != len(configsRaw) {
		return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: %d selectors, not %d like the configs", len(selectorsRaw), len(configsRaw))
	}
	selectors := make([]uint64, len(selectorsRaw))
	for i, raw := range selectorsRaw {
		selector, ok := raw.(uint64)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: destChainSelectors[%d]: unexpected decoded type: %T", i, raw)
		}
		selectors[i] = selector
	}
	configs := make([]DestChainConfig, len(configsRaw))
	for i, raw := range configsRaw {
		fields, ok := raw.([]any)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type: %T", i, raw)
		}
		if len(fields) != 11 {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: %d fields, not 11", i, len(fields))
		}
		router, ok := fields[0].(*types.Address)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for router: %T", i, fields[0])
		}
		messageNumber, ok := fields[1].(uint64)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for messageNumber: %T", i, fields[1])
		}
		addressBytesLength, ok := fields[2].(uint8)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for addressBytesLength: %T", i, fields[2])
		}
		tokenReceiverAllowed, ok := fields[3].(bool)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for tokenReceiverAllowed: %T", i, fields[3])
		}
		messageNetworkFeeUSDCents, ok := fields[4].(uint16)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for messageNetworkFeeUSDCents: %T", i, fields[4])
		}
		tokenNetworkFeeUSDCents, ok := fields[5].(uint16)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for tokenNetworkFeeUSDCents: %T", i, fields[5])
		}
		baseExecutionGasCost, ok := fields[6].(uint32)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for baseExecutionGasCost: %T", i, fields[6])
		}
		defaultExecutor, ok := fields[7].(*types.Address)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for defaultExecutor: %T", i, fields[7])
		}
		laneMandatedCCVsRaw, ok := fields[8].([]any)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for laneMandatedCCVs: %T", i, fields[8])
		}
		laneMandatedCCVs := make([]types.Address, len(laneMandatedCCVsRaw))
		for j, raw := range laneMandatedCCVsRaw {
			ccv, ok := raw.(*types.Address)
			if !ok {
				return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: laneMandatedCCVs[%d]: unexpected decoded type: %T", i, j, raw)
			}
			laneMandatedCCVs[j] = *ccv
		}
		defaultCCVsRaw, ok := fields[9].([]any)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for defaultCCVs: %T", i, fields[9])
		}
		defaultCCVs := make([]types.Address, len(defaultCCVsRaw))
		for j, raw := range defaultCCVsRaw {
			ccv, ok := raw.(*types.Address)
			if !ok {
				return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: defaultCCVs[%d]: unexpected decoded type: %T", i, j, raw)
			}
			defaultCCVs[j] = *ccv
		}
		offRamp, ok := fields[10].([]byte)
		if !ok {
			return nil, nil, fmt.Errorf("ccip: decodeGetAllDestChainConfigs: configs[%d]: unexpected decoded type for offRamp: %T", i, fields[10])
		}
		configs[i] = DestChainConfig{
			Router:                    *router,
			MessageNumber:             messageNumber,
			AddressBytesLength:        addressBytesLength,
			TokenReceiverAllowed:      tokenReceiverAllowed,
			MessageNetworkFeeUSDCents: messageNetworkFeeUSDCents,
			TokenNetworkFeeUSDCents:   tokenNetworkFeeUSDCents,
			BaseExecutionGasCost:      baseExecutionGasCost,
			DefaultExecutor:           *defaultExecutor,
			LaneMandatedCCVs:          laneMandatedCCVs,
			DefaultCCVs:               defaultCCVs,
			OffRamp:                   offRamp,
		}
	}
	return selectors, configs, nil
}

// EncodeGetExpectedNextMessageNumber returns the calldata for getExpectedNextMessageNumber(destChainSelector).
func EncodeGetExpectedNextMessageNumber(destChainSelector uint64) ([]byte, error) {
	data, err := getExpectedNextMessageNumberFn.EncodeCall(destChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetExpectedNextMessageNumber: %w", err)
	}
	return data, nil
}

// DecodeUint64 decodes a single uint64 return such as getExpectedNextMessageNumber.
func DecodeUint64(data []byte) (uint64, error) {
	out, err := getExpectedNextMessageNumberFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("ccip: decodeUint64: %w", err)
	}
	return out, nil
}

// EncodeGetPoolBySourceToken returns the calldata for getPoolBySourceToken(destChainSelector, sourceToken).
func EncodeGetPoolBySourceToken(destChainSelector uint64, sourceToken *types.Address) ([]byte, error) {
	data, err := getPoolBySourceTokenFn.EncodeCall(destChainSelector, sourceToken)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetPoolBySourceToken: %w", err)
	}
	return data, nil
}
