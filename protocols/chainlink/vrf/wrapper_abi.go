package vrf

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// wrapperLinkRequestTypes is the abi.encode(callbackGasLimit, requestConfirmations, numWords, extraArgs) the wrapper's onTokenTransfer decodes.
var wrapperLinkRequestTypes = abi.NewTypes(abi.Uint32, abi.Uint16, abi.Uint32, abi.Bytes)

// Function signatures from IVRFV2PlusWrapper and the public state of VRFV2PlusWrapper.
var (
	lastRequestIdFn               = abi.NewFunction("lastRequestId", nil, abi.NewTypes(abi.Uint256))
	calculateRequestPriceFn       = abi.NewFunction("calculateRequestPrice", abi.NewTypes(abi.Uint32, abi.Uint32), abi.NewTypes(abi.Uint256))
	calculateRequestPriceNativeFn = abi.NewFunction("calculateRequestPriceNative", abi.NewTypes(abi.Uint32, abi.Uint32), abi.NewTypes(abi.Uint256))
	estimateRequestPriceFn        = abi.NewFunction("estimateRequestPrice", abi.NewTypes(abi.Uint32, abi.Uint32, abi.Uint256), abi.NewTypes(abi.Uint256))
	estimateRequestPriceNativeFn  = abi.NewFunction("estimateRequestPriceNative", abi.NewTypes(abi.Uint32, abi.Uint32, abi.Uint256), abi.NewTypes(abi.Uint256))
	requestRandomWordsInNativeFn  = abi.NewFunction("requestRandomWordsInNative", abi.NewTypes(abi.Uint32, abi.Uint16, abi.Uint32, abi.Bytes), abi.NewTypes(abi.Uint256))
	wrapperLinkFn                 = abi.NewFunction("link", nil, abi.NewTypes(abi.Address))
	wrapperLinkNativeFeedFn       = abi.NewFunction("linkNativeFeed", nil, abi.NewTypes(abi.Address))
	subscriptionIdFn              = abi.NewFunction("SUBSCRIPTION_ID", nil, abi.NewTypes(abi.Uint256))
	sVrfCoordinatorFn             = abi.NewFunction("s_vrfCoordinator", nil, abi.NewTypes(abi.Address))
	wrapperGetConfigFn            = abi.NewFunction("getConfig", nil, abi.NewTypes(abi.Int256, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint32, abi.Uint16, abi.Uint8, abi.Uint8, abi.Bytes32, abi.Uint8))
	sCallbacksFn                  = abi.NewFunction("s_callbacks", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Address, abi.Uint32, abi.Uint64))
	sConfiguredFn                 = abi.NewFunction("s_configured", nil, abi.NewTypes(abi.Bool))
	sDisabledFn                   = abi.NewFunction("s_disabled", nil, abi.NewTypes(abi.Bool))
	sFulfillmentTxSizeBytesFn     = abi.NewFunction("s_fulfillmentTxSizeBytes", nil, abi.NewTypes(abi.Uint32))
	typeAndVersionFn              = abi.NewFunction("typeAndVersion", nil, abi.NewTypes(abi.String))
	checkPaymentModeFn            = abi.NewFunction("checkPaymentMode", abi.NewTypes(abi.Bytes, abi.Bool), nil)
)

// wrapperFulfillmentFailedEvent is VRFV2PlusWrapper's WrapperFulfillmentFailed(requestId, consumer).
var wrapperFulfillmentFailedEvent = abi.NewEvent("WrapperFulfillmentFailed", []abi.EventParam{
	{Type: abi.Uint256, Indexed: true},
	{Type: abi.Address, Indexed: true},
}, false)

// EncodeWrapperLinkRequest returns the transferAndCall data asking the wrapper for numWords words paid in LINK, where extraArgs must not ask for native payment.
func EncodeWrapperLinkRequest(callbackGasLimit uint32, requestConfirmations uint16, numWords uint32, extraArgs []byte) ([]byte, error) {
	data, err := abi.Pack(wrapperLinkRequestTypes, callbackGasLimit, requestConfirmations, numWords, extraArgs)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeWrapperLinkRequest: %w", err)
	}
	return data, nil
}

// EncodeLastRequestID returns the calldata for lastRequestId().
func EncodeLastRequestID() []byte {
	return lastRequestIdFn.SelectorBytes()
}

