package kinetiq

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IInstantUnstakePool = (*InstantUnstakePool)(nil)

// IInstantUnstakePool is the InstantUnstakePool read surface: its fee, burn share, buffer and previews.
type IInstantUnstakePool interface {
	InstantUnstakeFeeRate(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakePoolRequest) (*big.Int, error)
	FeeDistributionBurnBps(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakePoolRequest) (*big.Int, error)
	InstantUnstakeBuffer(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakePoolRequest) (*big.Int, error)
	PreviewInstantUnstake(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*InstantUnstakePreview, error)
}

// InstantUnstakePool implements IInstantUnstakePool over a Client.
type InstantUnstakePool struct {
	c rpc.Client
}

// NewInstantUnstakePool returns a InstantUnstakePool calling contracts via c.
func NewInstantUnstakePool(c rpc.Client) *InstantUnstakePool {
	return &InstantUnstakePool{
		c: c,
	}
}

// InstantUnstakeFeeRate returns the instant unstake fee in basis points of the kHYPE amount.
func (r *InstantUnstakePool) InstantUnstakeFeeRate(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakePoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakeFeeRate: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeInstantUnstakeFeeRate())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakeFeeRate: %w", MapRevertError(err))
	}

	out, err := DecodeInstantUnstakeFeeRate(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakeFeeRate: %w", err)
	}

	return out, nil
}

// FeeDistributionBurnBps returns the basis points of the fee that are burned, the rest going to the treasury.
func (r *InstantUnstakePool) FeeDistributionBurnBps(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakePoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: feeDistributionBurnBps: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeFeeDistributionBurnBps())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: feeDistributionBurnBps: %w", MapRevertError(err))
	}

	out, err := DecodeFeeDistributionBurnBps(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: feeDistributionBurnBps: %w", err)
	}

	return out, nil
}

// InstantUnstakeBuffer returns the HYPE available to pay instant unstakes.
func (r *InstantUnstakePool) InstantUnstakeBuffer(ctx context.Context, opts *bind.CallOptions, req *InstantUnstakePoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakeBuffer: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeInstantUnstakeBuffer())
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakeBuffer: %w", MapRevertError(err))
	}

	out, err := DecodeInstantUnstakeBuffer(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: instantUnstakeBuffer: %w", err)
	}

	return out, nil
}

// PreviewInstantUnstake returns what an instant unstake of Amount kHYPE pays and whether the buffer covers it.
func (r *InstantUnstakePool) PreviewInstantUnstake(ctx context.Context, opts *bind.CallOptions, req *AmountRequest) (*InstantUnstakePreview, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kinetiq: previewInstantUnstake: %w", err)
	}

	calldata, err := EncodePreviewInstantUnstake(req.Amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: previewInstantUnstake: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: previewInstantUnstake: %w", MapRevertError(err))
	}

	out, err := DecodePreviewInstantUnstake(data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: previewInstantUnstake: %w", err)
	}

	return out, nil
}
