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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestATokenReadsSendCallAndDecode(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	req := NewATokenRequest(aToken)
	userReq := NewATokenUserRequest(aToken, user)

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(42))
	require.NoError(t, err)
	pair, err := abi.Pack(getScaledUserBalanceAndSupplyFn.Outputs(), big.NewInt(5), big.NewInt(9))
	require.NoError(t, err)
	scaledData, err := EncodeScaledBalanceOf(user)
	require.NoError(t, err)
	pairData, err := EncodeGetScaledUserBalanceAndSupply(user)
	require.NoError(t, err)
	indexData, err := EncodeGetPreviousIndex(user)
	require.NoError(t, err)
	balanceData, err := erc20.EncodeBalanceOf(user)
	require.NoError(t, err)
	noncesData, err := erc2612.EncodeNonces(user)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(a *AToken) (any, error)
		want     string
	}{
		{"underlyingAssetAddress", EncodeUnderlyingAssetAddress(), addrWord, func(a *AToken) (any, error) { return a.UnderlyingAssetAddress(t.Context(), opts, req) }, weth.String()},
		{"reserveTreasuryAddress", EncodeReserveTreasuryAddress(), addrWord, func(a *AToken) (any, error) { return a.ReserveTreasuryAddress(t.Context(), opts, req) }, weth.String()},
		{"pool", EncodeProtocolPool(), addrWord, func(a *AToken) (any, error) { return a.Pool(t.Context(), opts, req) }, weth.String()},
		{"getIncentivesController", EncodeGetIncentivesController(), addrWord, func(a *AToken) (any, error) { return a.GetIncentivesController(t.Context(), opts, req) }, weth.String()},
		{"scaledBalanceOf", scaledData, intWord, func(a *AToken) (any, error) { return a.ScaledBalanceOf(t.Context(), opts, userReq) }, "42"},
		{"getScaledUserBalanceAndSupply", pairData, pair, func(a *AToken) (any, error) {
			got, err := a.GetScaledUserBalanceAndSupply(t.Context(), opts, userReq)
			if err != nil {
				return nil, err
			}
			return fmt.Sprint(got.ScaledBalance, got.ScaledTotalSupply), nil
		}, "5 9"},
		{"scaledTotalSupply", EncodeScaledTotalSupply(), intWord, func(a *AToken) (any, error) { return a.ScaledTotalSupply(t.Context(), opts, req) }, "42"},
		{"getPreviousIndex", indexData, intWord, func(a *AToken) (any, error) { return a.GetPreviousIndex(t.Context(), opts, userReq) }, "42"},
		{"balanceOf", balanceData, intWord, func(a *AToken) (any, error) {
			return a.BalanceOf(t.Context(), opts, erc20.NewBalanceOfRequest(aToken, user))
		}, "42"},
		{"nonces", noncesData, intWord, func(a *AToken) (any, error) {
			return a.Nonces(t.Context(), opts, erc2612.NewNoncesRequest(aToken, user))
		}, "42"},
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
				require.Equal(t, aToken.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewAToken(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestATokenReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	a := NewATokenReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"underlyingAssetAddress":        func() (any, error) { return a.UnderlyingAssetAddress(ctx, nil, nil) },
		"reserveTreasuryAddress":        func() (any, error) { return a.ReserveTreasuryAddress(ctx, nil, NewATokenRequest(nil)) },
		"pool":                          func() (any, error) { return a.Pool(ctx, nil, nil) },
		"getIncentivesController":       func() (any, error) { return a.GetIncentivesController(ctx, nil, NewATokenRequest(nil)) },
		"scaledBalanceOf":               func() (any, error) { return a.ScaledBalanceOf(ctx, nil, NewATokenUserRequest(aToken, nil)) },
		"getScaledUserBalanceAndSupply": func() (any, error) { return a.GetScaledUserBalanceAndSupply(ctx, nil, nil) },
		"scaledTotalSupply":             func() (any, error) { return a.ScaledTotalSupply(ctx, nil, nil) },
		"getPreviousIndex":              func() (any, error) { return a.GetPreviousIndex(ctx, nil, NewATokenUserRequest(nil, aToken)) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestATokenReadsRejectMalformedResult(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(8)
			a := NewATokenReader(c)
			ctx := t.Context()
			req := NewATokenRequest(aToken)
			userReq := NewATokenUserRequest(aToken, user)

			for name, call := range map[string]func() (any, error){
				"underlyingAssetAddress":        func() (any, error) { return a.UnderlyingAssetAddress(ctx, nil, req) },
				"reserveTreasuryAddress":        func() (any, error) { return a.ReserveTreasuryAddress(ctx, nil, req) },
				"pool":                          func() (any, error) { return a.Pool(ctx, nil, req) },
				"getIncentivesController":       func() (any, error) { return a.GetIncentivesController(ctx, nil, req) },
				"scaledBalanceOf":               func() (any, error) { return a.ScaledBalanceOf(ctx, nil, userReq) },
				"getScaledUserBalanceAndSupply": func() (any, error) { return a.GetScaledUserBalanceAndSupply(ctx, nil, userReq) },
				"scaledTotalSupply":             func() (any, error) { return a.ScaledTotalSupply(ctx, nil, req) },
				"getPreviousIndex":              func() (any, error) { return a.GetPreviousIndex(ctx, nil, userReq) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
			}
		})
	}
}

func TestATokenReadsKeepRevertAndTransportErrors(t *testing.T) {
	aToken := types.MustNewAddressFromHex("0x96e32dE4B1d1617B8c2AE13a88B9cC287239b13f")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	scaled, err := NewATokenReader(c).ScaledBalanceOf(t.Context(), nil, NewATokenUserRequest(aToken, user))
	require.Nil(t, scaled)
	require.ErrorIs(t, err, ErrUnknown)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	asset, err := NewATokenReader(c).UnderlyingAssetAddress(t.Context(), nil, NewATokenRequest(aToken))
	require.Nil(t, asset)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
