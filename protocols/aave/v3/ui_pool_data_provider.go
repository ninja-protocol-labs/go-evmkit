package v3

import (
	"context"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// IUiPoolDataProvider mirrors IUiPoolDataProviderV3's read surface as of V3.8.
type IUiPoolDataProvider interface {
	GetReservesList(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]*types.Address, error)
	GetReservesData(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) (*UiReservesData, error)
	GetUserReservesData(ctx context.Context, opts *bind.CallOptions, req *UiUserReservesRequest) (*UiUserReservesData, error)
	GetEModes(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]UiEMode, error)
	GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error)
	GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error)
}

var _ IUiPoolDataProvider = (*UiPoolDataProvider)(nil)

// UiPoolDataProvider calls a V3.8-layout UiPoolDataProviderV3 over a Client; older deployments fail to decode.
type UiPoolDataProvider struct {
	c rpc.Client
}

// NewUiPoolDataProvider returns a UiPoolDataProvider calling contracts via cli.
func NewUiPoolDataProvider(cli rpc.Client) *UiPoolDataProvider {
	return &UiPoolDataProvider{
		c: cli,
	}
}

// GetReservesList returns the reserves of req.Provider's pool, as the pool's getReservesList.
func (u *UiPoolDataProvider) GetReservesList(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesList: %w", err)
	}

	calldata, err := EncodeUiGetReservesList(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesList: %w", err)
	}

	data, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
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
func (u *UiPoolDataProvider) GetReservesData(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) (*UiReservesData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", err)
	}

	calldata, err := EncodeUiGetReservesData(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", err)
	}

	data, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", MapRevertError(err))
	}

	out, err := DecodeUiGetReservesData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetReservesData: %w", err)
	}

	return out, nil
}

// GetUserReservesData returns req.User's scaled balances and flags across req.Provider's market, plus its eMode category.
func (u *UiPoolDataProvider) GetUserReservesData(ctx context.Context, opts *bind.CallOptions, req *UiUserReservesRequest) (*UiUserReservesData, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", err)
	}

	calldata, err := EncodeUiGetUserReservesData(req.Provider, req.User)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", err)
	}

	data, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", MapRevertError(err))
	}

	out, err := DecodeUiGetUserReservesData(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetUserReservesData: %w", err)
	}

	return out, nil
}

// GetEModes returns req.Provider's configured eMode categories; the scan stops after three unused ids in a row.
func (u *UiPoolDataProvider) GetEModes(ctx context.Context, opts *bind.CallOptions, req *UiMarketRequest) ([]UiEMode, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiGetEModes: %w", err)
	}

	calldata, err := EncodeUiGetEModes(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiGetEModes: %w", err)
	}

	data, err := bind.Call(ctx, u.c, opts, req.Contract, calldata)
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
func (u *UiPoolDataProvider) GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiNetworkBaseTokenPriceInUsdProxyAggregator: %w", err)
	}

	data, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeUiNetworkBaseTokenPriceInUsdProxyAggregator())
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
func (u *UiPoolDataProvider) GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx context.Context, opts *bind.CallOptions, req *UiPoolDataProviderRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("aavev3: uiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", err)
	}

	data, err := bind.Call(ctx, u.c, opts, req.Contract, EncodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator())
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", MapRevertError(err))
	}

	out, err := DecodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator(data)
	if err != nil {
		return nil, fmt.Errorf("aavev3: uiMarketReferenceCurrencyPriceInUsdProxyAggregator: %w", err)
	}

	return out, nil
}
