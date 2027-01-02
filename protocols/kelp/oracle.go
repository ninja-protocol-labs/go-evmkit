package kelp

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IOracle = (*Oracle)(nil)

// IOracle is the LRTOracle read surface: the rsETH price, its bounds and the asset prices.
type IOracle interface {
	RSETHPrice(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error)
	HighestRSETHPrice(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error)
	PricePercentageLimit(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error)
	AssetPrice(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error)
	AssetPriceOracle(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error)
	Paused(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (bool, error)
}

// Oracle implements IOracle over a Client.
type Oracle struct {
	c rpc.Client
}

// NewOracle returns a Oracle calling contracts via c.
func NewOracle(c rpc.Client) *Oracle {
	return &Oracle{
		c: c,
	}
}

// RSETHPrice returns the ETH value of 1e18 rsETH as last updated.
func (r *Oracle) RSETHPrice(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: rsETHPrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeRSETHPrice())
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETHPrice: %w", MapRevertError(err))
	}

	out, err := DecodeRSETHPrice(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: rsETHPrice: %w", err)
	}

	return out, nil
}

// HighestRSETHPrice returns the highest rsETH price recorded.
func (r *Oracle) HighestRSETHPrice(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: highestRSETHPrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeHighestRSETHPrice())
	if err != nil {
		return nil, fmt.Errorf("kelp: highestRSETHPrice: %w", MapRevertError(err))
	}

	out, err := DecodeHighestRSETHPrice(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: highestRSETHPrice: %w", err)
	}

	return out, nil
}

// PricePercentageLimit returns how far one price update may move the rsETH price.
func (r *Oracle) PricePercentageLimit(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: pricePercentageLimit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodePricePercentageLimit())
	if err != nil {
		return nil, fmt.Errorf("kelp: pricePercentageLimit: %w", MapRevertError(err))
	}

	out, err := DecodePricePercentageLimit(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: pricePercentageLimit: %w", err)
	}

	return out, nil
}

// AssetPrice returns the ETH value of 1e18 Asset, 1e18 for ETH.
func (r *Oracle) AssetPrice(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: assetPrice: %w", err)
	}

	calldata, err := EncodeAssetPrice(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetPrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetPrice: %w", MapRevertError(err))
	}

	out, err := DecodeAssetPrice(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetPrice: %w", err)
	}

	return out, nil
}

// AssetPriceOracle returns the price feed behind Asset.
func (r *Oracle) AssetPriceOracle(ctx context.Context, opts *bind.CallOptions, req *AssetRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("kelp: assetPriceOracle: %w", err)
	}

	calldata, err := EncodeAssetPriceOracle(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetPriceOracle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetPriceOracle: %w", MapRevertError(err))
	}

	out, err := DecodeAssetPriceOracle(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: assetPriceOracle: %w", err)
	}

	return out, nil
}

// Paused returns whether the oracle is paused.
func (r *Oracle) Paused(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (bool, error) {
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
