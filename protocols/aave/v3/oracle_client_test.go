package v3

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestOracleReadsSendCallAndDecode(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x2Da88497588bf89281816106C7259e31AF45a663")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	usdc := types.MustNewAddressFromHex("0x036CbD53842c5426634e7929541eC2318f3dCF7e")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	req := NewOracleRequest(oracle)
	asset := NewOracleAssetRequest(oracle, weth)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(350_000_000_000))
	require.NoError(t, err)
	listWord, err := abi.Pack(getAssetsPricesFn.Outputs, []*big.Int{big.NewInt(350_000_000_000), big.NewInt(99_990_000)})
	require.NoError(t, err)
	priceData, err := EncodeGetAssetPrice(weth)
	require.NoError(t, err)
	sourceData, err := EncodeGetSourceOfAsset(weth)
	require.NoError(t, err)
	pricesData, err := EncodeGetAssetsPrices([]*types.Address{weth, usdc})
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(o *Oracle) (any, error)
		want     string
	}{
		{"addressesProvider", EncodeAddressesProvider(), addrWord, func(o *Oracle) (any, error) { return o.GetAddressesProvider(t.Context(), opts, req) }, weth.String()},
		{"baseCurrency", EncodeBaseCurrency(), addrWord, func(o *Oracle) (any, error) { return o.GetBaseCurrency(t.Context(), opts, req) }, weth.String()},
		{"baseCurrencyUnit", EncodeBaseCurrencyUnit(), intWord, func(o *Oracle) (any, error) { return o.GetBaseCurrencyUnit(t.Context(), opts, req) }, "350000000000"},
		{"getAssetPrice", priceData, intWord, func(o *Oracle) (any, error) { return o.GetAssetPrice(t.Context(), opts, asset) }, "350000000000"},
		{"getSourceOfAsset", sourceData, addrWord, func(o *Oracle) (any, error) { return o.GetSourceOfAsset(t.Context(), opts, asset) }, weth.String()},
		{"getFallbackOracle", EncodeGetFallbackOracle(), addrWord, func(o *Oracle) (any, error) { return o.GetFallbackOracle(t.Context(), opts, req) }, weth.String()},
		{"getAssetsPrices", pricesData, listWord, func(o *Oracle) (any, error) {
			return o.GetAssetsPrices(t.Context(), opts, NewGetAssetsPricesRequest(oracle, []*types.Address{weth, usdc}))
		}, "[350000000000 99990000]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, oracle.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewOracle(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestOracleGetAssetsPricesRequiresOnePricePerAsset(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x2Da88497588bf89281816106C7259e31AF45a663")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	for _, tc := range []struct {
		name   string
		prices []*big.Int
		assets []*types.Address
		want   string
	}{
		{"fewer", []*big.Int{big.NewInt(1)}, []*types.Address{weth, weth}, "1 prices for 2 assets"},
		{"more", []*big.Int{big.NewInt(1), big.NewInt(2)}, []*types.Address{weth}, "2 prices for 1 assets"},
		{"none for one", []*big.Int{}, []*types.Address{weth}, "0 prices for 1 assets"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := abi.Pack(getAssetsPricesFn.Outputs, tc.prices)
			require.NoError(t, err)
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(result)
				return nil
			}).Once()

			got, err := NewAaveOracleReader(c).GetAssetsPrices(t.Context(), nil, NewGetAssetsPricesRequest(oracle, tc.assets))
			require.Nil(t, got)
			require.ErrorIs(t, err, rpc.ErrInvalidResponse)
			require.ErrorContains(t, err, "aavev3: getAssetsPrices: "+"rpc: invalid response: "+tc.want)
		})
	}
}

func TestOracleReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x2Da88497588bf89281816106C7259e31AF45a663")
	o := NewAaveOracleReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"addressesProvider": func() (any, error) { return o.GetAddressesProvider(ctx, nil, nil) },
		"baseCurrency":      func() (any, error) { return o.GetBaseCurrency(ctx, nil, NewOracleRequest(nil)) },
		"baseCurrencyUnit":  func() (any, error) { return o.GetBaseCurrencyUnit(ctx, nil, nil) },
		"getAssetPrice":     func() (any, error) { return o.GetAssetPrice(ctx, nil, NewOracleAssetRequest(oracle, nil)) },
		"getSourceOfAsset":  func() (any, error) { return o.GetSourceOfAsset(ctx, nil, NewOracleAssetRequest(nil, oracle)) },
		"getFallbackOracle": func() (any, error) { return o.GetFallbackOracle(ctx, nil, nil) },
		"getAssetsPrices": func() (any, error) {
			return o.GetAssetsPrices(ctx, nil, NewGetAssetsPricesRequest(oracle, []*types.Address{nil}))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestOracleReadsRejectMalformedResult(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x2Da88497588bf89281816106C7259e31AF45a663")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(7)
			o := NewAaveOracleReader(c)
			ctx := t.Context()
			req := NewOracleRequest(oracle)
			asset := NewOracleAssetRequest(oracle, weth)

			for name, call := range map[string]func() (any, error){
				"addressesProvider": func() (any, error) { return o.GetAddressesProvider(ctx, nil, req) },
				"baseCurrency":      func() (any, error) { return o.GetBaseCurrency(ctx, nil, req) },
				"baseCurrencyUnit":  func() (any, error) { return o.GetBaseCurrencyUnit(ctx, nil, req) },
				"getAssetPrice":     func() (any, error) { return o.GetAssetPrice(ctx, nil, asset) },
				"getSourceOfAsset":  func() (any, error) { return o.GetSourceOfAsset(ctx, nil, asset) },
				"getFallbackOracle": func() (any, error) { return o.GetFallbackOracle(ctx, nil, req) },
				"getAssetsPrices": func() (any, error) {
					return o.GetAssetsPrices(ctx, nil, NewGetAssetsPricesRequest(oracle, []*types.Address{weth}))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
			}
		})
	}
}

func TestOracleReadsKeepRevertAndTransportErrors(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0x2Da88497588bf89281816106C7259e31AF45a663")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	price, err := NewAaveOracleReader(c).GetAssetPrice(t.Context(), nil, NewOracleAssetRequest(oracle, weth))
	require.Nil(t, price)
	require.ErrorIs(t, err, ErrUnknown)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev3: getAssetPrice: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	prices, err := NewAaveOracleReader(c).GetAssetsPrices(t.Context(), nil, NewGetAssetsPricesRequest(oracle, []*types.Address{weth}))
	require.Nil(t, prices)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
