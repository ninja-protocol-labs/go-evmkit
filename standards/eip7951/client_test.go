package eip7951

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestVerifySendsInputToThePrecompile(t *testing.T) {
	in := &Input{Hash: [32]byte{0x01}, R: [32]byte{0x02}, S: [32]byte{0x03}, X: [32]byte{0x04}, Y: [32]byte{0x05}}
	for _, tc := range []struct {
		result string
		valid  bool
	}{
		{"0x0000000000000000000000000000000000000000000000000000000000000001", true},
		{"0x", false},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			require.Equal(t, rpc.MethodETHCall, e.Method)
			params := e.Params.([]any)
			call := params[0].(*rpc.CallArgs)
			require.Equal(t, "0x0000000000000000000000000000000000000100", call.To)
			require.Equal(t, "0x"+
				"0100000000000000000000000000000000000000000000000000000000000000"+
				"0200000000000000000000000000000000000000000000000000000000000000"+
				"0300000000000000000000000000000000000000000000000000000000000000"+
				"0400000000000000000000000000000000000000000000000000000000000000"+
				"0500000000000000000000000000000000000000000000000000000000000000", call.Data)
			require.Equal(t, "0x1b4", params[1])
			*e.Result.(*string) = tc.result
			return nil
		}).Once()

		valid, err := NewEIP7951Reader(c).Verify(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewVerifyRequest(in))
		require.NoError(t, err)
		require.Equal(t, tc.valid, valid)
	}
}

func TestVerifyErrors(t *testing.T) {
	in := &Input{}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000000"
		return nil
	}).Once()
	valid, err := NewEIP7951Reader(c).Verify(t.Context(), nil, NewVerifyRequest(in))
	require.ErrorIs(t, err, ErrUnexpectedOutput)
	require.ErrorContains(t, err, "eip7951: verify: ")
	require.False(t, valid)

	transport := errors.New("connection refused")
	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(transport).Once()
	valid, err = NewEIP7951Reader(c).Verify(t.Context(), nil, NewVerifyRequest(in))
	require.ErrorIs(t, err, transport)
	require.False(t, valid)

	valid, err = NewEIP7951Reader(mocks.NewClient(t)).Verify(t.Context(), nil, NewVerifyRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, valid)
}

func TestSupported(t *testing.T) {
	for _, tc := range []struct {
		result    string
		supported bool
	}{
		{"0x0000000000000000000000000000000000000000000000000000000000000001", true},
		{"0x", false},
	} {
		c := mocks.NewClient(t)
		c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
			call := e.Params.([]any)[0].(*rpc.CallArgs)
			require.Equal(t, "0x0000000000000000000000000000000000000100", call.To)
			require.Equal(t, supportInput, call.Data)
			*e.Result.(*string) = tc.result
			return nil
		}).Once()

		var client IEIP7951 = New(c)
		supported, err := client.Supported(t.Context(), nil)
		require.NoError(t, err)
		require.Equal(t, tc.supported, supported)
	}

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		*e.Result.(*string) = "0x" + encoding.Hex.Encode(make([]byte, 64))
		return nil
	}).Once()
	supported, err := NewEIP7951Reader(c).Supported(t.Context(), nil)
	require.ErrorIs(t, err, ErrUnexpectedOutput)
	require.ErrorContains(t, err, "eip7951: supported: ")
	require.False(t, supported)
}
