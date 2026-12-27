package vrf

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// WrapperRequest names the VRF direct funding wrapper Contract for the no-argument reads.
type WrapperRequest struct {
	Contract *types.Address
}

func NewWrapperRequest(contract *types.Address) *WrapperRequest {
	return &WrapperRequest{
		Contract: contract,
	}
}

func (r *WrapperRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestPriceRequest is calculateRequestPrice or calculateRequestPriceNative(callbackGasLimit, numWords)'s input on Contract, priced at the call's gas price.
type RequestPriceRequest struct {
	Contract         *types.Address
	CallbackGasLimit uint32
	NumWords         uint32
}

func NewRequestPriceRequest(contract *types.Address, callbackGasLimit, numWords uint32) *RequestPriceRequest {
	return &RequestPriceRequest{
		Contract:         contract,
		CallbackGasLimit: callbackGasLimit,
		NumWords:         numWords,
	}
}

func (r *RequestPriceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// EstimateRequestPriceRequest is estimateRequestPrice or estimateRequestPriceNative's input on Contract, priced at GasPrice wei.
type EstimateRequestPriceRequest struct {
	Contract         *types.Address
	CallbackGasLimit uint32
	NumWords         uint32
	GasPrice         *big.Int
}

func NewEstimateRequestPriceRequest(contract *types.Address, callbackGasLimit, numWords uint32, gasPrice *big.Int) *EstimateRequestPriceRequest {
	return &EstimateRequestPriceRequest{
		Contract:         contract,
		CallbackGasLimit: callbackGasLimit,
		NumWords:         numWords,
		GasPrice:         gasPrice,
	}
}

func (r *EstimateRequestPriceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.GasPrice == nil {
		return fmt.Errorf("%w: gasPrice is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.GasPrice, 256) {
		return fmt.Errorf("%w: gasPrice is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// CheckPaymentModeRequest is checkPaymentMode(extraArgs, isLinkMode)'s input on Contract, which reverts when ExtraArgs does not match LinkMode.
type CheckPaymentModeRequest struct {
	Contract  *types.Address
	ExtraArgs []byte
	LinkMode  bool
}

func NewCheckPaymentModeRequest(contract *types.Address, extraArgs []byte, linkMode bool) *CheckPaymentModeRequest {
	return &CheckPaymentModeRequest{
		Contract:  contract,
		ExtraArgs: extraArgs,
		LinkMode:  linkMode,
	}
}

func (r *CheckPaymentModeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestRandomWordsInNativeRequest is requestRandomWordsInNative's input on Contract, paying Amount as value, where any excess over the price is kept.
type RequestRandomWordsInNativeRequest struct {
	Contract             *types.Address
	CallbackGasLimit     uint32
	RequestConfirmations uint16
	NumWords             uint32
	Amount               *big.Int
}

func NewRequestRandomWordsInNativeRequest(contract *types.Address, callbackGasLimit uint32, requestConfirmations uint16, numWords uint32, amount *big.Int) *RequestRandomWordsInNativeRequest {
	return &RequestRandomWordsInNativeRequest{
		Contract:             contract,
		CallbackGasLimit:     callbackGasLimit,
		RequestConfirmations: requestConfirmations,
		NumWords:             numWords,
		Amount:               amount,
	}
}

func (r *RequestRandomWordsInNativeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RequestRandomWordsWithLinkRequest pays the wrapper Contract Amount LINK through Token's transferAndCall, where any excess over the price is kept.
type RequestRandomWordsWithLinkRequest struct {
	Contract             *types.Address
	Token                *types.Address
	CallbackGasLimit     uint32
	RequestConfirmations uint16
	NumWords             uint32
	Amount               *big.Int
}

func NewRequestRandomWordsWithLinkRequest(contract, token *types.Address, callbackGasLimit uint32, requestConfirmations uint16, numWords uint32, amount *big.Int) *RequestRandomWordsWithLinkRequest {
	return &RequestRandomWordsWithLinkRequest{
		Contract:             contract,
		Token:                token,
		CallbackGasLimit:     callbackGasLimit,
		RequestConfirmations: requestConfirmations,
		NumWords:             numWords,
		Amount:               amount,
	}
}

func (r *RequestRandomWordsWithLinkRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	if r.Token.IsZero() {
		return fmt.Errorf("%w: token is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// WrapperConfig mirrors VRFV2PlusWrapper.getConfig, where KeyHash is the gas lane every wrapper request uses.
type WrapperConfig struct {
	FallbackWeiPerUnitLink            *big.Int
	StalenessSeconds                  uint32
	FulfillmentFlatFeeNativePPM       uint32
	FulfillmentFlatFeeLinkDiscountPPM uint32
	WrapperGasOverhead                uint32
	CoordinatorGasOverheadNative      uint32
	CoordinatorGasOverheadLink        uint32
	CoordinatorGasOverheadPerWord     uint16
	WrapperNativePremiumPercentage    uint8
	WrapperLinkPremiumPercentage      uint8
	KeyHash                           *types.Hash
	MaxNumWords                       uint8
}

func NewWrapperConfig(fallbackWeiPerUnitLink *big.Int, stalenessSeconds, fulfillmentFlatFeeNativePPM, fulfillmentFlatFeeLinkDiscountPPM, wrapperGasOverhead, coordinatorGasOverheadNative, coordinatorGasOverheadLink uint32, coordinatorGasOverheadPerWord uint16, wrapperNativePremiumPercentage, wrapperLinkPremiumPercentage uint8, keyHash *types.Hash, maxNumWords uint8) *WrapperConfig {
	return &WrapperConfig{
		FallbackWeiPerUnitLink:            fallbackWeiPerUnitLink,
		StalenessSeconds:                  stalenessSeconds,
		FulfillmentFlatFeeNativePPM:       fulfillmentFlatFeeNativePPM,
		FulfillmentFlatFeeLinkDiscountPPM: fulfillmentFlatFeeLinkDiscountPPM,
		WrapperGasOverhead:                wrapperGasOverhead,
		CoordinatorGasOverheadNative:      coordinatorGasOverheadNative,
		CoordinatorGasOverheadLink:        coordinatorGasOverheadLink,
		CoordinatorGasOverheadPerWord:     coordinatorGasOverheadPerWord,
		WrapperNativePremiumPercentage:    wrapperNativePremiumPercentage,
		WrapperLinkPremiumPercentage:      wrapperLinkPremiumPercentage,
		KeyHash:                           keyHash,
		MaxNumWords:                       maxNumWords,
	}
}

// Callback mirrors VRFV2PlusWrapper.Callback, the pending request's consumer, its gas limit and the request gas price.
type Callback struct {
	CallbackAddress  *types.Address
	CallbackGasLimit uint32
	RequestGasPrice  uint64
}

func NewCallback(callbackAddress *types.Address, callbackGasLimit uint32, requestGasPrice uint64) *Callback {
	return &Callback{
		CallbackAddress:  callbackAddress,
		CallbackGasLimit: callbackGasLimit,
		RequestGasPrice:  requestGasPrice,
	}
}

// WrapperFulfillmentFailedEvent mirrors WrapperFulfillmentFailed(requestId, consumer), emitted when the consumer callback reverts or has no code.
type WrapperFulfillmentFailedEvent struct {
	Contract  *types.Address
	RequestID *big.Int
	Consumer  *types.Address
}

func NewWrapperFulfillmentFailedEvent(contract *types.Address, requestID *big.Int, consumer *types.Address) *WrapperFulfillmentFailedEvent {
	return &WrapperFulfillmentFailedEvent{
		Contract:  contract,
		RequestID: requestID,
		Consumer:  consumer,
	}
}
