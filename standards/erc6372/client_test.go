package erc6372

import (
	"context"
	"encoding/json/jsontext"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
)

func TestReadsSendCallAndDecode(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	caller := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	opts := bind.NewCallOptions().WithFrom(caller).WithBlock("0x1b4")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, contract.String(), call.To)
		require.Equal(t, caller.String(), call.From)
		require.Equal(t, "0x1b4", params[1])
		switch call.Data {
		case "0x91ddadf4":
			*e.Result.(*string) = "0x00000000000000000000000000000000000000000000000000000000000001b4"
		case "0x4bf5d7e9":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000001d6d6f64653d626c6f636b6e756d6265722666726f6d3d64656661756c74000000"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()
	e := NewERC6372Reader(c)

	clock, err := e.Clock(t.Context(), opts, NewClockRequest(contract))
	require.NoError(t, err)
	require.Equal(t, uint64(0x1b4), clock)

	mode, err := e.ClockMode(t.Context(), opts, NewClockModeRequest(contract))
	require.NoError(t, err)
	require.Equal(t, "mode=blocknumber&from=default", mode)
}

func TestCallsMapReverts(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x6ff07140"`)}).Once()
	mode, err := NewERC6372Reader(c).ClockMode(t.Context(), nil, NewClockModeRequest(contract))
	require.ErrorIs(t, err, ErrInconsistentClock)
	require.ErrorContains(t, err, "erc6372: clockMode: ")
	require.Empty(t, mode)

	c = mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}).Once()
	clock, err := NewERC6372Reader(c).Clock(t.Context(), nil, NewClockRequest(contract))
	require.ErrorIs(t, err, ErrUnknown)
	require.Zero(t, clock)
}

func TestReadsRejectInvalidRequest(t *testing.T) {
	e := NewERC6372Reader(mocks.NewClient(t))

	clock, err := e.Clock(t.Context(), nil, NewClockRequest(nil))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Zero(t, clock)

	mode, err := e.ClockMode(t.Context(), nil, nil)
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.Empty(t, mode)
}

func TestReadsRejectMalformedResult(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")

	for _, result := range []string{"0x", "0x01", "0xzz"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Twice()
			e := NewERC6372Reader(c)

			clock, err := e.Clock(t.Context(), nil, NewClockRequest(contract))
			require.ErrorContains(t, err, "erc6372: clock: ")
			require.Zero(t, clock)

			mode, err := e.ClockMode(t.Context(), nil, NewClockModeRequest(contract))
			require.ErrorContains(t, err, "erc6372: clockMode: ")
			require.Empty(t, mode)
		})
	}
}
