package ccip

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// tokenBucketTuple is RateLimiter.TokenBucket as an ABI tuple.
var tokenBucketTuple = abi.Tuple(abi.Uint128, abi.Uint32, abi.Bool, abi.Uint128, abi.Uint128)

// Function signatures from TokenPool 2.0.0 and the TokenPool 1.5.x rate limiter views.
var (
	getTokenFn                           = abi.NewFunction("getToken", nil, abi.NewTypes(abi.Address))
	getTokenDecimalsFn                   = abi.NewFunction("getTokenDecimals", nil, abi.NewTypes(abi.Uint8))
	isSupportedTokenFn                   = abi.NewFunction("isSupportedToken", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	isSupportedChainFn                   = abi.NewFunction("isSupportedChain", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Bool))
	getSupportedChainsFn                 = abi.NewFunction("getSupportedChains", nil, abi.NewTypes(abi.Slice(abi.Uint64)))
	getRemoteTokenFn                     = abi.NewFunction("getRemoteToken", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Bytes))
	getRemotePoolsFn                     = abi.NewFunction("getRemotePools", abi.NewTypes(abi.Uint64), abi.NewTypes(abi.Slice(abi.Bytes)))
	getAllowedFinalityConfigFn           = abi.NewFunction("getAllowedFinalityConfig", nil, abi.NewTypes(abi.Bytes4))
	getCurrentRateLimiterStateFn         = abi.NewFunction("getCurrentRateLimiterState", abi.NewTypes(abi.Uint64, abi.Bool), abi.NewTypes(tokenBucketTuple, tokenBucketTuple))
	getCurrentOutboundRateLimiterStateFn = abi.NewFunction("getCurrentOutboundRateLimiterState", abi.NewTypes(abi.Uint64), abi.NewTypes(tokenBucketTuple))
	getCurrentInboundRateLimiterStateFn  = abi.NewFunction("getCurrentInboundRateLimiterState", abi.NewTypes(abi.Uint64), abi.NewTypes(tokenBucketTuple))
	getTokenTransferFeeConfigFn          = abi.NewFunction("getTokenTransferFeeConfig", abi.NewTypes(abi.Address, abi.Uint64, abi.Bytes4, abi.Bytes), abi.NewTypes(abi.Tuple(abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint16, abi.Uint16, abi.Bool)))
)

// EncodeGetToken returns the calldata for getToken().
func EncodeGetToken() []byte {
	return getTokenFn.SelectorBytes()
}

// EncodeGetTokenDecimals returns the calldata for getTokenDecimals().
func EncodeGetTokenDecimals() []byte {
	return getTokenDecimalsFn.SelectorBytes()
}

// DecodeUint8 decodes a single uint8 return such as getTokenDecimals.
func DecodeUint8(data []byte) (uint8, error) {
	out, err := getTokenDecimalsFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("ccip: decodeUint8: %w", err)
	}
	return out, nil
}

// EncodeIsSupportedToken returns the calldata for isSupportedToken(token).
func EncodeIsSupportedToken(token *types.Address) ([]byte, error) {
	data, err := isSupportedTokenFn.EncodeCall(token)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeIsSupportedToken: %w", err)
	}
	return data, nil
}

// EncodePoolIsSupportedChain returns the calldata for a pool's isSupportedChain(remoteChainSelector).
func EncodePoolIsSupportedChain(remoteChainSelector uint64) ([]byte, error) {
	data, err := isSupportedChainFn.EncodeCall(remoteChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodePoolIsSupportedChain: %w", err)
	}
	return data, nil
}

// EncodeGetSupportedChains returns the calldata for getSupportedChains().
func EncodeGetSupportedChains() []byte {
	return getSupportedChainsFn.SelectorBytes()
}

// DecodeGetSupportedChains decodes the pool's remote chain selectors.
func DecodeGetSupportedChains(data []byte) ([]uint64, error) {
	elems, err := getSupportedChainsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetSupportedChains: %w", err)
	}
	out := make([]uint64, len(elems))
	for i, e := range elems {
		selector, ok := e.(uint64)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetSupportedChains: chains[%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = selector
	}
	return out, nil
}

// EncodeGetRemoteToken returns the calldata for getRemoteToken(remoteChainSelector).
func EncodeGetRemoteToken(remoteChainSelector uint64) ([]byte, error) {
	data, err := getRemoteTokenFn.EncodeCall(remoteChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetRemoteToken: %w", err)
	}
	return data, nil
}

