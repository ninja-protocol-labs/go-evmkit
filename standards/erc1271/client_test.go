package erc1271

import (
	"context"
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

func TestIsValidSignatureSendsCallAndComparesMagic(t *testing.T) {
	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	hash := [32]byte{0xaa}
	signature := append(make([]byte, 64), 0x1c)
	calldata, err := EncodeIsValidSignature(hash, signature)
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		result string
		want   bool
	}{
		{"magic", "0x1626ba7e00000000000000000000000000000000000000000000000000000000", true},
		{"invalid sentinel", "0xffffffff00000000000000000000000000000000000000000000000000000000", false},
		{"zero", "0x0000000000000000000000000000000000000000000000000000000000000000", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				require.Equal(t, rpc.MethodETHCall, e.Method)
				params := e.Params.([]any)
				call := params[0].(*rpc.CallArgs)
				require.Equal(t, account.String(), call.To)
				require.Equal(t, encoding.Hex.EncodePrefixed(calldata), call.Data)
				require.Equal(t, rpc.BlockTagLatest, params[1])
				*e.Result.(*string) = tc.result
				return nil
			}).Once()

			ok, err := NewERC1271Reader(c).IsValidSignature(t.Context(), nil, NewIsValidSignatureRequest(account, hash, signature))
			require.NoError(t, err)
			require.Equal(t, tc.want, ok)
		})
	}
}

func TestIsValidSignatureForwardsCallOptions(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		params := e.Params.([]any)
		require.Equal(t, "0x1b4", params[1])
		require.Len(t, params, 3)
		*e.Result.(*string) = "0x1626ba7e00000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()

	account := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	opts := bind.NewCallOptions().WithBlock("0x1b4").WithStateOverride(rpc.NewStateOverride().WithCode(account, []byte{0xef, 0x01, 0x00}))
	ok, err := NewERC1271Reader(c).IsValidSignature(t.Context(), opts, NewIsValidSignatureRequest(account, [32]byte{}, []byte{0x01}))
	require.NoError(t, err)
	require.True(t, ok)
}

func TestIsValidSignatureEmptyReturnIsNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x"
		return nil
	}).Once()

	ok, err := NewERC1271Reader(c).IsValidSignature(t.Context(), nil, NewIsValidSignatureRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), [32]byte{}, []byte{0x01}))
	require.ErrorIs(t, err, ErrNotImplementedERC1271)
	require.False(t, ok)
}

func TestIsValidSignatureRevertIsNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted"}).Once()

	ok, err := NewERC1271Reader(c).IsValidSignature(t.Context(), nil, NewIsValidSignatureRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), [32]byte{}, []byte{0x01}))
	require.ErrorIs(t, err, ErrNotImplementedERC1271)
	rpcErr, ok2 := errors.AsType[*rpc.ResponseError](err)
	require.True(t, ok2)
	require.Equal(t, 3, rpcErr.Code)
	require.False(t, ok)
}

func TestIsValidSignatureNodeErrorIsNotNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: -32603, Message: "internal error"}).Once()

	ok, err := NewERC1271Reader(c).IsValidSignature(t.Context(), nil, NewIsValidSignatureRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), [32]byte{}, []byte{0x01}))
	require.NotErrorIs(t, err, ErrNotImplementedERC1271)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	require.True(t, isRPC)
	require.Equal(t, -32603, rpcErr.Code)
	require.EqualError(t, err, "erc1271: isValidSignature: "+rpcErr.Error())
	require.False(t, ok)
}

func TestIsValidSignatureTransportErrorIsNotNotImplemented(t *testing.T) {
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(errors.New("rpc: send http request: connection refused")).Once()

	ok, err := NewERC1271Reader(c).IsValidSignature(t.Context(), nil, NewIsValidSignatureRequest(types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111"), [32]byte{}, []byte{0x01}))
	require.ErrorContains(t, err, "connection refused")
	require.NotErrorIs(t, err, ErrNotImplementedERC1271)
	require.False(t, ok)
}

func TestIsValidSignatureRejectsInvalidRequest(t *testing.T) {
	ok, err := NewERC1271Reader(mocks.NewClient(t)).IsValidSignature(t.Context(), nil, NewIsValidSignatureRequest(nil, [32]byte{}, nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.EqualError(t, err, "erc1271: isValidSignature: invalid request: account is nil")
	require.False(t, ok)
}
