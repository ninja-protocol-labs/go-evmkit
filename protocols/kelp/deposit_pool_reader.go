package kelp

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IDepositPoolReader = (*DepositPoolReader)(nil)

// IDepositPoolReader is the LRTDepositPool read surface: quotes, limits, where deposits sit, and deposit simulations.
type IDepositPoolReader interface {
	MinAmountToDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositPoolRequest) (*big.Int, error)
	RSETHAmountToMint(ctx context.Context, opts *bind.CallOptions, req *AssetAmountRequest) (*big.Int, error)
	AssetCurrentLimit(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	TotalAssetDeposits(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	AssetDistributionData(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*DistributionData, error)
	ETHDistributionData(ctx context.Context, opts *bind.CallOptions, req *DepositPoolRequest) (*DistributionData, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *DepositPoolRequest) (bool, error)
	CallDepositETH(ctx context.Context, opts *bind.CallOptions, req *DepositETHRequest) error
	CallDepositAsset(ctx context.Context, opts *bind.CallOptions, req *DepositAssetRequest) error
}

// DepositPoolReader implements IDepositPoolReader over a Client.
type DepositPoolReader struct {
	c rpc.Client
}

// NewDepositPoolReader returns a DepositPoolReader calling contracts via c.
func NewDepositPoolReader(c rpc.Client) *DepositPoolReader {
	return &DepositPoolReader{
		c: c,
	}
}

// MinAmountToDeposit returns the smallest deposit in asset wei.
func (r *DepositPoolReader) MinAmountToDeposit(ctx context.Context, opts *bind.CallOptions, req *DepositPoolRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: minAmountToDeposit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeMinAmountToDeposit())
	if err != nil {
		return nil, fmt.Errorf("kelp: minAmountToDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeMinAmountToDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: minAmountToDeposit: %w", err)
	}

	return out, nil
}

// RSETHAmountToMint returns the rsETH a deposit of Amount Asset mints at the oracle prices.
func (r *DepositPoolReader) RSETHAmountToMint(ctx context.Context, opts *bind.CallOptions, req *AssetAmountRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: rsETHAmountToMint: %w", err)
	}

	calldata, err := EncodeRSETHAmountToMint(req.Asset, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETHAmountToMint: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETHAmountToMint: %w", MapRevertError(err))
	}

	out, err := DecodeRSETHAmountToMint(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETHAmountToMint: %w", err)
	}

	return out, nil
}

// AssetCurrentLimit returns how much more of Asset the pool accepts before its deposit limit.
func (r *DepositPoolReader) AssetCurrentLimit(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: assetCurrentLimit: %w", err)
	}

	calldata, err := EncodeAssetCurrentLimit(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetCurrentLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetCurrentLimit: %w", MapRevertError(err))
	}

	out, err := DecodeAssetCurrentLimit(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetCurrentLimit: %w", err)
	}

	return out, nil
}

// TotalAssetDeposits returns the Asset held across the pool, node delegators, EigenLayer and the vaults.
func (r *DepositPoolReader) TotalAssetDeposits(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: totalAssetDeposits: %w", err)
	}

	calldata, err := EncodeTotalAssetDeposits(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: totalAssetDeposits: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: totalAssetDeposits: %w", MapRevertError(err))
	}

	out, err := DecodeTotalAssetDeposits(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: totalAssetDeposits: %w", err)
	}

	return out, nil
}

// AssetDistributionData returns where the deposited Asset sits.
func (r *DepositPoolReader) AssetDistributionData(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*DistributionData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: assetDistributionData: %w", err)
	}

	calldata, err := EncodeAssetDistributionData(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetDistributionData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetDistributionData: %w", MapRevertError(err))
	}

	out, err := DecodeAssetDistributionData(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetDistributionData: %w", err)
	}

	return out, nil
}

// ETHDistributionData returns where the deposited ETH sits.
func (r *DepositPoolReader) ETHDistributionData(ctx context.Context, opts *bind.CallOptions, req *DepositPoolRequest) (*DistributionData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: ethDistributionData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeETHDistributionData())
	if err != nil {
		return nil, fmt.Errorf("kelp: ethDistributionData: %w", MapRevertError(err))
	}

	out, err := DecodeETHDistributionData(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: ethDistributionData: %w", err)
	}

	return out, nil
}

// Paused returns whether the contract is paused.
func (r *DepositPoolReader) Paused(ctx context.Context, opts *bind.CallOptions, req *DepositPoolRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("kelp: paused: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePaused())
	if err != nil {
		return false, fmt.Errorf("kelp: paused: %w", MapRevertError(err))
	}

	out, err := DecodePaused(data)
	if err != nil {
		return false, fmt.Errorf("kelp: paused: %w", err)
	}

	return out, nil
}

// CallDepositETH simulates DepositETH from opts.From with msg.value set to req.Amount, so opts.Value must be nil.
func (r *DepositPoolReader) CallDepositETH(ctx context.Context, opts *bind.CallOptions, req *DepositETHRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kelp: callDepositETH: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kelp: callDepositETH: %w: opts.From is unset, and LRTDepositPool acts for msg.sender", bind.ErrInvalidRequest)
	}

	if opts.Value != nil {
		return fmt.Errorf("kelp: callDepositETH: %w: value must be nil, the request amount is sent", bind.ErrInvalidOptions)
	}

	calldata, err := EncodeDepositETH(req.MinRSETHAmountExpected, req.ReferralID)
	if err != nil {
		return fmt.Errorf("kelp: callDepositETH: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts.Clone().WithValue(req.Amount), req.Contract, calldata); err != nil {
		return fmt.Errorf("kelp: callDepositETH: %w", MapRevertError(err))
	}

	return nil
}

// CallDepositAsset simulates DepositAsset from opts.From and returns nil when it would succeed.
func (r *DepositPoolReader) CallDepositAsset(ctx context.Context, opts *bind.CallOptions, req *DepositAssetRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("kelp: callDepositAsset: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return fmt.Errorf("kelp: callDepositAsset: %w: opts.From is unset, and LRTDepositPool acts for msg.sender", bind.ErrInvalidRequest)
	}

	if !ops.BigIsZero(opts.Value) {
		return fmt.Errorf("kelp: callDepositAsset: %w: value %s sent to a nonpayable function", bind.ErrInvalidRequest, opts.Value)
	}

	calldata, err := EncodeDepositAsset(req.Asset, req.Amount, req.MinRSETHAmountExpected, req.ReferralID)
	if err != nil {
		return fmt.Errorf("kelp: callDepositAsset: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("kelp: callDepositAsset: %w", MapRevertError(err))
	}

	return nil
}
