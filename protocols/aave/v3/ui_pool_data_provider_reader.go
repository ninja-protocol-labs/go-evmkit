package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUiPoolDataProviderReader = (*UiPoolDataProviderReader)(nil)

// IUiPoolDataProviderReader is the read surface of IUiPoolDataProvider.
type IUiPoolDataProviderReader interface {
	GetReservesList(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]*types.Address, error)
	GetReservesData(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) (*UiReservesData, error)
	GetUserReservesData(ctx context.Context, opts *bind.CallOptions, req *UiUserReservesRequest) (*UiUserReservesData, error)
	GetEModes(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]UiEMode, error)
	GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error)
	GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error)
}

// UiPoolDataProviderReader implements IUiPoolDataProviderReader over a Client.
type UiPoolDataProviderReader struct {
	c rpc.Client
}

// NewUiPoolDataProviderReader returns an UiPoolDataProviderReader calling contracts via c.
func NewUiPoolDataProviderReader(c rpc.Client) *UiPoolDataProviderReader {
	return &UiPoolDataProviderReader{
		c: c,
	}
}

// GetReservesList returns the reserves of req.Provider's pool, as the pool's getReservesList.
func (r *UiPoolDataProviderReader) GetReservesList(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesList: %w", err)
	}

	calldata, err := EncodeUiGetReservesList(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesList: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesList: %w", MapRevertError(err))
	}

	out, err := DecodeUiGetReservesList(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesList: %w", err)
	}

	return out, nil
}

// GetReservesData returns every reserve of req.Provider's market with prices and rate parameters in one call.
func (r *UiPoolDataProviderReader) GetReservesData(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) (*UiReservesData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", err)
	}

	calldata, err := EncodeUiGetReservesData(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", MapRevertError(err))
	}

	out, err := DecodeUiGetReservesData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", err)
	}

	return out, nil
}

// GetUserReservesData returns the contract's raw view of req.User across req.Provider's market, which can show 0 debt and wrong flags after a dropped reserve (see UiUserReserveData).
func (r *UiPoolDataProviderReader) GetUserReservesData(ctx context.Context, opts *bind.CallOptions, req *UiUserReservesRequest) (*UiUserReservesData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", err)
	}

	calldata, err := EncodeUiGetUserReservesData(req.Provider, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", MapRevertError(err))
	}

	out, err := DecodeUiGetUserReservesData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", err)
	}

	return out, nil
}

// GetEModes returns req.Provider's eMode categories up to the first three unused ids in a row, so it can miss the user's category, which GetEModeCategoryData reads directly.
func (r *UiPoolDataProviderReader) GetEModes(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]UiEMode, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetEModes: %w", err)
	}

	calldata, err := EncodeUiGetEModes(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetEModes: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetEModes: %w", MapRevertError(err))
	}

	out, err := DecodeUiGetEModes(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetEModes: %w", err)
	}

	return out, nil
}

// GetNetworkBaseTokenPriceInUsdProxyAggregator returns the Chainlink proxy req.Contract reads the native token's USD price from.
func (r *UiPoolDataProviderReader) GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiNetworkBaseTokenPriceInUsdProxyAggregator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUiNetworkBaseTokenPriceInUsdProxyAggregator())
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiNetworkBaseTokenPriceInUsdProxyAggregator: %w", MapRevertError(err))
	}

	out, err := DecodeUiNetworkBaseTokenPriceInUsdProxyAggregator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiNetworkBaseTokenPriceInUsdProxyAggregator: %w", err)
	}

	return out, nil
}

// GetMarketReferenceCurrencyPriceInUsdProxyAggregator returns the Chainlink proxy req.Contract falls back to for the reference currency's USD price.
func (r *UiPoolDataProviderReader) GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator())
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", MapRevertError(err))
	}

	out, err := DecodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", err)
	}

	return out, nil
}
