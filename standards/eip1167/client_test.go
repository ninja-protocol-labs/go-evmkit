package eip1167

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
	code, err := EncodeRuntime(implementation, []byte{0xaa})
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

	got, err := NewEIP1167Reader(c).GetClone(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewGetCloneRequest(contract))
	require.NoError(t, err)
	require.True(t, got.Implementation.Equal(implementation))
	require.Equal(t, []byte{0xaa}, got.Args)
}

func TestGetCloneNonCloneIsNil(t *testing.T) {
	for _, result := range []string{"0x", "0x6080604052", "0xef0100bebebebebebebebebebebebebebebebebebebebe"} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.BlockTagLatest, e.Params.([]any)[1])
			raw, err := json.Marshal(result)
			require.NoError(t, err)
			return json.Unmarshal(raw, e.Result)
		}).Once()

		got, err := NewEIP1167Reader(c).GetClone(t.Context(), nil, NewGetCloneRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
		require.NoError(t, err, result)
		require.Nil(t, got, result)
	}
}

func TestGetCloneErrors(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	_, err := NewEIP1167Reader(mocks.NewClient(t)).GetClone(t.Context(), nil, NewGetCloneRequest(nil))
	require.EqualError(t, err, "eip1167: getClone: invalid request: contract is nil")
	_, err = NewEIP1167Reader(mocks.NewClient(t)).GetClone(t.Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(contract, []byte{0x00})), NewGetCloneRequest(contract))
	require.ErrorIs(t, err, bind.ErrInvalidOptions)

	transport := mocks.NewClient(t)
	transport.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()
	_, err = NewEIP1167Reader(transport).GetClone(t.Context(), nil, NewGetCloneRequest(contract))
	require.ErrorContains(t, err, "connection refused")

	garbage := mocks.NewClient(t)
	garbage.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		return json.Unmarshal([]byte(`"0xzz"`), e.Result)
	}).Once()
	_, err = NewEIP1167Reader(garbage).GetClone(t.Context(), nil, NewGetCloneRequest(contract))
	require.ErrorContains(t, err, "eip1167: clone code: ")
}

func TestCloneUnmarshalJSON(t *testing.T) {
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")

	var clone Clone
	require.NoError(t, json.Unmarshal([]byte(`"0x363D3D373D3D3D363D73BEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBEBE5AF43D82803E903D91602B57FD5BF3CAFE"`), &clone))
	require.True(t, clone.Implementation.Equal(implementation))
	require.Equal(t, []byte{0xca, 0xfe}, clone.Args)

	require.NoError(t, json.Unmarshal([]byte(`"0x6080"`), &clone))
	require.Nil(t, clone.Implementation, "a non-clone resets a previously decoded clone")
	require.Nil(t, clone.Args)

	for _, data := range []string{`null`, `""`, `"0xzz"`, `5`} {
		require.Error(t, json.Unmarshal([]byte(data), &clone), data)
	}
}

func TestGetCloneElement(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	result := NewClone(types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222"), []byte{0x01})

	e, err := GetCloneElement("clone", bind.NewCallOptions().WithBlock("0x10"), NewGetCloneRequest(contract), result)
	require.NoError(t, err)
	require.Equal(t, "clone", e.ID)
	require.Equal(t, rpc.MethodETHGetCode, e.Method)
	require.Equal(t, []any{contract.String(), "0x10"}, e.Params)
	require.Same(t, result, e.Result)
	require.Equal(t, &Clone{}, result, "the element resets result before the call")

	require.NoError(t, json.Unmarshal([]byte(`"0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3"`), e.Result))
	require.True(t, result.Implementation.Equal(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")))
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
		{"nil request", nil, nil, &Clone{}, bind.ErrInvalidRequest, "eip1167: getClone: invalid request: request is nil"},
		{"nil result", nil, NewGetCloneRequest(contract), nil, bind.ErrInvalidRequest, "eip1167: getClone: invalid request: result is nil"},
		{"state override", bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithNonce(contract, 1)), NewGetCloneRequest(contract), &Clone{}, bind.ErrInvalidOptions, "eip1167: getClone: invalid options: eth_getCode takes no state override"},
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
	cloneAddr := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	plainAddr := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	var clone, plain Clone

	first, err := GetCloneElement("clone", nil, NewGetCloneRequest(cloneAddr), &clone)
	require.NoError(t, err)
	second, err := GetCloneElement("plain", nil, NewGetCloneRequest(plainAddr), &plain)
	require.NoError(t, err)
	elems := rpc.Elements{}
	elems.With(first)
	elems.With(second)

	c := mocks.NewClient(t)
	c.EXPECT().Batch(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, got rpc.Elements) error {
		require.Equal(t, 2, got.Len())
		require.NoError(t, json.Unmarshal([]byte(`"0x363d3d373d3d3d363d73bebebebebebebebebebebebebebebebebebebebe5af43d82803e903d91602b57fd5bf3"`), got.GetResult(0)))
		return json.Unmarshal([]byte(`"0x"`), got.GetResult(1))
	}).Once()

	require.NoError(t, c.Batch(t.Context(), elems))
	require.True(t, clone.Implementation.Equal(types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")))
	require.Nil(t, plain.Implementation)
}

func TestNewReadsClonesThroughClient(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	implementation := types.MustNewAddressFromHex("0xbebebebebebebebebebebebebebebebebebebebe")
	code, err := EncodeRuntime(implementation, nil)
	require.NoError(t, err)
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		raw, err := json.Marshal(encoding.Hex.EncodePrefixed(code))
		require.NoError(t, err)
		return json.Unmarshal(raw, e.Result)
	}).Once()

	e := New(c)
	require.NotNil(t, e.EIP1167Reader)
	v, err := e.GetClone(t.Context(), nil, NewGetCloneRequest(contract))
	require.NoError(t, err)
	require.True(t, v.Implementation.Equal(implementation))
	require.Empty(t, v.Args)
}