// DecodeBytes decodes a single bytes return such as getRemoteToken.
func DecodeBytes(data []byte) ([]byte, error) {
	out, err := getRemoteTokenFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeBytes: %w", err)
	}
	return out, nil
}

// EncodeGetRemotePools returns the calldata for getRemotePools(remoteChainSelector).
func EncodeGetRemotePools(remoteChainSelector uint64) ([]byte, error) {
	data, err := getRemotePoolsFn.EncodeCall(remoteChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetRemotePools: %w", err)
	}
	return data, nil
}

// DecodeGetRemotePools decodes the remote pool addresses, each in the remote chain's encoding.
func DecodeGetRemotePools(data []byte) ([][]byte, error) {
	elems, err := getRemotePoolsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetRemotePools: %w", err)
	}
	out := make([][]byte, len(elems))
	for i, e := range elems {
		pool, ok := e.([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: decodeGetRemotePools: pools[%d]: unexpected decoded type: %T", i, e)
		}
		out[i] = pool
	}
	return out, nil
}

// EncodeGetAllowedFinalityConfig returns the calldata for getAllowedFinalityConfig().
func EncodeGetAllowedFinalityConfig() []byte {
	return getAllowedFinalityConfigFn.SelectorBytes()
}

// DecodeGetAllowedFinalityConfig decodes the pool's allowed finality bytes4.
func DecodeGetAllowedFinalityConfig(data []byte) (FinalityConfig, error) {
	out, err := getAllowedFinalityConfigFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return FinalityConfig{}, fmt.Errorf("ccip: decodeGetAllowedFinalityConfig: %w", err)
	}
	if len(out) != 4 {
		return FinalityConfig{}, fmt.Errorf("ccip: decodeGetAllowedFinalityConfig: %d bytes, not 4", len(out))
	}
	return FinalityConfig(out), nil
}

// EncodeGetCurrentRateLimiterState returns the calldata for getCurrentRateLimiterState(remoteChainSelector, fastFinality).
func EncodeGetCurrentRateLimiterState(remoteChainSelector uint64, fastFinality bool) ([]byte, error) {
	data, err := getCurrentRateLimiterStateFn.EncodeCall(remoteChainSelector, fastFinality)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetCurrentRateLimiterState: %w", err)
	}
	return data, nil
}

// DecodeGetCurrentRateLimiterState decodes a 2.0 pool's outbound and inbound buckets.
func DecodeGetCurrentRateLimiterState(data []byte) (*RateLimiterState, error) {
	vals, err := getCurrentRateLimiterStateFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: %d results, not 2", len(vals))
	}
	outbound, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for outboundRateLimiterState: %T", vals[0])
	}
	if len(outbound) != 5 {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: outbound: %d fields, not 5", len(outbound))
	}
	outTokens, ok := outbound[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for outbound.tokens: %T", outbound[0])
	}
	outLastUpdated, ok := outbound[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for outbound.lastUpdated: %T", outbound[1])
	}
	outIsEnabled, ok := outbound[2].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for outbound.isEnabled: %T", outbound[2])
	}
	outCapacity, ok := outbound[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for outbound.capacity: %T", outbound[3])
	}
	outRate, ok := outbound[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for outbound.rate: %T", outbound[4])
	}
	inbound, ok := vals[1].([]any)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for inboundRateLimiterState: %T", vals[1])
	}
	if len(inbound) != 5 {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: inbound: %d fields, not 5", len(inbound))
	}
	inTokens, ok := inbound[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for inbound.tokens: %T", inbound[0])
	}
	inLastUpdated, ok := inbound[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for inbound.lastUpdated: %T", inbound[1])
	}
	inIsEnabled, ok := inbound[2].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for inbound.isEnabled: %T", inbound[2])
	}
	inCapacity, ok := inbound[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for inbound.capacity: %T", inbound[3])
	}
	inRate, ok := inbound[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetCurrentRateLimiterState: unexpected decoded type for inbound.rate: %T", inbound[4])
	}
	return &RateLimiterState{
		Outbound: TokenBucket{Tokens: outTokens, LastUpdated: outLastUpdated, IsEnabled: outIsEnabled, Capacity: outCapacity, Rate: outRate},
		Inbound:  TokenBucket{Tokens: inTokens, LastUpdated: inLastUpdated, IsEnabled: inIsEnabled, Capacity: inCapacity, Rate: inRate},
	}, nil
}

