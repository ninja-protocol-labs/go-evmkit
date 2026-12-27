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

func TestUiPoolDataProviderReadsSendCallAndDecode(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	market := NewUiMarketRequest(ui, provider)
	req := NewUiPoolDataProviderRequest(ui)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	listWord, err := abi.Pack(uiGetReservesListFn.Outputs(), []*types.Address{weth})
	require.NoError(t, err)
	reservesWord, err := abi.Pack(uiGetReservesDataFn.Outputs(), []any{}, []any{big.NewInt(100_000_000), big.NewInt(100_000_000), big.NewInt(350_000_000_000), uint8(8)})
	require.NoError(t, err)
	userWord, err := abi.Pack(uiGetUserReservesDataFn.Outputs(), []any{[]any{weth, big.NewInt(1000), true, big.NewInt(7)}}, uint8(1))
	require.NoError(t, err)
	eModesWord, err := abi.Pack(uiGetEModesFn.Outputs(), []any{[]any{uint8(1), []any{uint16(9300), uint16(9500), uint16(10250), big.NewInt(1), false, "ETH correlated", big.NewInt(1), big.NewInt(0)}}})
	require.NoError(t, err)
	listData, err := EncodeUiGetReservesList(provider)
	require.NoError(t, err)
	reservesData, err := EncodeUiGetReservesData(provider)
	require.NoError(t, err)
	userData, err := EncodeUiGetUserReservesData(provider, user)
	require.NoError(t, err)
	eModesData, err := EncodeUiGetEModes(provider)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(u *UiPoolDataProvider) (any, error)
		want     string
	}{
		{"getReservesList", listData, listWord, func(u *UiPoolDataProvider) (any, error) { return u.GetReservesList(t.Context(), opts, market) }, fmt.Sprint([]types.Address{*weth})},
		{"getReservesData", reservesData, reservesWord, func(u *UiPoolDataProvider) (any, error) { return u.GetReservesData(t.Context(), opts, market) }, "&{[] {100000000 100000000 350000000000 8}}"},
		{"getUserReservesData", userData, userWord, func(u *UiPoolDataProvider) (any, error) {
			return u.GetUserReservesData(t.Context(), opts, NewUiUserReservesRequest(ui, provider, user))
		}, "&{[{" + weth.String() + " 1000 true 7}] 1}"},
		{"getEModes", eModesData, eModesWord, func(u *UiPoolDataProvider) (any, error) {
			modes, err := u.GetEModes(t.Context(), opts, market)
			if err != nil {
				return nil, err
			}
			return fmt.Sprintln(modes[0].ID, modes[0].EMode.LTV, modes[0].EMode.Label, modes[0].EMode.CollateralBitmap.ReserveIDs()), nil
		}, "1 9300 ETH correlated [0]\n"},
		{"networkBaseTokenPriceInUsdProxyAggregator", EncodeUiNetworkBaseTokenPriceInUsdProxyAggregator(), addrWord, func(u *UiPoolDataProvider) (any, error) {
			return u.GetNetworkBaseTokenPriceInUsdProxyAggregator(t.Context(), opts, req)
		}, weth.String()},
		{"marketReferenceCurrencyPriceInUsdProxyAggregator", EncodeUiMarketReferenceCurrencyPriceInUsdProxyAggregator(), addrWord, func(u *UiPoolDataProvider) (any, error) {
			return u.GetMarketReferenceCurrencyPriceInUsdProxyAggregator(t.Context(), opts, req)
		}, weth.String()},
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
				require.Equal(t, ui.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewUiPoolDataProvider(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestUiPoolDataProviderReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")
	u := NewUiPoolDataProviderReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"uiGetReservesList":     func() (any, error) { return u.GetReservesList(ctx, nil, nil) },
		"uiGetReservesData":     func() (any, error) { return u.GetReservesData(ctx, nil, NewUiMarketRequest(ui, nil)) },
		"uiGetUserReservesData": func() (any, error) { return u.GetUserReservesData(ctx, nil, NewUiUserReservesRequest(ui, ui, nil)) },
		"uiGetEModes":           func() (any, error) { return u.GetEModes(ctx, nil, NewUiMarketRequest(nil, ui)) },
		"uiNetworkBaseTokenPriceInUsdProxyAggregator": func() (any, error) {
			return u.GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx, nil, nil)
		},
		"uiMarketReferenceCurrencyPriceInUsdProxyAggregator": func() (any, error) {
			return u.GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx, nil, NewUiPoolDataProviderRequest(nil))
		},
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestUiPoolDataProviderReadsRejectMalformedResult(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(6)
			u := NewUiPoolDataProviderReader(c)
			ctx := t.Context()
			market := NewUiMarketRequest(ui, provider)
			req := NewUiPoolDataProviderRequest(ui)

			for name, call := range map[string]func() (any, error){
				"uiGetReservesList": func() (any, error) { return u.GetReservesList(ctx, nil, market) },
				"uiGetReservesData": func() (any, error) { return u.GetReservesData(ctx, nil, market) },
				"uiGetUserReservesData": func() (any, error) {
					return u.GetUserReservesData(ctx, nil, NewUiUserReservesRequest(ui, provider, provider))
				},
				"uiGetEModes": func() (any, error) { return u.GetEModes(ctx, nil, market) },
				"uiNetworkBaseTokenPriceInUsdProxyAggregator": func() (any, error) {
					return u.GetNetworkBaseTokenPriceInUsdProxyAggregator(ctx, nil, req)
				},
				"uiMarketReferenceCurrencyPriceInUsdProxyAggregator": func() (any, error) {
					return u.GetMarketReferenceCurrencyPriceInUsdProxyAggregator(ctx, nil, req)
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
			}
		})
	}
}

func TestUiPoolDataProviderReadsRejectLegacyLayout(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x97Cf44bF6a9A3D2B4F32b05C480dBEdC018F72A9")
	provider := types.MustNewAddressFromHex("0xB25a5D144626a0D488e52AE717A051a2E9997076")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	legacy, err := abi.Pack(abi.NewTypes(abi.Slice(abi.Tuple(abi.Address, abi.Uint256, abi.Bool, abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256)), abi.Uint8), []any{
		[]any{weth, big.NewInt(1000), true, big.NewInt(0), big.NewInt(0), big.NewInt(0), big.NewInt(0)},
	}, uint8(0))
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = encoding.Hex.EncodePrefixed(legacy)
		return nil
	}).Once()
	got, err := NewUiPoolDataProviderReader(c).GetUserReservesData(t.Context(), nil, NewUiUserReservesRequest(ui, provider, user))
	require.Nil(t, got)
	require.EqualError(t, err, fmt.Sprintf("aavev3: uiGetUserReservesData: aavev3: decodeUiGetUserReservesData: reply of %d bytes is not the canonical V3.8 encoding", len(legacy)))
}

func TestUiPoolDataProviderReadsKeepRevertAndTransportErrors(t *testing.T) {
	ui := types.MustNewAddressFromHex("0x3cB7B00B6C09B71998124196691e8bF2694De863")
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	modes, err := NewUiPoolDataProviderReader(c).GetEModes(t.Context(), nil, NewUiMarketRequest(ui, provider))
	require.Nil(t, modes)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev3: uiGetEModes: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	reserves, err := NewUiPoolDataProviderReader(c).GetReservesData(t.Context(), nil, NewUiMarketRequest(ui, provider))
	require.Nil(t, reserves)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
