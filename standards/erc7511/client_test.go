package erc7511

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

func TestGetCloneReadsCode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	code, err := EncodeRuntime(implementation)
	require.NoError(t, err)

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHGetCode, e.Method)
		require.Equal(t, []any{contract.String(), "0x1b4"}, e.Params)
		_, ok := e.Result.(*Clone)
		require.True(t, ok)
		raw, err := json.Marshal(encoding.Hex.EncodePrefixed(code))
		require.NoError(t, err)
		return json.Unmarshal(raw, e.Result)
	}).Once()

	got, err := NewERC7511Reader(c).GetClone(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewGetCloneRequest(contract))
	require.NoError(t, err)
	require.True(t, got.Implementation.Equal(implementation))
}

func TestGetCloneNonCloneIsNil(t *testing.T) {
	for _, result := range []string{"0x", "0x6080604052", "0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3"} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.BlockTagLatest, e.Params.([]any)[1])
			raw, err := json.Marshal(result)
			require.NoError(t, err)
			return json.Unmarshal(raw, e.Result)
		}).Once()

		got, err := NewERC7511Reader(c).GetClone(t.Context(), nil, NewGetCloneRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
		require.NoError(t, err, result)
		require.Nil(t, got, result)
	}
}

func TestGetCloneErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	_, err := NewERC7511Reader(mocks.NewClient(t)).GetClone(t.Context(), nil, NewGetCloneRequest(nil))
	require.EqualError(t, err, "erc7511: getClone: invalid request: contract is nil")
	_, err = NewERC7511Reader(mocks.NewClient(t)).GetClone(t.Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(contract, []byte{0x00})), NewGetCloneRequest(contract))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)

	transport := mocks.NewClient(t)
	transport.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()
	_, err = NewERC7511Reader(transport).GetClone(t.Context(), nil, NewGetCloneRequest(contract))
	require.ErrorContains(t, err, "connection refused")

	garbage := mocks.NewClient(t)
	garbage.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`"0xzz"`), e.Result)
	}).Once()
	_, err = NewERC7511Reader(garbage).GetClone(t.Context(), nil, NewGetCloneRequest(contract))
	require.ErrorContains(t, err, "erc7511: clone code: ")
}

func TestGetCloneElement(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result := NewClone(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"))

	e, err := GetCloneElement("clone", bind.NewCallOptions().WithBlock("0x10"), NewGetCloneRequest(contract), result)
	require.NoError(t, err)
	require.Equal(t, "clone", e.ID)
	require.Equal(t, rpc.MethodETHGetCode, e.Method)
	require.Equal(t, []any{contract.String(), "0x10"}, e.Params)
	require.Same(t, result, e.Result)
	require.Equal(t, &Clone{}, result, "the element resets result before the call")
}

func TestGetCloneElementRejectsInvalidInput(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, tc := range []struct {
		name   string
		opts   *bind.CallOptions
		req    *GetCloneRequest
		result *Clone
		target error
		want   string
	}{
		{"nil request", nil, nil, &Clone{}, bind.ErrInvalidRequest, "erc7511: getClone: invalid request: request is nil"},
		{"nil result", nil, NewGetCloneRequest(contract), nil, bind.ErrInvalidRequest, "erc7511: getClone: invalid request: result is nil"},
		{"state override", bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithNonce(contract, 1)), NewGetCloneRequest(contract), &Clone{}, bind.ErrInvalidOptions, "erc7511: getClone: invalid options: eth_getCode takes no state override"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := GetCloneElement("clone", tc.opts, tc.req, tc.result)
			require.ErrorIs(t, err, tc.target)
			require.EqualError(t, err, tc.want)
			require.Equal(t, rpc.Element{}, e)
		})
	}
}

func TestGetCloneElementBatchesSeveralAddresses(t *testing.T) {
	var clone, other Clone
	first, err := GetCloneElement("clone", nil, NewGetCloneRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")), &clone)
	require.NoError(t, err)
	second, err := GetCloneElement("other", nil, NewGetCloneRequest(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")), &other)
	require.NoError(t, err)
	elems := rpc.Elements{}
	elems.With(first)
	elems.With(second)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, got rpc.Elements) error {
		require.Equal(t, 2, got.Len())
		require.NoError(t, json.Unmarshal([]byte(`"0x365f5f375f5f365f73bebebebebebebebebebebebebebebebebebebebe5af43d5f5f3e5f3d91602a57fd5bf3"`), got.GetResult(0)))
		return json.Unmarshal([]byte(`"0x6080"`), got.GetResult(1))
	}).Once()

	require.NoError(t, c.Batch(t.Context(), elems))
	require.True(t, clone.Implementation.Equal(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")))
	require.Nil(t, other.Implementation)
}

func TestNewReadsClonesThroughClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	code, err := EncodeRuntime(implementation)
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err := json.Marshal(encoding.Hex.EncodePrefixed(code))
		require.NoError(t, err)
		return json.Unmarshal(raw, e.Result)
	}).Once()

	e := New(c)
	require.NotNil(t, e.ERC7511Reader)
	v, err := e.GetClone(t.Context(), nil, NewGetCloneRequest(contract))
	require.NoError(t, err)
	require.True(t, v.Implementation.Equal(implementation))
}
