package vrf

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWrapperReader = (*WrapperReader)(nil)

// IWrapperReader is the read surface of IWrapper plus an eth_call simulation of requestRandomWordsInNative.
type IWrapperReader interface {
	GetLastRequestID(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*big.Int, error)
	CalculateRequestPrice(ctx context.Context, opts *bind.CallOptions, req *RequestPriceRequest) (*big.Int, error)
	CalculateRequestPriceNative(ctx context.Context, opts *bind.CallOptions, req *RequestPriceRequest) (*big.Int, error)
	EstimateRequestPrice(ctx context.Context, opts *bind.CallOptions, req *EstimateRequestPriceRequest) (*big.Int, error)
	EstimateRequestPriceNative(ctx context.Context, opts *bind.CallOptions, req *EstimateRequestPriceRequest) (*big.Int, error)
	GetLink(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error)
	GetLinkNativeFeed(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error)
	GetSubscriptionID(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*big.Int, error)
	GetCoordinator(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error)
	GetOwner(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error)
	GetConfig(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*WrapperConfig, error)
	GetCallback(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*Callback, error)
	IsConfigured(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (bool, error)
	IsDisabled(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (bool, error)
	GetFulfillmentTxSize(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (uint32, error)
	TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (string, error)
	CheckPaymentMode(ctx context.Context, opts *bind.CallOptions, req *CheckPaymentModeRequest) error
	CallRequestRandomWordsInNative(ctx context.Context, opts *bind.CallOptions, req *RequestRandomWordsInNativeRequest) (*big.Int, error)
}

// WrapperReader reads a VRF v2.5 direct funding wrapper over a Client.
type WrapperReader struct {
	c rpc.Client
}

func NewWrapperReader(c rpc.Client) *WrapperReader {
	return &WrapperReader{
		c: c,
	}
}

// GetLastRequestID returns the id of the wrapper's latest LINK-paid request, reliable only inside the requesting transaction.
func (r *WrapperReader) GetLastRequestID(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: lastRequestId: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLastRequestID())
	if err != nil {
		return nil, fmt.Errorf("vrf: lastRequestId: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: lastRequestId: %w", err)
	}

	return out, nil
}

// CalculateRequestPrice returns the LINK price in juels at the eth_call's tx.gasprice, which the node picks and may be 0, so quote with EstimateRequestPrice at the gas price the request will pay.
func (r *WrapperReader) CalculateRequestPrice(ctx context.Context, opts *bind.CallOptions, req *RequestPriceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPrice: %w", err)
	}

	calldata, err := EncodeCalculateRequestPrice(req.CallbackGasLimit, req.NumWords)
	if err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPrice: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPrice: %w", err)
	}

	return out, nil
}

// CalculateRequestPriceNative returns the native price in wei at the eth_call's tx.gasprice, which the node picks and may be 0, so quote with EstimateRequestPriceNative at the gas price the request will pay.
func (r *WrapperReader) CalculateRequestPriceNative(ctx context.Context, opts *bind.CallOptions, req *RequestPriceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPriceNative: %w", err)
	}

	calldata, err := EncodeCalculateRequestPriceNative(req.CallbackGasLimit, req.NumWords)
	if err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPriceNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPriceNative: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: calculateRequestPriceNative: %w", err)
	}

	return out, nil
}

// EstimateRequestPrice returns the LINK price in juels of a request sent at req.GasPrice.
func (r *WrapperReader) EstimateRequestPrice(ctx context.Context, opts *bind.CallOptions, req *EstimateRequestPriceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPrice: %w", err)
	}

	calldata, err := EncodeEstimateRequestPrice(req.CallbackGasLimit, req.NumWords, req.GasPrice)
	if err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPrice: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPrice: %w", err)
	}

	return out, nil
}

// EstimateRequestPriceNative returns the native price in wei of a request sent at req.GasPrice.
func (r *WrapperReader) EstimateRequestPriceNative(ctx context.Context, opts *bind.CallOptions, req *EstimateRequestPriceRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPriceNative: %w", err)
	}

	calldata, err := EncodeEstimateRequestPriceNative(req.CallbackGasLimit, req.NumWords, req.GasPrice)
	if err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPriceNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPriceNative: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: estimateRequestPriceNative: %w", err)
	}

	return out, nil
}

// GetLink returns the LINK token the wrapper accepts through onTokenTransfer.
func (r *WrapperReader) GetLink(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: link: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrapperLink())
	if err != nil {
		return nil, fmt.Errorf("vrf: link: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: link: %w", err)
	}

	return out, nil
}

// GetLinkNativeFeed returns the LINK/native price feed the wrapper prices LINK requests with.
func (r *WrapperReader) GetLinkNativeFeed(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: linkNativeFeed: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrapperLinkNativeFeed())
	if err != nil {
		return nil, fmt.Errorf("vrf: linkNativeFeed: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: linkNativeFeed: %w", err)
	}

	return out, nil
}