// DecodeUint256 decodes the single uint256 lastRequestId, SUBSCRIPTION_ID and the price getters return.
func DecodeUint256(data []byte) (*big.Int, error) {
	out, err := lastRequestIdFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeUint256: %w", err)
	}
	return out, nil
}

// EncodeCalculateRequestPrice returns the calldata for calculateRequestPrice(callbackGasLimit, numWords).
func EncodeCalculateRequestPrice(callbackGasLimit, numWords uint32) ([]byte, error) {
	data, err := calculateRequestPriceFn.EncodeCall(callbackGasLimit, numWords)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeCalculateRequestPrice: %w", err)
	}
	return data, nil
}

// EncodeCalculateRequestPriceNative returns the calldata for calculateRequestPriceNative(callbackGasLimit, numWords).
func EncodeCalculateRequestPriceNative(callbackGasLimit, numWords uint32) ([]byte, error) {
	data, err := calculateRequestPriceNativeFn.EncodeCall(callbackGasLimit, numWords)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeCalculateRequestPriceNative: %w", err)
	}
	return data, nil
}

// EncodeEstimateRequestPrice returns the calldata for estimateRequestPrice(callbackGasLimit, numWords, requestGasPriceWei).
func EncodeEstimateRequestPrice(callbackGasLimit, numWords uint32, gasPrice *big.Int) ([]byte, error) {
	data, err := estimateRequestPriceFn.EncodeCall(callbackGasLimit, numWords, gasPrice)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeEstimateRequestPrice: %w", err)
	}
	return data, nil
}

// EncodeEstimateRequestPriceNative returns the calldata for estimateRequestPriceNative(callbackGasLimit, numWords, requestGasPriceWei).
func EncodeEstimateRequestPriceNative(callbackGasLimit, numWords uint32, gasPrice *big.Int) ([]byte, error) {
	data, err := estimateRequestPriceNativeFn.EncodeCall(callbackGasLimit, numWords, gasPrice)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeEstimateRequestPriceNative: %w", err)
	}
	return data, nil
}

// EncodeRequestRandomWordsInNative returns the calldata for requestRandomWordsInNative(callbackGasLimit, requestConfirmations, numWords, extraArgs).
func EncodeRequestRandomWordsInNative(callbackGasLimit uint32, requestConfirmations uint16, numWords uint32, extraArgs []byte) ([]byte, error) {
	data, err := requestRandomWordsInNativeFn.EncodeCall(callbackGasLimit, requestConfirmations, numWords, extraArgs)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeRequestRandomWordsInNative: %w", err)
	}
	return data, nil
}

// EncodeWrapperLink returns the calldata for link().
func EncodeWrapperLink() []byte {
	return wrapperLinkFn.SelectorBytes()
}

// EncodeWrapperLinkNativeFeed returns the calldata for linkNativeFeed().
func EncodeWrapperLinkNativeFeed() []byte {
	return wrapperLinkNativeFeedFn.SelectorBytes()
}

// EncodeSubscriptionID returns the calldata for SUBSCRIPTION_ID().
func EncodeSubscriptionID() []byte {
	return subscriptionIdFn.SelectorBytes()
}

// EncodeWrapperCoordinator returns the calldata for s_vrfCoordinator().
func EncodeWrapperCoordinator() []byte {
	return sVrfCoordinatorFn.SelectorBytes()
}

// EncodeWrapperGetConfig returns the calldata for getConfig().
func EncodeWrapperGetConfig() []byte {
	return wrapperGetConfigFn.SelectorBytes()
}

