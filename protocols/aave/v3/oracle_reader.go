package v3

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IAaveOracleReader = (*AaveOracleReader)(nil)

// IAaveOracleReader is the read surface of IAaveOracle.
type IAaveOracleReader interface {
	GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error)
	GetBaseCurrency(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error)
	GetBaseCurrencyUnit(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error)
	GetAssetPrice(ctx context.Context, opts *bind.CallOptions, req *OracleAssetRequest) (*big.Int, error)
	GetSourceOfAsset(ctx context.Context, opts *bind.CallOptions, req *OracleAssetRequest) (*types.Address, error)
	GetAssetsPrices(ctx context.Context, opts *bind.CallOptions, req *GetAssetsPricesRequest) ([]*big.Int, error)
	GetFallbackOracle(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error)
}

// AaveOracleReader implements IAaveOracleReader over a Client.
type AaveOracleReader struct {
	c rpc.Client
}

// NewAaveOracleReader returns an AaveOracleReader calling contracts via c.
func NewAaveOracleReader(c rpc.Client) *AaveOracleReader {
	return &AaveOracleReader{
		c: c,
	}
}

// GetAddressesProvider returns the PoolAddressesProvider req.Contract serves.
func (r *AaveOracleReader) GetAddressesProvider(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeAddressesProvider())
	if err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", MapRevertError(err))
	}

	out, err := DecodeAddressesProvider(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: addressesProvider: %w", err)
	}

	return out, nil
}

// GetBaseCurrency returns the currency req.Contract prices in: the zero address for USD.
func (r *AaveOracleReader) GetBaseCurrency(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: baseCurrency: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBaseCurrency())
	if err != nil {
		return nil, fmt.Errorf("aavev3: baseCurrency: %w", MapRevertError(err))
	}

	out, err := DecodeBaseCurrency(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: baseCurrency: %w", err)
	}

	return out, nil
}

// GetBaseCurrencyUnit returns one unit of the base currency in price units, 1e8 for USD.
func (r *AaveOracleReader) GetBaseCurrencyUnit(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: baseCurrencyUnit: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeBaseCurrencyUnit())
	if err != nil {
		return nil, fmt.Errorf("aavev3: baseCurrencyUnit: %w", MapRevertError(err))
	}

	out, err := DecodeBaseCurrencyUnit(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: baseCurrencyUnit: %w", err)
	}

	return out, nil
}

// GetAssetPrice returns req.Asset's price in base currency units, from the fallback oracle when no source is set or it answers 0 or less.
// The base currency itself prices at BASE_CURRENCY_UNIT.
func (r *AaveOracleReader) GetAssetPrice(ctx context.Context, opts *bind.CallOptions, req *OracleAssetRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getAssetPrice: %w", err)
	}

	calldata, err := EncodeGetAssetPrice(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAssetPrice: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAssetPrice: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetPrice(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAssetPrice: %w", err)
	}

	return out, nil
}

// GetSourceOfAsset returns the source configured for req.Asset (zero when none), not the one a price came from: GetAssetPrice falls back when it answers 0 or less.
func (r *AaveOracleReader) GetSourceOfAsset(ctx context.Context, opts *bind.CallOptions, req *OracleAssetRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getSourceOfAsset: %w", err)
	}

	calldata, err := EncodeGetSourceOfAsset(req.Asset)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getSourceOfAsset: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getSourceOfAsset: %w", MapRevertError(err))
	}

	out, err := DecodeGetSourceOfAsset(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getSourceOfAsset: %w", err)
	}

	return out, nil
}

// GetAssetsPrices returns req.Assets' prices in order, failing unless the oracle answers one price per asset.
func (r *AaveOracleReader) GetAssetsPrices(ctx context.Context, opts *bind.CallOptions, req *GetAssetsPricesRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getAssetsPrices: %w", err)
	}

	calldata, err := EncodeGetAssetsPrices(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAssetsPrices: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAssetsPrices: %w", MapRevertError(err))
	}

	out, err := DecodeGetAssetsPrices(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getAssetsPrices: %w", err)
	}
	if len(out) != len(req.Assets) {
		return nil, fmt.Errorf("aavev3: getAssetsPrices: %w: %d prices for %d assets", rpc.ErrInvalidResponse, len(out), len(req.Assets))
	}

	return out, nil
}

// GetFallbackOracle returns the oracle req.Contract falls back to, the zero address when none is set.
func (r *AaveOracleReader) GetFallbackOracle(ctx context.Context, opts *bind.CallOptions, req *OracleRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: getFallbackOracle: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetFallbackOracle())
	if err != nil {
		return nil, fmt.Errorf("aavev3: getFallbackOracle: %w", MapRevertError(err))
	}

	out, err := DecodeGetFallbackOracle(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: getFallbackOracle: %w", err)
	}

	return out, nil
}
