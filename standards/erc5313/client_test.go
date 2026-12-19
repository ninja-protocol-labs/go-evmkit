package erc5313

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestOwnerSendsCallAndDecodes(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x38930aae699c4cd99d1d794df9db41111b13092b")
	caller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	opts := bind.NewCallOptions().WithFrom(caller).WithBlock("0xf20c7c")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, caller.String(), call.From)
		require.Equal(t, "0x8da5cb5b", call.Data)
		require.Equal(t, "0xf20c7c", params[1])
		*e.Result.(*string) = "0x000000000000000000000000538c4f2afa012911851dadf0655cb61377e7a8eb"
		return nil
	}).Once()

	var client IERC5313 = New(c)
	owner, err := client.Owner(t.Context(), opts, NewOwnerRequest(contract))
	require.NoError(t, err)
	require.True(t, owner.Equal(types.MustNewAddressFromHex("0x538c4f2afa012911851dadf0655cb61377e7a8eb")))
}

func TestOwnerRenouncedIsTheZeroAddress(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	owner, err := NewERC5313Reader(c).Owner(t.Context(), nil, NewOwnerRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.NoError(t, err)
	require.NotNil(t, owner)
	require.True(t, owner.IsZero())
}

func TestOwnerUndecodableReturnIsNotImplemented(t *testing.T) {
	for _, result := range []string{"0x", "0x01", "0x000000000000000000000001538c4f2afa012911851dadf0655cb61377e7a8eb"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Once()

			owner, err := NewERC5313Reader(c).Owner(t.Context(), nil, NewOwnerRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
			require.ErrorIs(t, err, ErrNotImplementedERC5313)
			require.ErrorContains(t, err, "erc5313: owner: ")
			require.Nil(t, owner)
		})
	}
}

func TestOwnerRevertIsNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}).Once()

	owner, err := NewERC5313Reader(c).Owner(t.Context(), nil, NewOwnerRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorIs(t, err, ErrNotImplementedERC5313)
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok)
	require.Equal(t, 3, rpcErr.Code)
	require.Nil(t, owner)
}

func TestOwnerTransportErrorIsNotNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()

	owner, err := NewERC5313Reader(c).Owner(t.Context(), nil, NewOwnerRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")))
	require.ErrorContains(t, err, "connection refused")
	require.NotErrorIs(t, err, ErrNotImplementedERC5313)
	require.Nil(t, owner)
}

func TestOwnerRejectsInvalidRequest(t *testing.T) {
	client := NewERC5313Reader(mocks.NewClient(t))

	owner, err := client.Owner(t.Context(), nil, NewOwnerRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.ErrorContains(t, err, "erc5313: owner: ")
	require.Nil(t, owner)

	owner, err = client.Owner(t.Context(), nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Nil(t, owner)
}