// DecodeWrapperGetConfig decodes the twelve values getConfig returns.
func DecodeWrapperGetConfig(data []byte) (*WrapperConfig, error) {
	vals, err := wrapperGetConfigFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: %w", err)
	}
	if len(vals) != 12 {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: expected 12 return values, got %d", len(vals))
	}

	fallback, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for fallbackWeiPerUnitLink: %T", vals[0])
	}
	staleness, ok := vals[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for stalenessSeconds: %T", vals[1])
	}
	flatFeeNative, ok := vals[2].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for fulfillmentFlatFeeNativePPM: %T", vals[2])
	}
	linkDiscount, ok := vals[3].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for fulfillmentFlatFeeLinkDiscountPPM: %T", vals[3])
	}
	wrapperOverhead, ok := vals[4].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for wrapperGasOverhead: %T", vals[4])
	}
	overheadNative, ok := vals[5].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for coordinatorGasOverheadNative: %T", vals[5])
	}
	overheadLink, ok := vals[6].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for coordinatorGasOverheadLink: %T", vals[6])
	}
	overheadPerWord, ok := vals[7].(uint16)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for coordinatorGasOverheadPerWord: %T", vals[7])
	}
	nativePremium, ok := vals[8].(uint8)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for wrapperNativePremiumPercentage: %T", vals[8])
	}
	linkPremium, ok := vals[9].(uint8)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for wrapperLinkPremiumPercentage: %T", vals[9])
	}
	keyHash, ok := vals[10].([]byte)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for keyHash: %T", vals[10])
	}
	maxNumWords, ok := vals[11].(uint8)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeWrapperGetConfig: unexpected decoded type for maxNumWords: %T", vals[11])
	}

	return NewWrapperConfig(fallback, staleness, flatFeeNative, linkDiscount, wrapperOverhead, overheadNative, overheadLink, overheadPerWord, nativePremium, linkPremium, types.NewHashFromBytes(keyHash), maxNumWords), nil
}

// EncodeGetCallback returns the calldata for s_callbacks(requestId).
func EncodeGetCallback(requestID *big.Int) ([]byte, error) {
	data, err := sCallbacksFn.EncodeCall(requestID)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeGetCallback: %w", err)
	}
	return data, nil
}

// DecodeGetCallback decodes the callback address, gas limit and request gas price s_callbacks returns, all zero once fulfilled.
func DecodeGetCallback(data []byte) (*Callback, error) {
	vals, err := sCallbacksFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: decodeGetCallback: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("vrf: decodeGetCallback: expected 3 return values, got %d", len(vals))
	}

	addr, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetCallback: unexpected decoded type for callbackAddress: %T", vals[0])
	}
	gasLimit, ok := vals[1].(uint32)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetCallback: unexpected decoded type for callbackGasLimit: %T", vals[1])
	}
	gasPrice, ok := vals[2].(uint64)
	if !ok {
		return nil, fmt.Errorf("vrf: decodeGetCallback: unexpected decoded type for requestGasPrice: %T", vals[2])
	}

	return NewCallback(addr, gasLimit, gasPrice), nil
}

// EncodeIsConfigured returns the calldata for s_configured().
func EncodeIsConfigured() []byte {
	return sConfiguredFn.SelectorBytes()
}

// EncodeIsDisabled returns the calldata for s_disabled().
func EncodeIsDisabled() []byte {
	return sDisabledFn.SelectorBytes()
}

// DecodeBool decodes the single bool s_configured and s_disabled return.
func DecodeBool(data []byte) (bool, error) {
	out, err := sConfiguredFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("vrf: decodeBool: %w", err)
	}
	return out, nil
}

// EncodeGetFulfillmentTxSize returns the calldata for s_fulfillmentTxSizeBytes().
func EncodeGetFulfillmentTxSize() []byte {
	return sFulfillmentTxSizeBytesFn.SelectorBytes()
}

// DecodeGetFulfillmentTxSize decodes the uint32 s_fulfillmentTxSizeBytes returns.
func DecodeGetFulfillmentTxSize(data []byte) (uint32, error) {
	out, err := sFulfillmentTxSizeBytesFn.DecodeSingleReturn[uint32](data)
	if err != nil {
		return 0, fmt.Errorf("vrf: decodeGetFulfillmentTxSize: %w", err)
	}
	return out, nil
}

// EncodeTypeAndVersion returns the calldata for typeAndVersion().
func EncodeTypeAndVersion() []byte {
	return typeAndVersionFn.SelectorBytes()
}

// DecodeTypeAndVersion decodes the string typeAndVersion returns.
func DecodeTypeAndVersion(data []byte) (string, error) {
	out, err := typeAndVersionFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("vrf: decodeTypeAndVersion: %w", err)
	}
	return out, nil
}

// EncodeCheckPaymentMode returns the calldata for checkPaymentMode(extraArgs, isLinkMode).
func EncodeCheckPaymentMode(extraArgs []byte, isLinkMode bool) ([]byte, error) {
	data, err := checkPaymentModeFn.EncodeCall(extraArgs, isLinkMode)
	if err != nil {
		return nil, fmt.Errorf("vrf: encodeCheckPaymentMode: %w", err)
	}
	return data, nil
}
