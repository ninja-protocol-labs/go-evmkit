package etherfi

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWeETHReader = (*WeETHReader)(nil)

// IWeETHReader is the read surface of IWeETH.
type IWeETHReader interface {
	GetRate(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error)
	GetEETHByWeETH(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	GetWeETHByEETH(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error)
	LiquidityPool(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error)
	EETH(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error)
	CallWrap(ctx context.Context, opts *bind.CallOptions, req *WrapRequest) (*big.Int, error)
	CallWrapWithPermit(ctx context.Context, opts *bind.CallOptions, req *WrapWithPermitRequest) (*big.Int, error)
	CallUnwrap(ctx context.Context, opts *bind.CallOptions, req *UnwrapRequest) (*big.Int, error)
}

// WeETHReader implements IWeETHReader over a Client.
type WeETHReader struct {
	c rpc.Client
}

// NewWeETHReader returns a WeETHReader calling contracts via c.
func NewWeETHReader(c rpc.Client) *WeETHReader {
	return &WeETHReader{
		c: c,
	}
}

// GetRate returns the eETH, in wei, that 1e18 weETH unwraps to.
func (r *WeETHReader) GetRate(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetRate())
	if err != nil {
		return nil, fmt.Errorf("etherfi: getRate: %w", MapRevertError(err))
	}

	out, err := DecodeGetRate(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getRate: %w", err)
	}

	return out, nil
}

// GetEETHByWeETH returns the eETH Unwrap would return for req.Amount weETH.
func (r *WeETHReader) GetEETHByWeETH(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getEETHByWeETH: %w", err)
	}

	calldata, err := EncodeGetEETHByWeETH(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getEETHByWeETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getEETHByWeETH: %w", MapRevertError(err))
	}

	out, err := DecodeGetEETHByWeETH(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getEETHByWeETH: %w", err)
	}

	return out, nil
}

// GetWeETHByEETH returns the weETH Wrap would mint for req.Amount eETH.
func (r *WeETHReader) GetWeETHByEETH(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: getWeETHByEETH: %w", err)
	}

	calldata, err := EncodeGetWeETHByEETH(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getWeETHByEETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getWeETHByEETH: %w", MapRevertError(err))
	}

	out, err := DecodeGetWeETHByEETH(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: getWeETHByEETH: %w", err)
	}

	return out, nil
}

// LiquidityPool returns the LiquidityPool that prices weETH.
func (r *WeETHReader) LiquidityPool(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: liquidityPool: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeLiquidityPool())
	if err != nil {
		return nil, fmt.Errorf("etherfi: liquidityPool: %w", MapRevertError(err))
	}

	out, err := DecodeLiquidityPool(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: liquidityPool: %w", err)
	}

	return out, nil
}

// EETH returns the eETH token weETH wraps.
func (r *WeETHReader) EETH(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: eETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeEETH())
	if err != nil {
		return nil, fmt.Errorf("etherfi: eETH: %w", MapRevertError(err))
	}

	out, err := DecodeEETH(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: eETH: %w", err)
	}

	return out, nil
}

// Paused reports whether weETH is paused, which blocks wrap, unwrap and transfers.
func (r *WeETHReader) Paused(ctx context.Context, opts *bind.CallOptions, req *EtherFiRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("etherfi: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("etherfi: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("etherfi: paused: %w", err)
	}

	return out, nil
}

// CallWrap simulates Wrap from opts.From, which must have approved weETH for req.EETHAmount eETH, and returns the weETH it would mint.
func (r *WeETHReader) CallWrap(ctx context.Context, opts *bind.CallOptions, req *WrapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: callWrap: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("etherfi: callWrap: %w: opts.From is unset, and weETH would pull the zero address's eETH", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: callWrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWrap(req.EETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callWrap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callWrap: %w", MapRevertError(err))
	}

	out, err := DecodeWrap(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callWrap: %w", err)
	}

	return out, nil
}

// CallWrapWithPermit simulates WrapWithPermit from opts.From and returns the weETH it would mint.
func (r *WeETHReader) CallWrapWithPermit(ctx context.Context, opts *bind.CallOptions, req *WrapWithPermitRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: callWrapWithPermit: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("etherfi: callWrapWithPermit: %w: opts.From is unset, and weETH would pull the zero address's eETH", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: callWrapWithPermit: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWrapWithPermit(req.EETHAmount, req.Permit)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callWrapWithPermit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callWrapWithPermit: %w", MapRevertError(err))
	}

	out, err := DecodeWrap(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callWrapWithPermit: %w", err)
	}

	return out, nil
}

// CallUnwrap simulates Unwrap from opts.From and returns the eETH it would return.
func (r *WeETHReader) CallUnwrap(ctx context.Context, opts *bind.CallOptions, req *UnwrapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("etherfi: callUnwrap: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("etherfi: callUnwrap: %w: opts.From is unset, and weETH would burn the zero address's balance", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("etherfi: callUnwrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnwrap(req.WeETHAmount)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callUnwrap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callUnwrap: %w", MapRevertError(err))
	}

	out, err := DecodeUnwrap(data)
	if err != nil {
		return nil, fmt.Errorf("etherfi: callUnwrap: %w", err)
	}

	return out, nil
}
