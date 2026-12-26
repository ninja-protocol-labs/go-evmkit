package v4

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ INativeTokenGatewayReader = (*NativeTokenGatewayReader)(nil)

// INativeTokenGatewayReader is the read surface of INativeTokenGateway plus eth_call simulations of its native actions.
type INativeTokenGatewayReader interface {
	GetNativeTokenWrapper(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
	IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error)
	GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error)
	CallSupplyNative(ctx context.Context, opts *bind.CallOptions, req *SupplyNativeRequest) (*ActionResult, error)
	CallSupplyAsCollateralNative(ctx context.Context, opts *bind.CallOptions, req *SupplyAsCollateralNativeRequest) (*ActionResult, error)
	CallWithdrawNative(ctx context.Context, opts *bind.CallOptions, req *WithdrawNativeRequest) (*ActionResult, error)
	CallBorrowNative(ctx context.Context, opts *bind.CallOptions, req *BorrowNativeRequest) (*ActionResult, error)
	CallRepayNative(ctx context.Context, opts *bind.CallOptions, req *RepayNativeRequest) (*ActionResult, error)
}

// NativeTokenGatewayReader reads an Aave V4 NativeTokenGateway over a Client.
type NativeTokenGatewayReader struct {
	c rpc.Client
}

func NewNativeTokenGatewayReader(c rpc.Client) *NativeTokenGatewayReader {
	return &NativeTokenGatewayReader{
		c: c,
	}
}

// GetNativeTokenWrapper returns the wrapped-native token (WETH, WAVAX) req.Contract wraps and unwraps.
func (r *NativeTokenGatewayReader) GetNativeTokenWrapper(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: nativeTokenWrapper: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeNativeTokenWrapper())
	if err != nil {
		return nil, fmt.Errorf("aavev4: nativeTokenWrapper: %w", MapRevertError(err))
	}

	out, err := DecodeNativeTokenWrapper(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: nativeTokenWrapper: %w", err)
	}

	return out, nil
}

// IsSpokeRegistered reports whether req.Contract accepts actions on req.Spoke.
func (r *NativeTokenGatewayReader) IsSpokeRegistered(ctx context.Context, opts *bind.CallOptions, req *IsSpokeRegisteredRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	calldata, err := EncodeIsSpokeRegistered(req.Spoke)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", MapRevertError(err))
	}

	out, err := DecodeIsSpokeRegistered(data)
	if err != nil {
		return false, fmt.Errorf("aavev4: isSpokeRegistered: %w", err)
	}

	return out, nil
}

// GetRescueGuardian returns the account allowed to rescue tokens or native stuck in req.Contract.
func (r *NativeTokenGatewayReader) GetRescueGuardian(ctx context.Context, opts *bind.CallOptions, req *GatewayRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRescueGuardian())
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", MapRevertError(err))
	}

	out, err := DecodeRescueGuardian(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: rescueGuardian: %w", err)
	}

	return out, nil
}

// CallSupplyNative simulates supplyNative on req.Contract from opts.From, which is required, sending req.Amount as value, so opts.Value must be nil.
func (r *NativeTokenGatewayReader) CallSupplyNative(ctx context.Context, opts *bind.CallOptions, req *SupplyNativeRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyNative: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callSupplyNative: %w: opts.From is unset, and the gateway would act for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("aavev4: callSupplyNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount

	calldata, err := EncodeSupplyNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, &o, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyNative: %w", MapRevertError(err))
	}

	out, err := DecodeSupplyNative(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyNative: %w", err)
	}

	return out, nil
}

// CallSupplyAsCollateralNative simulates supplyAsCollateralNative on req.Contract from opts.From, which is required, sending req.Amount as value, so opts.Value must be nil.
func (r *NativeTokenGatewayReader) CallSupplyAsCollateralNative(ctx context.Context, opts *bind.CallOptions, req *SupplyAsCollateralNativeRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyAsCollateralNative: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callSupplyAsCollateralNative: %w: opts.From is unset, and the gateway would act for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("aavev4: callSupplyAsCollateralNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount

	calldata, err := EncodeSupplyAsCollateralNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyAsCollateralNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, &o, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyAsCollateralNative: %w", MapRevertError(err))
	}

	out, err := DecodeSupplyAsCollateralNative(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callSupplyAsCollateralNative: %w", err)
	}

	return out, nil
}

// CallWithdrawNative simulates withdrawNative on req.Contract from opts.From, which is required, returning the shares and amount it would move.
func (r *NativeTokenGatewayReader) CallWithdrawNative(ctx context.Context, opts *bind.CallOptions, req *WithdrawNativeRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawNative: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callWithdrawNative: %w: opts.From is unset, and the gateway would act for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callWithdrawNative: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWithdrawNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawNative: %w", MapRevertError(err))
	}

	out, err := DecodeWithdrawNative(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callWithdrawNative: %w", err)
	}

	return out, nil
}

// CallBorrowNative simulates borrowNative on req.Contract from opts.From, which is required, returning the shares and amount it would move.
func (r *NativeTokenGatewayReader) CallBorrowNative(ctx context.Context, opts *bind.CallOptions, req *BorrowNativeRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowNative: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callBorrowNative: %w: opts.From is unset, and the gateway would act for the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("aavev4: callBorrowNative: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeBorrowNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowNative: %w", MapRevertError(err))
	}

	out, err := DecodeBorrowNative(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callBorrowNative: %w", err)
	}

	return out, nil
}

// CallRepayNative simulates repayNative on req.Contract from opts.From, which is required, sending req.Amount as value, so opts.Value must be nil.
func (r *NativeTokenGatewayReader) CallRepayNative(ctx context.Context, opts *bind.CallOptions, req *RepayNativeRequest) (*ActionResult, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: callRepayNative: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("aavev4: callRepayNative: %w: opts.From is unset, and the gateway would act for the zero address", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return nil, fmt.Errorf("aavev4: callRepayNative: %w: value must be nil, the call sends req.Amount", bind.ErrInvalidOptions)
	}

	o := *opts
	o.Value = req.Amount

	calldata, err := EncodeRepayNative(req.Spoke, req.ReserveID, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, &o, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayNative: %w", MapRevertError(err))
	}

	out, err := DecodeRepayNative(data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: callRepayNative: %w", err)
	}

	return out, nil
}