// GetSubscriptionID returns the coordinator subscription the wrapper owns and bills every request to.
func (r *WrapperReader) GetSubscriptionID(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: SUBSCRIPTION_ID: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeSubscriptionID())
	if err != nil {
		return nil, fmt.Errorf("vrf: SUBSCRIPTION_ID: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: SUBSCRIPTION_ID: %w", err)
	}

	return out, nil
}

// GetCoordinator returns the coordinator the wrapper requests from.
func (r *WrapperReader) GetCoordinator(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_vrfCoordinator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrapperCoordinator())
	if err != nil {
		return nil, fmt.Errorf("vrf: s_vrfCoordinator: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_vrfCoordinator: %w", err)
	}

	return out, nil
}

// GetOwner returns the wrapper owner, who sets the config and withdraws the fees.
func (r *WrapperReader) GetOwner(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: owner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetOwner())
	if err != nil {
		return nil, fmt.Errorf("vrf: owner: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: owner: %w", err)
	}

	return out, nil
}

// GetConfig returns the wrapper fee parameters, gas overheads, key hash and word limit.
func (r *WrapperReader) GetConfig(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (*WrapperConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: getConfig: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeWrapperGetConfig())
	if err != nil {
		return nil, fmt.Errorf("vrf: getConfig: %w", MapRevertError(err))
	}

	out, err := DecodeWrapperGetConfig(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: getConfig: %w", err)
	}

	return out, nil
}

// GetCallback returns pending request req.RequestID's consumer, gas limit and gas price, zeroed once fulfilled.
func (r *WrapperReader) GetCallback(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*Callback, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_callbacks: %w", err)
	}

	calldata, err := EncodeGetCallback(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_callbacks: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_callbacks: %w", MapRevertError(err))
	}

	out, err := DecodeGetCallback(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_callbacks: %w", err)
	}

	return out, nil
}

// IsConfigured reports whether the owner has set the wrapper config.
func (r *WrapperReader) IsConfigured(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("vrf: s_configured: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsConfigured())
	if err != nil {
		return false, fmt.Errorf("vrf: s_configured: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("vrf: s_configured: %w", err)
	}

	return out, nil
}

// IsDisabled reports whether the owner has stopped new requests.
func (r *WrapperReader) IsDisabled(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("vrf: s_disabled: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeIsDisabled())
	if err != nil {
		return false, fmt.Errorf("vrf: s_disabled: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("vrf: s_disabled: %w", err)
	}

	return out, nil
}

// GetFulfillmentTxSize returns the fulfillment size in bytes the L1 data fee is priced on.
func (r *WrapperReader) GetFulfillmentTxSize(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (uint32, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("vrf: s_fulfillmentTxSizeBytes: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetFulfillmentTxSize())
	if err != nil {
		return 0, fmt.Errorf("vrf: s_fulfillmentTxSizeBytes: %w", MapRevertError(err))
	}

	out, err := DecodeGetFulfillmentTxSize(data)
	if err != nil {
		return 0, fmt.Errorf("vrf: s_fulfillmentTxSizeBytes: %w", err)
	}

	return out, nil
}

// TypeAndVersion returns the wrapper type and version, such as "VRFV2PlusWrapper 1.0.0".
func (r *WrapperReader) TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *WrapperRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("vrf: typeAndVersion: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTypeAndVersion())
	if err != nil {
		return "", fmt.Errorf("vrf: typeAndVersion: %w", MapRevertError(err))
	}

	out, err := DecodeTypeAndVersion(data)
	if err != nil {
		return "", fmt.Errorf("vrf: typeAndVersion: %w", err)
	}

	return out, nil
}

// CheckPaymentMode returns nil when req.ExtraArgs pays the way req.LinkMode says, else the wrapper's revert mapped to a sentinel.
func (r *WrapperReader) CheckPaymentMode(ctx context.Context, opts *bind.CallOptions, req *CheckPaymentModeRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("vrf: checkPaymentMode: %w", err)
	}

	calldata, err := EncodeCheckPaymentMode(req.ExtraArgs, req.LinkMode)
	if err != nil {
		return fmt.Errorf("vrf: checkPaymentMode: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("vrf: checkPaymentMode: %w", MapRevertError(err))
	}

	return nil
}

// CallRequestRandomWordsInNative simulates requestRandomWordsInNative from opts.From, which is required, sending req.Amount as value, so opts.Value must be nil; the call runs at the node's tx.gasprice, so size req.Amount with EstimateRequestPriceNative at the price the real tx pays.
func (r *WrapperReader) CallRequestRandomWordsInNative(ctx context.Context, opts *bind.CallOptions, req *RequestRandomWordsInNativeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWordsInNative: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("vrf: callRequestRandomWordsInNative: %w: opts.From is unset, and the wrapper calls the sender back", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWordsInNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount

	calldata, err := EncodeRequestRandomWordsInNative(req.CallbackGasLimit, req.RequestConfirmations, req.NumWords, EncodeExtraArgsV1(true))
	if err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWordsInNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, &o, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWordsInNative: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWordsInNative: %w", err)
	}

	return out, nil
}