// EncodeGetCurrentOutboundRateLimiterState returns the calldata for a 1.5 pool's getCurrentOutboundRateLimiterState(remoteChainSelector).
func EncodeGetCurrentOutboundRateLimiterState(remoteChainSelector uint64) ([]byte, error) {
	data, err := getCurrentOutboundRateLimiterStateFn.EncodeCall(remoteChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetCurrentOutboundRateLimiterState: %w", err)
	}
	return data, nil
}

// EncodeGetCurrentInboundRateLimiterState returns the calldata for a 1.5 pool's getCurrentInboundRateLimiterState(remoteChainSelector).
func EncodeGetCurrentInboundRateLimiterState(remoteChainSelector uint64) ([]byte, error) {
	data, err := getCurrentInboundRateLimiterStateFn.EncodeCall(remoteChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetCurrentInboundRateLimiterState: %w", err)
	}
	return data, nil
}

// DecodeTokenBucket decodes the single TokenBucket a 1.5 pool's outbound or inbound limiter view returns.
func DecodeTokenBucket(data []byte) (*TokenBucket, error) {
	fields, err := getCurrentOutboundRateLimiterStateFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: %w", err)
	}
	if len(fields) != 5 {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: %d fields, not 5", len(fields))
	}
	bTokens, ok := fields[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: unexpected decoded type for tokens: %T", fields[0])
	}
	bLastUpdated, ok := fields[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: unexpected decoded type for lastUpdated: %T", fields[1])
	}
	bIsEnabled, ok := fields[2].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: unexpected decoded type for isEnabled: %T", fields[2])
	}
	bCapacity, ok := fields[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: unexpected decoded type for capacity: %T", fields[3])
	}
	bRate, ok := fields[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeTokenBucket: unexpected decoded type for rate: %T", fields[4])
	}
	return &TokenBucket{Tokens: bTokens, LastUpdated: bLastUpdated, IsEnabled: bIsEnabled, Capacity: bCapacity, Rate: bRate}, nil
}

// EncodeGetTokenTransferFeeConfig returns the calldata for getTokenTransferFeeConfig(localToken, destChainSelector, requestedFinalityConfig, tokenArgs).
func EncodeGetTokenTransferFeeConfig(localToken *types.Address, destChainSelector uint64, finality FinalityConfig, tokenArgs []byte) ([]byte, error) {
	if tokenArgs == nil {
		tokenArgs = []byte{}
	}
	data, err := getTokenTransferFeeConfigFn.EncodeCall(localToken, destChainSelector, finality[:], tokenArgs)
	if err != nil {
		return nil, fmt.Errorf("ccip: encodeGetTokenTransferFeeConfig: %w", err)
	}
	return data, nil
}

// DecodeGetTokenTransferFeeConfig decodes IPoolV2.TokenTransferFeeConfig.
func DecodeGetTokenTransferFeeConfig(data []byte) (*TokenTransferFeeConfig, error) {
	fields, err := getTokenTransferFeeConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: %w", err)
	}
	if len(fields) != 7 {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: %d fields, not 7", len(fields))
	}
	destGasOverhead, ok := fields[0].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for destGasOverhead: %T", fields[0])
	}
	destBytesOverhead, ok := fields[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for destBytesOverhead: %T", fields[1])
	}
	finalityFeeUSDCents, ok := fields[2].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for finalityFeeUSDCents: %T", fields[2])
	}
	fastFinalityFeeUSDCents, ok := fields[3].(uint32)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for fastFinalityFeeUSDCents: %T", fields[3])
	}
	finalityTransferFeeBps, ok := fields[4].(uint16)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for finalityTransferFeeBps: %T", fields[4])
	}
	fastFinalityTransferFeeBps, ok := fields[5].(uint16)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for fastFinalityTransferFeeBps: %T", fields[5])
	}
	isEnabled, ok := fields[6].(bool)
	if !ok {
		return nil, fmt.Errorf("ccip: decodeGetTokenTransferFeeConfig: unexpected decoded type for isEnabled: %T", fields[6])
	}
	return &TokenTransferFeeConfig{
		DestGasOverhead:            destGasOverhead,
		DestBytesOverhead:          destBytesOverhead,
		FinalityFeeUSDCents:        finalityFeeUSDCents,
		FastFinalityFeeUSDCents:    fastFinalityFeeUSDCents,
		FinalityTransferFeeBps:     finalityTransferFeeBps,
		FastFinalityTransferFeeBps: fastFinalityTransferFeeBps,
		IsEnabled:                  isEnabled,
	}, nil
}
