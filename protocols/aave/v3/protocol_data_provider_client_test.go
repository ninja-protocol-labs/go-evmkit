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

func TestProtocolDataProviderReadsSendCallAndDecode(t *testing.T) {
	dp := types.MustNewAddressFromHex("0xBc9f5b7E248451CdD7cA54e717a2BFe1F32b566b")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	none := NewDataProviderRequest(dp)
	asset := NewDataProviderAssetRequest(dp, weth)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	boolWord, err := abi.Pack(abi.NewTypes(abi.Bool), true)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(77))
	require.NoError(t, err)
	tokensWord, err := abi.Pack(dpGetAllReservesTokensFn.Outputs(), []any{[]any{"WETH", weth}})
	require.NoError(t, err)
	confWord, err := abi.Pack(dpGetReserveConfigurationDataFn.Outputs(), big.NewInt(18), big.NewInt(8000), big.NewInt(8250), big.NewInt(10500), big.NewInt(1500), true, true, false, true, false)
	require.NoError(t, err)
	capsWord, err := abi.Pack(dpGetReserveCapsFn.Outputs(), big.NewInt(1), big.NewInt(2))
	require.NoError(t, err)
	reserveWord, err := abi.Pack(dpGetReserveDataFn.Outputs(), big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(0), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(0), big.NewInt(0), big.NewInt(6), big.NewInt(7), big.NewInt(8))
	require.NoError(t, err)
	userWord, err := abi.Pack(dpGetUserReserveDataFn.Outputs(), big.NewInt(10), big.NewInt(0), big.NewInt(20), big.NewInt(0), big.NewInt(19), big.NewInt(0), big.NewInt(4), big.NewInt(0), true)
	require.NoError(t, err)
	tokenAddrsWord, err := abi.Pack(dpGetReserveTokensAddressesFn.Outputs(), weth, types.ZeroAddress(), user)
	require.NoError(t, err)

	assetCall, err := EncodeGetPaused(weth)
	require.NoError(t, err)
	assetArg := assetCall[4:]
	userCall, err := EncodeGetUserReserveData(weth, user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		selector string
		withArg  bool
		result   []byte
		call     func(d *ProtocolDataProvider) (any, error)
		want     string
	}{
		{"getAddressesProvider", "0x0542975c", false, addrWord, func(d *ProtocolDataProvider) (any, error) { return d.GetAddressesProvider(t.Context(), opts, none) }, weth.String()},
		{"getPool", "0x7535d246", false, addrWord, func(d *ProtocolDataProvider) (any, error) { return d.GetPool(t.Context(), opts, none) }, weth.String()},
		{"getAllReservesTokens", "0xb316ff89", false, tokensWord, func(d *ProtocolDataProvider) (any, error) {
			got, err := d.GetAllReservesTokens(t.Context(), opts, none)
			if err != nil {
				return nil, err
			}
			return fmt.Sprintf("%d %s %s", len(got), got[0].Symbol, got[0].TokenAddress), nil
		}, "1 WETH " + weth.String()},
		{"getAllATokens", "0xf561ae41", false, tokensWord, func(d *ProtocolDataProvider) (any, error) {
			got, err := d.GetAllATokens(t.Context(), opts, none)
			if err != nil {
				return nil, err
			}
			return fmt.Sprintf("%d %s %s", len(got), got[0].Symbol, got[0].TokenAddress), nil
		}, "1 WETH " + weth.String()},
		{"getDebtCeilingDecimals", "0x69b169e1", false, intWord, func(d *ProtocolDataProvider) (any, error) { return d.GetDebtCeilingDecimals(t.Context(), opts, none) }, "77"},
		{"getReserveConfigurationData", "0x3e150141", true, confWord, func(d *ProtocolDataProvider) (any, error) {
			return d.GetReserveConfigurationData(t.Context(), opts, asset)
		}, fmt.Sprint(NewReserveConfigurationData(big.NewInt(18), big.NewInt(8000), big.NewInt(8250), big.NewInt(10500), big.NewInt(1500), true, true, false, true, false))},
		{"getReserveCaps", "0x46fbe558", true, capsWord, func(d *ProtocolDataProvider) (any, error) { return d.GetReserveCaps(t.Context(), opts, asset) }, fmt.Sprint(NewReserveCaps(big.NewInt(1), big.NewInt(2)))},
		{"getPaused", "0xb55d9904", true, boolWord, func(d *ProtocolDataProvider) (any, error) { return d.GetPaused(t.Context(), opts, asset) }, "true"},
		{"getSiloedBorrowing", "0xfcf40a62", true, boolWord, func(d *ProtocolDataProvider) (any, error) { return d.GetSiloedBorrowing(t.Context(), opts, asset) }, "true"},
		{"getLiquidationProtocolFee", "0x3cb8a622", true, intWord, func(d *ProtocolDataProvider) (any, error) {
			return d.GetLiquidationProtocolFee(t.Context(), opts, asset)
		}, "77"},
		{"getUnbackedMintCap", "0x7ba1ae36", true, intWord, func(d *ProtocolDataProvider) (any, error) { return d.GetUnbackedMintCap(t.Context(), opts, asset) }, "77"},
		{"getDebtCeiling", "0x3c798109", true, intWord, func(d *ProtocolDataProvider) (any, error) { return d.GetDebtCeiling(t.Context(), opts, asset) }, "77"},
		{"getReserveData", "0x35ea6a75", true, reserveWord, func(d *ProtocolDataProvider) (any, error) { return d.GetReserveData(t.Context(), opts, asset) }, fmt.Sprint(NewProtocolReserveData(big.NewInt(0), big.NewInt(1), big.NewInt(2), big.NewInt(0), big.NewInt(3), big.NewInt(4), big.NewInt(5), big.NewInt(0), big.NewInt(0), big.NewInt(6), big.NewInt(7), 8))},
		{"getATokenTotalSupply", "0x51460e25", true, intWord, func(d *ProtocolDataProvider) (any, error) { return d.GetATokenTotalSupply(t.Context(), opts, asset) }, "77"},
		{"getTotalDebt", "0x4d44ac4f", true, intWord, func(d *ProtocolDataProvider) (any, error) { return d.GetTotalDebt(t.Context(), opts, asset) }, "77"},
		{"getReserveTokensAddresses", "0xd2493b6c", true, tokenAddrsWord, func(d *ProtocolDataProvider) (any, error) {
			return d.GetReserveTokensAddresses(t.Context(), opts, asset)
		}, fmt.Sprint(NewReserveTokensAddresses(weth, types.ZeroAddress(), user))},
		{"getInterestRateStrategyAddress", "0x6744362a", true, addrWord, func(d *ProtocolDataProvider) (any, error) {
			return d.GetInterestRateStrategyAddress(t.Context(), opts, asset)
		}, weth.String()},
		{"getFlashLoanEnabled", "0xd7ed3ef4", true, boolWord, func(d *ProtocolDataProvider) (any, error) { return d.GetFlashLoanEnabled(t.Context(), opts, asset) }, "true"},
		{"getIsVirtualAccActive", "0xf7e14307", true, boolWord, func(d *ProtocolDataProvider) (any, error) { return d.GetIsVirtualAccActive(t.Context(), opts, asset) }, "true"},
		{"getVirtualUnderlyingBalance", "0x6fb07f96", true, intWord, func(d *ProtocolDataProvider) (any, error) {
			return d.GetVirtualUnderlyingBalance(t.Context(), opts, asset)
		}, "77"},
		{"getReserveDeficit", "0xc952485d", true, intWord, func(d *ProtocolDataProvider) (any, error) { return d.GetReserveDeficit(t.Context(), opts, asset) }, "77"},
		{"getUserReserveData", "", false, userWord, func(d *ProtocolDataProvider) (any, error) {
			return d.GetUserReserveData(t.Context(), opts, NewGetUserReserveDataRequest(dp, weth, user))
		}, fmt.Sprint(NewUserReserveData(big.NewInt(10), big.NewInt(0), big.NewInt(20), big.NewInt(0), big.NewInt(19), big.NewInt(0), big.NewInt(4), 0, true))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.selector
			if tc.withArg {
				want += encoding.Hex.Encode(assetArg)
			}
			if tc.selector == "" {
				want = encoding.Hex.EncodePrefixed(userCall)
			}
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params, ok := e.Params.([]any)
				require.True(t, ok)
				require.Len(t, params, 2)
				call, ok := params[0].(*rpc.CallArgs)
				require.True(t, ok)
				require.Equal(t, dp.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, want, call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewProtocolDataProvider(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestProtocolDataProviderReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	dp := types.MustNewAddressFromHex("0xBc9f5b7E248451CdD7cA54e717a2BFe1F32b566b")
	d := NewProtocolDataProviderReader(mocks.NewClient(t))
	ctx := t.Context()

	_, err := d.GetPool(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "aavev3: getPool: ")
	_, err = d.GetAllReservesTokens(ctx, nil, NewDataProviderRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = d.GetReserveData(ctx, nil, NewDataProviderAssetRequest(dp, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "aavev3: getReserveData: invalid request: asset is nil")
	_, err = d.GetPaused(ctx, nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	_, err = d.GetUserReserveData(ctx, nil, NewGetUserReserveDataRequest(dp, dp, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "aavev3: getUserReserveData: invalid request: user is nil")
}

func TestProtocolDataProviderReadsRejectMalformedResult(t *testing.T) {
	dp := types.MustNewAddressFromHex("0xBc9f5b7E248451CdD7cA54e717a2BFe1F32b566b")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(22)
			d := NewProtocolDataProviderReader(c)
			ctx := t.Context()
			none := NewDataProviderRequest(dp)
			asset := NewDataProviderAssetRequest(dp, weth)

			for name, call := range map[string]func() (any, error){
				"getAddressesProvider":           func() (any, error) { return d.GetAddressesProvider(ctx, nil, none) },
				"getPool":                        func() (any, error) { return d.GetPool(ctx, nil, none) },
				"getAllReservesTokens":           func() (any, error) { return d.GetAllReservesTokens(ctx, nil, none) },
				"getAllATokens":                  func() (any, error) { return d.GetAllATokens(ctx, nil, none) },
				"getDebtCeilingDecimals":         func() (any, error) { return d.GetDebtCeilingDecimals(ctx, nil, none) },
				"getReserveConfigurationData":    func() (any, error) { return d.GetReserveConfigurationData(ctx, nil, asset) },
				"getReserveCaps":                 func() (any, error) { return d.GetReserveCaps(ctx, nil, asset) },
				"getPaused":                      func() (any, error) { return d.GetPaused(ctx, nil, asset) },
				"getSiloedBorrowing":             func() (any, error) { return d.GetSiloedBorrowing(ctx, nil, asset) },
				"getLiquidationProtocolFee":      func() (any, error) { return d.GetLiquidationProtocolFee(ctx, nil, asset) },
				"getUnbackedMintCap":             func() (any, error) { return d.GetUnbackedMintCap(ctx, nil, asset) },
				"getDebtCeiling":                 func() (any, error) { return d.GetDebtCeiling(ctx, nil, asset) },
				"getReserveData":                 func() (any, error) { return d.GetReserveData(ctx, nil, asset) },
				"getATokenTotalSupply":           func() (any, error) { return d.GetATokenTotalSupply(ctx, nil, asset) },
				"getTotalDebt":                   func() (any, error) { return d.GetTotalDebt(ctx, nil, asset) },
				"getReserveTokensAddresses":      func() (any, error) { return d.GetReserveTokensAddresses(ctx, nil, asset) },
				"getInterestRateStrategyAddress": func() (any, error) { return d.GetInterestRateStrategyAddress(ctx, nil, asset) },
				"getFlashLoanEnabled":            func() (any, error) { return d.GetFlashLoanEnabled(ctx, nil, asset) },
				"getIsVirtualAccActive":          func() (any, error) { return d.GetIsVirtualAccActive(ctx, nil, asset) },
				"getVirtualUnderlyingBalance":    func() (any, error) { return d.GetVirtualUnderlyingBalance(ctx, nil, asset) },
				"getReserveDeficit":              func() (any, error) { return d.GetReserveDeficit(ctx, nil, asset) },
				"getUserReserveData": func() (any, error) {
					return d.GetUserReserveData(ctx, nil, NewGetUserReserveDataRequest(dp, weth, weth))
				},
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
			}
		})
	}
}

func TestProtocolDataProviderReadsKeepRevertAndTransportErrors(t *testing.T) {
	dp := types.MustNewAddressFromHex("0xBc9f5b7E248451CdD7cA54e717a2BFe1F32b566b")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xb77e1e0f"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	data, err := NewProtocolDataProviderReader(c).GetReserveData(t.Context(), nil, NewDataProviderAssetRequest(dp, weth))
	require.Nil(t, data)
	require.ErrorIs(t, err, ErrAssetNotListed)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev3: getReserveData: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	tokens, err := NewProtocolDataProviderReader(c).GetAllReservesTokens(t.Context(), nil, NewDataProviderRequest(dp))
	require.Nil(t, tokens)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
