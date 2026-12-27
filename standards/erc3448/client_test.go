package erc3448

import (
	"context"
	"encoding/json/v2"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestGetMetaProxyReadsCode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	code, err := EncodeRuntime(implementation, []byte{0xaa})
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHGetCode, e.Method)
		require.Equal(t, []any{contract.String(), "0x1b4"}, e.Params)
		_, ok := e.Result.(*MetaProxy)
		require.True(t, ok)
		raw, err := json.Marshal(encoding.Hex.EncodePrefixed(code))
		require.NoError(t, err)
		return json.Unmarshal(raw, e.Result)
	}).Once()

	got, err := NewERC3448Reader(c).GetMetaProxy(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewGetMetaProxyRequest(contract))
	require.NoError(t, err)
	require.True(t, got.Target.Equal(implementation))
	require.Equal(t, []byte{0xaa}, got.Metadata)
}

func TestGetMetaProxyNonMetaProxyIsNil(t *testing.T) {
	for _, result := range []string{"0x", "0x6080604052", "0xef0100bebebebebebebebebebebebebebebebebebebebe", "0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3"} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.BlockTagLatest, e.Params.([]any)[1])
			raw, err := json.Marshal(result)
			require.NoError(t, err)
			return json.Unmarshal(raw, e.Result)
		}).Once()

		got, err := NewERC3448Reader(c).GetMetaProxy(t.Context(), nil, NewGetMetaProxyRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
		require.NoError(t, err, result)
		require.Nil(t, got, result)
	}
}

func TestGetMetaProxyErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	_, err := NewERC3448Reader(mocks.NewClient(t)).GetMetaProxy(t.Context(), nil, NewGetMetaProxyRequest(nil))
	require.EqualError(t, err, "erc3448: getMetaProxy: invalid request: contract is nil")
	_, err = NewERC3448Reader(mocks.NewClient(t)).GetMetaProxy(t.Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(contract, []byte{0x00})), NewGetMetaProxyRequest(contract))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)

	transport := mocks.NewClient(t)
	transport.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()
	_, err = NewERC3448Reader(transport).GetMetaProxy(t.Context(), nil, NewGetMetaProxyRequest(contract))
	require.ErrorContains(t, err, "connection refused")

	garbage := mocks.NewClient(t)
	garbage.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`"0xzz"`), e.Result)
	}).Once()
	_, err = NewERC3448Reader(garbage).GetMetaProxy(t.Context(), nil, NewGetMetaProxyRequest(contract))
	require.ErrorContains(t, err, "erc3448: metaproxy code: ")
}

func TestMetaProxyUnmarshalJSON(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")

	var proxy MetaProxy
	require.NoError(t, json.Unmarshal([]byte(`"0x363D3D373D3D3D3D60368038038091363936013D73BEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBE5AF43D3D93803E603457FD5BF3CAFE0000000000000000000000000000000000000000000000000000000000000002"`), &proxy))
	require.True(t, proxy.Target.Equal(implementation))
	require.Equal(t, []byte{0xca, 0xfe}, proxy.Metadata)

	require.NoError(t, json.Unmarshal([]byte(`"0x6080"`), &proxy))
	require.Nil(t, proxy.Target, "a non-MetaProxy resets a previously decoded one")
	require.Nil(t, proxy.Metadata)

	for _, data := range []string{`null`, `""`, `"0xzz"`, `5`} {
		require.Error(t, json.Unmarshal([]byte(data), &proxy), data)
	}
}

func TestGetMetaProxyElement(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result := NewMetaProxy(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), []byte{0x01})

	e, err := GetMetaProxyElement("proxy", bind.NewCallOptions().WithBlock("0x10"), NewGetMetaProxyRequest(contract), result)
	require.NoError(t, err)
	require.Equal(t, "proxy", e.ID)
	require.Equal(t, rpc.MethodETHGetCode, e.Method)
	require.Equal(t, []any{contract.String(), "0x10"}, e.Params)
	require.Same(t, result, e.Result)
	require.Equal(t, &MetaProxy{}, result, "the element resets result before the call")

	require.NoError(t, json.Unmarshal([]byte(`"0x363d3d373d3d3d3d60368038038091363936013d73bebebebebebebebebebebebebebebebebebebebe5af43d3d93803e603457fd5bf3cafe0000000000000000000000000000000000000000000000000000000000000002"`), e.Result))
	require.True(t, result.Target.Equal(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")))
}

func TestGetMetaProxyElementRejectsInvalidInput(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name   string
		opts   *bind.CallOptions
		req    *GetMetaProxyRequest
		result *MetaProxy
		target error
		want   string
	}{
		{"nil request", nil, nil, &MetaProxy{}, bind.ErrInvalidRequest, "erc3448: getMetaProxy: invalid request: request is nil"},
		{"nil result", nil, NewGetMetaProxyRequest(contract), nil, bind.ErrInvalidRequest, "erc3448: getMetaProxy: invalid request: result is nil"},
		{"state override", bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithNonce(contract, 1)), NewGetMetaProxyRequest(contract), &MetaProxy{}, bind.ErrInvalidOptions, "erc3448: getMetaProxy: invalid options: eth_getCode takes no state override"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := GetMetaProxyElement("proxy", tc.opts, tc.req, tc.result)
			require.ErrorIs(t, err, tc.target)
			require.EqualError(t, err, tc.want)
			require.Equal(t, rpc.Element{}, e)
		})
	}
}

func TestGetMetaProxyElementBatchesSeveralAddresses(t *testing.T) {
	proxyAddr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	plainAddr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	var proxy, plain MetaProxy

	first, err := GetMetaProxyElement("proxy", nil, NewGetMetaProxyRequest(proxyAddr), &proxy)
	require.NoError(t, err)
	second, err := GetMetaProxyElement("plain", nil, NewGetMetaProxyRequest(plainAddr), &plain)
	require.NoError(t, err)
	elems := rpc.Elements{}
	elems.With(first)
	elems.With(second)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, got rpc.Elements) error {
		require.Equal(t, 2, got.Len())
		require.NoError(t, json.Unmarshal([]byte(`"0x363d3d373d3d3d3d60368038038091363936013d73bebebebebebebebebebebebebebebebebebebebe5af43d3d93803e603457fd5bf3cafe0000000000000000000000000000000000000000000000000000000000000002"`), got.GetResult(0)))
		return json.Unmarshal([]byte(`"0x"`), got.GetResult(1))
	}).Once()

	require.NoError(t, c.Batch(t.Context(), elems))
	require.True(t, proxy.Target.Equal(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")))
	require.Nil(t, plain.Target)
}

func TestNewReadsMetaProxiesThroughClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	target := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	code, err := EncodeRuntime(target, []byte{0x01, 0x02})
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err := json.Marshal(encoding.Hex.EncodePrefixed(code))
		require.NoError(t, err)
		return json.Unmarshal(raw, e.Result)
	}).Once()

	e := New(c)
	require.NotNil(t, e.ERC3448Reader)
	v, err := e.GetMetaProxy(t.Context(), nil, NewGetMetaProxyRequest(contract))
	require.NoError(t, err)
	require.True(t, v.Target.Equal(target))
	require.Equal(t, []byte{0x01, 0x02}, v.Metadata)
}
