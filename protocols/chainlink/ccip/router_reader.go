package ccip

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IRouterReader = (*RouterReader)(nil)

// IRouterReader reads a CCIP Router 1.2.0, whose getSupportedTokens reverts on 2.0 lanes and is left out.
type IRouterReader interface {
	GetFee(ctx context.Context, opts *bind.CallOptions, req *GetFeeRequest) (*big.Int, error)
	CallCCIPSend(ctx context.Context, opts *bind.CallOptions, req *CCIPSendRequest) (*types.Hash, error)
	IsChainSupported(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (bool, error)
	GetOnRamp(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*types.Address, error)
	GetWrappedNative(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	GetArmProxy(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error)
	GetOffRamps(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) ([]OffRampEntry, error)
	IsOffRamp(ctx context.Context, opts *bind.CallOptions, req *IsOffRampRequest) (bool, error)
	TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error)
}

// RouterReader reads a CCIP Router over a Client.
type RouterReader struct {
	c rpc.Client
}

func NewRouterReader(c rpc.Client) *RouterReader {
	return &RouterReader{
		c: c,
	}
}

// GetFee returns the fee for req.Message in its fee token, wei of native when the fee token is zero.
func (r *RouterReader) GetFee(ctx context.Context, opts *bind.CallOptions, req *GetFeeRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getFee: %w", err)
	}

	calldata, err := EncodeRouterGetFee(req.DestChainSelector, req.Message)
	if err != nil {
		return nil, fmt.Errorf("ccip: getFee: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getFee: %w", MapRevertError(err))
	}

	out, err := DecodeUint256(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getFee: %w", err)
	}

	return out, nil
}

// CallCCIPSend simulates ccipSend from opts.From with req.Fee as value and returns the message id it would emit.
func (r *RouterReader) CallCCIPSend(ctx context.Context, opts *bind.CallOptions, req *CCIPSendRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: callCCIPSend: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("ccip: callCCIPSend: %w: opts.From is unset, and the OnRamp rejects a zero sender", bind.ErrInvalidOptions)
	}
	if opts.Value != nil {
		return nil, fmt.Errorf("ccip: callCCIPSend: %w: value must be nil, the call sends req.Fee", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeCCIPSend(req.DestChainSelector, req.Message)
	if err != nil {
		return nil, fmt.Errorf("ccip: callCCIPSend: %w", err)
	}

	o := opts.Clone()
	o.Value = req.Fee
	data, err := bind.Call(ctx, r.c, o, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: callCCIPSend: %w", MapRevertError(err))
	}

	out, err := DecodeBytes32(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: callCCIPSend: %w", err)
	}

	return out, nil
}

// IsChainSupported reports whether the Router has an OnRamp for req.ChainSelector.
func (r *RouterReader) IsChainSupported(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ccip: isChainSupported: %w", err)
	}

	calldata, err := EncodeIsChainSupported(req.ChainSelector)
	if err != nil {
		return false, fmt.Errorf("ccip: isChainSupported: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ccip: isChainSupported: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("ccip: isChainSupported: %w", err)
	}

	return out, nil
}

// GetOnRamp returns the OnRamp serving req.ChainSelector, the zero address when the lane is unsupported.
func (r *RouterReader) GetOnRamp(ctx context.Context, opts *bind.CallOptions, req *ChainRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getOnRamp: %w", err)
	}

	calldata, err := EncodeGetOnRamp(req.ChainSelector)
	if err != nil {
		return nil, fmt.Errorf("ccip: getOnRamp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("ccip: getOnRamp: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getOnRamp: %w", err)
	}

	return out, nil
}

// GetWrappedNative returns the wrapped native token a native fee is converted to.
func (r *RouterReader) GetWrappedNative(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getWrappedNative: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetWrappedNative())
	if err != nil {
		return nil, fmt.Errorf("ccip: getWrappedNative: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getWrappedNative: %w", err)
	}

	return out, nil
}

// GetArmProxy returns the RMN proxy the Router checks for curses.
func (r *RouterReader) GetArmProxy(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getArmProxy: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetArmProxy())
	if err != nil {
		return nil, fmt.Errorf("ccip: getArmProxy: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getArmProxy: %w", err)
	}

	return out, nil
}

// GetOffRamps returns every (source chain, OffRamp) pair the Router accepts, older OffRamp versions included.
func (r *RouterReader) GetOffRamps(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) ([]OffRampEntry, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("ccip: getOffRamps: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetOffRamps())
	if err != nil {
		return nil, fmt.Errorf("ccip: getOffRamps: %w", MapRevertError(err))
	}

	out, err := DecodeGetOffRamps(data)
	if err != nil {
		return nil, fmt.Errorf("ccip: getOffRamps: %w", err)
	}

	return out, nil
}

// IsOffRamp reports whether req.OffRamp may route messages from req.SourceChainSelector.
func (r *RouterReader) IsOffRamp(ctx context.Context, opts *bind.CallOptions, req *IsOffRampRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("ccip: isOffRamp: %w", err)
	}

	calldata, err := EncodeIsOffRamp(req.SourceChainSelector, req.OffRamp)
	if err != nil {
		return false, fmt.Errorf("ccip: isOffRamp: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("ccip: isOffRamp: %w", MapRevertError(err))
	}

	out, err := DecodeBool(data)
	if err != nil {
		return false, fmt.Errorf("ccip: isOffRamp: %w", err)
	}

	return out, nil
}

// TypeAndVersion returns the Router type and version, such as "Router 1.2.0".
func (r *RouterReader) TypeAndVersion(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeTypeAndVersion())
	if err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", MapRevertError(err))
	}

	out, err := DecodeString(data)
	if err != nil {
		return "", fmt.Errorf("ccip: typeAndVersion: %w", err)
	}

	return out, nil
}
