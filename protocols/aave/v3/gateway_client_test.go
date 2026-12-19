package v3

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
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

func TestGatewayReadsSendCallAndDecode(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	weth := types.MustNewAddressFromHex("0x4200000000000000000000000000000000000006")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	req := NewGatewayRequest(gateway)
	wethWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	poolWord, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)

	for _, tc := range []struct {
		name     string
		calldata string
		result   []byte
		call     func(g *WrappedTokenGateway) (*types.Address, error)
		want     *types.Address
	}{
		{"weth", "0xad5c4648", wethWord, func(g *WrappedTokenGateway) (*types.Address, error) { return g.WETH(t.Context(), opts, req) }, weth},
		{"pool", "0x7535d246", poolWord, func(g *WrappedTokenGateway) (*types.Address, error) { return g.Pool(t.Context(), opts, req) }, pool},
		{"getWETHAddress", "0xaffa8817", wethWord, func(g *WrappedTokenGateway) (*types.Address, error) { return g.GetWETHAddress(t.Context(), opts, req) }, weth},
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
				require.Equal(t, gateway.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, tc.calldata, call.Data)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewWrappedTokenGateway(c))
			require.NoError(t, err)
			require.True(t, got.Equal(tc.want))
		})
	}
}

func TestGatewayReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	g := NewWrappedTokenGatewayReader(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (*types.Address, error){
		"weth":           func() (*types.Address, error) { return g.WETH(ctx, nil, nil) },
		"pool":           func() (*types.Address, error) { return g.Pool(ctx, nil, &GatewayRequest{}) },
		"getWETHAddress": func() (*types.Address, error) { return g.GetWETHAddress(ctx, nil, NewGatewayRequest(nil)) },
	} {
		got, err := call()
		require.Nil(t, got, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestGatewayReadsRejectMalformedResult(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x0568130e794429D2eEBC4dafE18f25Ff1a1ed8b6")

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex", "0x0100000000000000000000004200000000000000000000000000000000000006"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(3)
			g := NewWrappedTokenGatewayReader(c)
			req := NewGatewayRequest(gateway)

			for name, call := range map[string]func() (*types.Address, error){
				"weth":           func() (*types.Address, error) { return g.WETH(t.Context(), nil, req) },
				"pool":           func() (*types.Address, error) { return g.Pool(t.Context(), nil, req) },
				"getWETHAddress": func() (*types.Address, error) { return g.GetWETHAddress(t.Context(), nil, req) },
			} {
				got, err := call()
				require.Nil(t, got, name)
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
			}
		})
	}
}

func TestGatewayReadsKeepRevertAndTransportErrors(t *testing.T) {
	gateway := types.MustNewAddressFromHex("0x3d2ee1AB8C3a597cDf80273C684dE0036481bE3a")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	weth, err := NewWrappedTokenGatewayReader(c).WETH(t.Context(), nil, NewGatewayRequest(gateway))
	require.Nil(t, weth)
	require.ErrorContains(t, err, "aavev3: weth: ")
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	weth, err = NewWrappedTokenGatewayReader(c).GetWETHAddress(t.Context(), nil, NewGatewayRequest(gateway))
	require.Nil(t, weth)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
