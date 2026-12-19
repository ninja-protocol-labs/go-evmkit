package erc5192

import (
	"context"
	"encoding/json/jsontext"
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

func TestLockedSendsCallAndDecodes(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		require.Equal(t, rpc.MethodETHCall, e.Method)
		params := e.Params.([]any)
		call := params[0].(*rpc.CallArgs)
		require.Equal(t, token.String(), call.To)
		require.Equal(t, "0xb45a3c0e0000000000000000000000000000000000000000000000000000000000000001", call.Data)
		require.Equal(t, "0x1b4", params[1])
		*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		return nil
	}).Once()

	locked, err := NewERC5192Reader(c).Locked(t.Context(), bind.NewCallOptions().WithBlock("0x1b4"), NewLockedRequest(token, big.NewInt(1)))
	require.NoError(t, err)
	require.True(t, locked)
}

func TestLockedMapsNonexistentToken(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).Return(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x7e2732890000000000000000000000000000000000000000000000000000000000000063"`)}).Once()

	locked, err := NewERC5192Reader(c).Locked(t.Context(), nil, NewLockedRequest(token, big.NewInt(99)))
	require.ErrorIs(t, err, erc721.ErrNonexistentToken)
	require.ErrorContains(t, err, "erc5192: locked: ")
	require.False(t, locked)
}

func TestLockedRejectsInvalidRequestAndMalformedResult(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	locked, err := NewERC5192Reader(mocks.NewClient(t)).Locked(t.Context(), nil, NewLockedRequest(token, big.NewInt(-1)))
	require.ErrorIs(t, err, bind.ErrInvalidRequest)
	require.False(t, locked)

	for _, result := range []string{"0x", "0x01", "0xzz", "0x0000000000000000000000000000000000000000000000000000000000000002"} {
		t.Run(result, func(t *testing.T) {
			c := mocks.NewClient(t)
			c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
				*e.Result.(*string) = result
				return nil
			}).Once()

			locked, err := NewERC5192Reader(c).Locked(t.Context(), nil, NewLockedRequest(token, big.NewInt(1)))
			require.ErrorContains(t, err, "erc5192: locked: ")
			require.False(t, locked)
		})
	}
}

func TestEmbeddedERC721AndERC165ArePromoted(t *testing.T) {
	token := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	c := mocks.NewClient(t)
	c.EXPECT().Call(mock.Anything, mock.Anything).RunAndReturn(func(_ context.Context, e rpc.Element) error {
		call := e.Params.([]any)[0].(*rpc.CallArgs)
		switch call.Data {
		case "0x01ffc9a7b45a3c0e00000000000000000000000000000000000000000000000000000000":
			*e.Result.(*string) = "0x0000000000000000000000000000000000000000000000000000000000000001"
		case "0x6352211e0000000000000000000000000000000000000000000000000000000000000001":
			*e.Result.(*string) = "0x000000000000000000000000000000000000000000000000000000000000beef"
		default:
			t.Fatalf("unexpected calldata %v", call.Data)
		}
		return nil
	}).Twice()

	var client IERC5192 = New(c)
	supported, err := client.SupportsInterface(t.Context(), nil, erc165.NewSupportsInterfaceRequest(token, InterfaceID))
	require.NoError(t, err)
	require.True(t, supported)

	owner, err := client.OwnerOf(t.Context(), nil, erc721.NewOwnerOfRequest(token, big.NewInt(1)))
	require.NoError(t, err)
	require.True(t, owner.Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000bEEF")))
}
