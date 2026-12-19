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

func TestAddressesProviderReadsSendCallAndDecode(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	pool := types.MustNewAddressFromHex("0x8bAB6d1b75f19e9eD9fCe8b9BD338844fF79aE27")
	user := types.MustNewAddressFromHex("0x833e1D0b8Bc979D49d57b65dCF18364694B16D52")
	opts := bind.NewCallOptions().WithFrom(user).WithBlock("0x1b4")

	marketWord, err := abi.Pack(abi.NewTypes(abi.String), "Aave V3 Base Sepolia Market")
	require.NoError(t, err)
	addressWord, err := abi.Pack(abi.NewTypes(abi.Address), pool)
	require.NoError(t, err)
	id, err := AddressID("POOL")
	require.NoError(t, err)
	getAddressData, err := EncodeGetAddress(id)
	require.NoError(t, err)
	req := NewAddressesProviderRequest(provider)

	for _, tc := range []struct {
		name     string
		calldata []byte
		result   []byte
		call     func(p *PoolAddressesProvider) (any, error)
		want     string
	}{
		{"getMarketID", EncodeGetMarketID(), marketWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetMarketID(t.Context(), opts, req)
		}, "Aave V3 Base Sepolia Market"},
		{"getAddress", getAddressData, addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetAddress(t.Context(), opts, NewGetAddressRequest(provider, id))
		}, pool.String()},
		{"getPool", EncodeGetPool(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetPool(t.Context(), opts, req)
		}, pool.String()},
		{"getPoolConfigurator", EncodeGetPoolConfigurator(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetPoolConfigurator(t.Context(), opts, req)
		}, pool.String()},
		{"getPriceOracle", EncodeGetPriceOracle(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetPriceOracle(t.Context(), opts, req)
		}, pool.String()},
		{"getACLManager", EncodeGetACLManager(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetACLManager(t.Context(), opts, req)
		}, pool.String()},
		{"getACLAdmin", EncodeGetACLAdmin(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetACLAdmin(t.Context(), opts, req)
		}, pool.String()},
		{"getPriceOracleSentinel", EncodeGetPriceOracleSentinel(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetPriceOracleSentinel(t.Context(), opts, req)
		}, pool.String()},
		{"getPoolDataProvider", EncodeGetPoolDataProvider(), addressWord, func(p *PoolAddressesProvider) (any, error) {
			return p.GetPoolDataProvider(t.Context(), opts, req)
		}, pool.String()},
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
				require.Equal(t, provider.String(), call.To)
				require.Equal(t, user.String(), call.From)
				require.Equal(t, encoding.Hex.EncodePrefixed(tc.calldata), call.Data)
				require.Empty(t, call.Value)
				require.Equal(t, "0x1b4", params[1])
				*e.Result.(*string) = encoding.Hex.EncodePrefixed(tc.result)
				return nil
			}).Once()

			got, err := tc.call(NewPoolAddressesProvider(c))
			require.NoError(t, err)
			require.Equal(t, tc.want, fmt.Sprint(got))
		})
	}
}

func TestAddressesProviderReadsRejectInvalidRequestWithoutRPC(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	p := NewPoolAddressesProviderReader(mocks.NewClient(t))
	ctx := t.Context()

	market, err := p.GetMarketID(ctx, nil, nil)
	require.Empty(t, market)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "aavev3: getMarketID: ")
	addr, err := p.GetAddress(ctx, nil, NewGetAddressRequest(provider, nil))
	require.Nil(t, addr)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "aavev3: getAddress: ")
	for name, call := range map[string]func(context.Context, *bind.CallOptions, *AddressesProviderRequest) (*types.Address, error){
		"getPool":                p.GetPool,
		"getPoolConfigurator":    p.GetPoolConfigurator,
		"getPriceOracle":         p.GetPriceOracle,
		"getACLManager":          p.GetACLManager,
		"getACLAdmin":            p.GetACLAdmin,
		"getPriceOracleSentinel": p.GetPriceOracleSentinel,
		"getPoolDataProvider":    p.GetPoolDataProvider,
	} {
		addr, err := call(ctx, nil, NewAddressesProviderRequest(nil))
		require.Nil(t, addr, name)
		require.ErrorIs(t, err, bind.ErrInvalidRequest, name)
		require.ErrorContains(t, err, "aavev3: "+name+": ", name)
	}
}

func TestAddressesProviderReadsRejectMalformedResult(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")
	id, err := AddressID("POOL")
	require.NoError(t, err)

	for _, result := range []string{"0x", "0xzz", "0x01", "not hex"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Times(9)
			p := NewPoolAddressesProviderReader(c)
			ctx := t.Context()
			req := NewAddressesProviderRequest(provider)

			market, err := p.GetMarketID(ctx, nil, req)
			require.Empty(t, market)
			require.ErrorContains(t, err, "aavev3: getMarketID: ")
			addr, err := p.GetAddress(ctx, nil, NewGetAddressRequest(provider, id))
			require.Nil(t, addr)
			require.ErrorContains(t, err, "aavev3: getAddress: ")
			for name, call := range map[string]func(context.Context, *bind.CallOptions, *AddressesProviderRequest) (*types.Address, error){
				"getPool":                p.GetPool,
				"getPoolConfigurator":    p.GetPoolConfigurator,
				"getPriceOracle":         p.GetPriceOracle,
				"getACLManager":          p.GetACLManager,
				"getACLAdmin":            p.GetACLAdmin,
				"getPriceOracleSentinel": p.GetPriceOracleSentinel,
				"getPoolDataProvider":    p.GetPoolDataProvider,
			} {
				addr, err := call(ctx, nil, req)
				require.Nil(t, addr, name)
				require.ErrorContains(t, err, "aavev3: "+name+": ", name)
			}
		})
	}
}

func TestAddressesProviderReadsKeepRevertAndTransportErrors(t *testing.T) {
	provider := types.MustNewAddressFromHex("0xE4C23309117Aa30342BFaae6c95c6478e0A4Ad00")

	revert := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(fmt.Errorf("rpc: eth_call: %w", revert)).Once()
	addr, err := NewPoolAddressesProviderReader(c).GetPool(t.Context(), nil, NewAddressesProviderRequest(provider))
	require.Nil(t, addr)
	require.ErrorIs(t, err, ErrUnknown)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, err, &rpcErr)
	require.ErrorContains(t, err, "aavev3: getPool: ")

	dial := errors.New("dial tcp: connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(dial).Once()
	market, err := NewPoolAddressesProviderReader(c).GetMarketID(t.Context(), nil, NewAddressesProviderRequest(provider))
	require.Empty(t, market)
	require.ErrorIs(t, err, dial)
	require.False(t, errors.Is(err, ErrUnknown))
}
