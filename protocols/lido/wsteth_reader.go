package lido

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IWstETHReader = (*WstETHReader)(nil)

// IWstETHReader is the read surface of IWstETH.
type IWstETHReader interface {
	GetWstETHByStETH(ctx context.Context, opts *bind.CallOptions, req *WrapRequest) (*big.Int, error)
	GetStETHByWstETH(ctx context.Context, opts *bind.CallOptions, req *UnwrapRequest) (*big.Int, error)
	StEthPerToken(ctx context.Context, opts *bind.CallOptions, req *WstETHRequest) (*big.Int, error)
	TokensPerStEth(ctx context.Context, opts *bind.CallOptions, req *WstETHRequest) (*big.Int, error)
	StETH(ctx context.Context, opts *bind.CallOptions, req *WstETHRequest) (*types.Address, error)
	CallWrap(ctx context.Context, opts *bind.CallOptions, req *WrapRequest) (*big.Int, error)
	CallUnwrap(ctx context.Context, opts *bind.CallOptions, req *UnwrapRequest) (*big.Int, error)
}

// WstETHReader implements IWstETHReader over a Client.
type WstETHReader struct {
	c rpc.Client
}

// NewWstETHReader returns a WstETHReader calling contracts via c.
func NewWstETHReader(c rpc.Client) *WstETHReader {
	return &WstETHReader{
		c: c,
	}
}

// GetWstETHByStETH returns the wstETH that wrapping req.Amount stETH gives, rounded down.
func (r *WstETHReader) GetWstETHByStETH(ctx context.Context, opts *bind.CallOptions, req *WrapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getWstETHByStETH: %w", err)
	}

	calldata, err := EncodeGetWstETHByStETH(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("lido: getWstETHByStETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getWstETHByStETH: %w", MapRevertError(err))
	}

	out, err := DecodeGetWstETHByStETH(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getWstETHByStETH: %w", err)
	}

	return out, nil
}

// GetStETHByWstETH returns the stETH that unwrapping req.Amount wstETH gives, rounded down.
func (r *WstETHReader) GetStETHByWstETH(ctx context.Context, opts *bind.CallOptions, req *UnwrapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: getStETHByWstETH: %w", err)
	}

	calldata, err := EncodeGetStETHByWstETH(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("lido: getStETHByWstETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: getStETHByWstETH: %w", MapRevertError(err))
	}

	out, err := DecodeGetStETHByWstETH(data)
	if err != nil {
		return nil, fmt.Errorf("lido: getStETHByWstETH: %w", err)
	}

	return out, nil
}

// StEthPerToken returns the stETH one wstETH (1e18) is worth.
func (r *WstETHReader) StEthPerToken(ctx context.Context, opts *bind.CallOptions, req *WstETHRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: stEthPerToken: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStEthPerToken())
	if err != nil {
		return nil, fmt.Errorf("lido: stEthPerToken: %w", MapRevertError(err))
	}

	out, err := DecodeStEthPerToken(data)
	if err != nil {
		return nil, fmt.Errorf("lido: stEthPerToken: %w", err)
	}

	return out, nil
}

// TokensPerStEth returns the wstETH one stETH (1e18) is worth.
func (r *WstETHReader) TokensPerStEth(ctx context.Context, opts *bind.CallOptions, req *WstETHRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: tokensPerStEth: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTokensPerStEth())
	if err != nil {
		return nil, fmt.Errorf("lido: tokensPerStEth: %w", MapRevertError(err))
	}

	out, err := DecodeTokensPerStEth(data)
	if err != nil {
		return nil, fmt.Errorf("lido: tokensPerStEth: %w", err)
	}

	return out, nil
}

// StETH returns the stETH token the WstETH at req.Contract wraps.
func (r *WstETHReader) StETH(ctx context.Context, opts *bind.CallOptions, req *WstETHRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: stETH: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeStETH())
	if err != nil {
		return nil, fmt.Errorf("lido: stETH: %w", MapRevertError(err))
	}

	out, err := DecodeStETH(data)
	if err != nil {
		return nil, fmt.Errorf("lido: stETH: %w", err)
	}

	return out, nil
}

// CallWrap simulates Wrap and returns the wstETH it would mint.
func (r *WstETHReader) CallWrap(ctx context.Context, opts *bind.CallOptions, req *WrapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: wrap: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: wrap: %w: opts.From is unset, and wstETH would pull the stETH from the zero address", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: wrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeWrap(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("lido: wrap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: wrap: %w", MapRevertError(err))
	}

	out, err := DecodeWrap(data)
	if err != nil {
		return nil, fmt.Errorf("lido: wrap: %w", err)
	}

	return out, nil
}

// CallUnwrap simulates Unwrap and returns the stETH it would release.
func (r *WstETHReader) CallUnwrap(ctx context.Context, opts *bind.CallOptions, req *UnwrapRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("lido: unwrap: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("lido: unwrap: %w: opts.From is unset, and wstETH would burn the zero address's wstETH", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return nil, fmt.Errorf("lido: unwrap: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeUnwrap(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("lido: unwrap: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("lido: unwrap: %w", MapRevertError(err))
	}

	out, err := DecodeUnwrap(data)
	if err != nil {
		return nil, fmt.Errorf("lido: unwrap: %w", err)
	}

	return out, nil
}
