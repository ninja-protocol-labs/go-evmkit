package v4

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
	oracle := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	weth := types.MustNewAddressFromHex("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")
	id := big.NewInt(7)
	ids := []*big.Int{big.NewInt(1), id}

	addrWord, err := abi.Pack(abi.NewTypes(abi.Address), weth)
	require.NoError(t, err)
	intWord, err := abi.Pack(abi.NewTypes(abi.Uint256), big.NewInt(16))
	require.NoError(t, err)
	u8Word, err := abi.Pack(abi.NewTypes(abi.Uint8), uint8(18))
	require.NoError(t, err)
	pricesWord, err := abi.Pack(getReservesPricesFn.Outputs(), []*big.Int{big.NewInt(300_000_000_000), big.NewInt(100_000_000)})
	require.NoError(t, err)

	r := NewOracleRequest(oracle)
	rr := NewOracleReserveRequest(oracle, id)
	pr := NewGetReservesPricesRequest(oracle, ids)
	for _, tc := range []struct {
		name   string
		encode func() ([]byte, error)
		result []byte
		call   func(x *AaveOracle) (any, error)
		want   string
	}{
		{"decimals", func() ([]byte, error) { return EncodeOracleDecimals(), nil }, u8Word, func(x *AaveOracle) (any, error) { return x.GetDecimals(t.Context(), opts, r) }, "18"},
		{"spoke", func() ([]byte, error) { return EncodeOracleSpoke(), nil }, addrWord, func(x *AaveOracle) (any, error) { return x.GetSpoke(t.Context(), opts, r) }, weth.String()},
		{"getReservePrice", func() ([]byte, error) { return EncodeGetReservePrice(id) }, intWord, func(x *AaveOracle) (any, error) { return x.GetReservePrice(t.Context(), opts, rr) }, "16"},
		{"getReserveSource", func() ([]byte, error) { return EncodeGetReserveSource(id) }, addrWord, func(x *AaveOracle) (any, error) { return x.GetReserveSource(t.Context(), opts, rr) }, weth.String()},
		{"getReservesPrices", func() ([]byte, error) { return EncodeGetReservesPrices(ids) }, pricesWord, func(x *AaveOracle) (any, error) { return x.GetReservesPrices(t.Context(), opts, pr) }, "[300000000000 100000000]"},
	} {
		calldata, err := tc.encode()
		require.NoError(t, err, tc.name)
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
				require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewAaveOracle(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestOracleReadsRejectMalformedResult(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	id := big.NewInt(7)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(5)
			x := NewAaveOracleReader(c)
			ctx := t.Context()
			r := NewOracleRequest(oracle)
			rr := NewOracleReserveRequest(oracle, id)
			pr := NewGetReservesPricesRequest(oracle, []*big.Int{id})

			for name, call := range map[string]func() (any, error){
				"decimals":          func() (any, error) { return x.GetDecimals(ctx, nil, r) },
				"spoke":             func() (any, error) { return x.GetSpoke(ctx, nil, r) },
				"getReservePrice":   func() (any, error) { return x.GetReservePrice(ctx, nil, rr) },
				"getReserveSource":  func() (any, error) { return x.GetReserveSource(ctx, nil, rr) },
				"getReservesPrices": func() (any, error) { return x.GetReservesPrices(ctx, nil, pr) },
			} {
				_, err := call()
				require.ErrorContains(t, err, "aavev4: "+name+": ", name)
			}
		})
	}
}

func TestOracleReadsMapRevertAndTransportErrors(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xf9632e860000000000000000000000000000000000000000000000000000000000000003"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	price, err := NewAaveOracleReader(c).GetReservePrice(t.Context(), nil, NewOracleReserveRequest(oracle, big.NewInt(3)))
	require.Nil(t, price)
	require.ErrorIs(t, err, ErrInvalidPrice)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev4: getReservePrice: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	prices, err := NewAaveOracleReader(c).GetReservesPrices(t.Context(), nil, NewGetReservesPricesRequest(oracle, nil))
	require.Nil(t, prices)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}

func TestOracleMethodsRejectInvalidRequestWithoutRPC(t *testing.T) {
	x := NewAaveOracle(mocks.NewClient(t))
	ctx := t.Context()

	for name, call := range map[string]func() (any, error){
		"decimals":          func() (any, error) { return x.GetDecimals(ctx, nil, nil) },
		"spoke":             func() (any, error) { return x.GetSpoke(ctx, nil, nil) },
		"getReservePrice":   func() (any, error) { return x.GetReservePrice(ctx, nil, nil) },
		"getReserveSource":  func() (any, error) { return x.GetReserveSource(ctx, nil, nil) },
		"getReservesPrices": func() (any, error) { return x.GetReservesPrices(ctx, nil, nil) },
	} {
		_, err := call()
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev4: "+name+": ", name)
	}
}

func TestGetReservesPricesRejectsCountMismatch(t *testing.T) {
	oracle := types.MustNewAddressFromHex("0xCca852Bc40e560adC3b1Cc58CA5b55638ce826c9")
	req := NewGetReservesPricesRequest(oracle, []*big.Int{big.NewInt(1), big.NewInt(2)})

	for n := range 4 {
		prices := make([]*big.Int, n)
		for i := range prices {
			prices[i] = big.NewInt(int64(i + 1))
		}
		word, err := abi.Pack(getReservesPricesFn.Outputs(), prices)
		require.NoError(t, err)
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			*e.Result.(*string) = encoding.Hex.EncodePrefixed(word)
			return nil
		}).Once()

		out, err := NewAaveOracleReader(c).GetReservesPrices(t.Context(), nil, req)
		if n == 2 {
			require.NoError(t, err)
			require.Len(t, out, 2)
			continue
		}
		require.Nil(t, out, n)
		require.ErrorIs(t, err, rpc.ErrInvalidResponse, n)
		require.ErrorContains(t, err, fmt.Sprintf("aavev4: getReservesPrices: rpc: invalid response: %d prices for 2 reserves", n))
	}
}
